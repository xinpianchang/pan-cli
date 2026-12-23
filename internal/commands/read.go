package commands

// 命令组注册、上传、下载。业务命令定义在 table.go。

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/xinpianchang/pan-cli/internal/client"
)

// terminalPrintf 去掉控制字符后写到终端，防止服务端内容注入 ANSI 转义序列。
func terminalPrintf(w io.Writer, format string, args ...interface{}) {
	s := fmt.Sprintf(format, args...)
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	_, _ = io.WriteString(w, s)
}

func sameOrigin(raw, base string) bool {
	u, err1 := url.Parse(raw)
	b, err2 := url.Parse(base)
	return err1 == nil && err2 == nil && u.Scheme == b.Scheme && strings.EqualFold(u.Host, b.Host)
}

func newIdempotencyKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "pan-" + hex.EncodeToString(b)
}

// groupCommands 按 Groups 顺序注册 table.go 里的全部业务命令。
func (a *App) groupCommands() []*cobra.Command {
	out := []*cobra.Command{}
	for _, g := range Groups {
		if g.Name == "auth" || g.Name == "self" {
			continue
		}
		grp := &cobra.Command{Use: g.Name, Short: g.Short}
		for _, c := range AllCommands {
			if c.Group == g.Name {
				grp.AddCommand(a.buildCommand(c))
			}
		}
		if g.Name == "files" {
			grp.AddCommand(a.uploadCommand())
		}
		if grp.HasSubCommands() {
			out = append(out, grp)
		}
	}
	return out
}

// httpsOnly 只接受 HTTPS 的存储地址（本机联调时 PAN_CLI_LOCAL_HTTP 列出的主机除外）。
func httpsOnly(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return client.Failure("invalid_response", "服务端返回的文件地址无效", client.ExitGeneral)
	}
	if u.Scheme == "https" {
		return nil
	}
	for _, h := range strings.Split(os.Getenv("PAN_CLI_LOCAL_HTTP"), ",") {
		if u.Scheme == "http" && strings.EqualFold(strings.TrimSpace(h), u.Hostname()) {
			return nil
		}
	}
	return client.Failure("invalid_response", "文件地址不是 HTTPS，已拒绝", client.ExitGeneral)
}

// ---------- 下载 ----------

func (a *App) downloadFile(cmd *cobra.Command, s *client.Session, path, out string, urlOnly bool) error {
	m, err := s.RawCall(cmd.Context(), client.Request{Method: "GET", Path: path})
	if err != nil {
		return err
	}
	fileURL, _ := m["origin"].(string)
	if fileURL == "" {
		return client.Failure("download_unavailable", "服务端没有返回下载地址（可能没有下载权限）", client.ExitGeneral)
	}
	if err = httpsOnly(fileURL); err != nil {
		return err
	}
	if urlOnly {
		return a.emit(map[string]interface{}{"url": fileURL, "expire_at": m["expireAt"], "message": "临时地址，过期后重新获取；不要分享给他人"})
	}
	u, _ := url.Parse(fileURL)
	// 文件名优先取下载地址里的 content-disposition（网页同名），最后才退回存储路径里的 UUID。
	name := u.Query().Get("attname")
	if name == "" {
		name = dispositionFilename(u.Query().Get("response-content-disposition"))
	}
	fromURLPath := name == ""
	if fromURLPath {
		name = filepath.Base(u.Path)
	}
	name = safeFilename(name)
	dest := name
	if out != "" {
		if st, e := os.Stat(out); e == nil && st.IsDir() {
			dest = filepath.Join(out, name)
		} else {
			dest = out
		}
	}
	if _, e := os.Stat(dest); e == nil {
		return client.Failure("file_exists", "目标文件已存在，不覆盖："+dest, client.ExitUsage)
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), 6*time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", fileURL, nil)
	if err != nil {
		return client.Failure("invalid_response", "服务端返回的下载地址无效", client.ExitGeneral)
	}
	req.Header.Set("User-Agent", client.UserAgent())
	dlClient := &http.Client{
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("重定向次数过多")
			}
			return httpsOnly(r.URL.String())
		},
	}
	resp, err := dlClient.Do(req)
	if err != nil {
		return &client.Error{Code: "network_error", Message: "下载失败，请稍后重试", Retryable: true, Exit: client.ExitRetryable}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &client.Error{Code: "download_failed", Message: "下载失败（HTTP " + strconv.Itoa(resp.StatusCode) + "）", Exit: client.ExitGeneral}
	}
	// 地址里没带文件名时，再看存储返回的 Content-Disposition 头。
	if fromURLPath && (out == "" || isDir(out)) {
		if n := dispositionFilename(resp.Header.Get("Content-Disposition")); n != "" {
			dest = filepath.Join(filepath.Dir(dest), safeFilename(n))
			if _, e := os.Stat(dest); e == nil {
				return client.Failure("file_exists", "目标文件已存在，不覆盖："+dest, client.ExitUsage)
			}
		}
	}
	tmp := dest + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return client.Failure("local_error", "无法写入 "+tmp, client.ExitGeneral)
	}
	n, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return &client.Error{Code: "network_error", Message: "下载中断", Retryable: true, Exit: client.ExitRetryable}
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return client.Failure("local_error", "无法完成文件写入："+closeErr.Error(), client.ExitGeneral)
	}
	if err = os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return client.Failure("local_error", "无法保存文件", client.ExitGeneral)
	}
	abs, _ := filepath.Abs(dest)
	return a.emit(map[string]interface{}{"saved_to": abs, "bytes": n})
}

// ---------- 上传 ----------

type prepareResult struct {
	Mode      string `json:"mode"` // single / multipart / done
	FileID    string `json:"file_id"`
	Key       string `json:"key"`
	Filename  string `json:"filename"`
	UploadURL string `json:"upload_url"`
	UploadID  string `json:"upload_id"`
	PartSize  int64  `json:"part_size"`
	PartCount int    `json:"part_count"`
}

func decodeInto(v interface{}, out interface{}) error {
	return jsonRoundTrip(v, out)
}

// putObject 把文件的一段 PUT 到预签名地址，返回 ETag（与网页 S3Upload.ts 一致）。
func putObject(ctx context.Context, f *os.File, uploadURL string, offset, size int64, contentType string) (string, error) {
	if err := httpsOnly(uploadURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", uploadURL, io.NewSectionReader(f, offset, size))
	if err != nil {
		return "", err
	}
	req.ContentLength = size
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Minute}).Do(req)
	if err != nil {
		return "", fmt.Errorf("网络错误")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return strings.Trim(resp.Header.Get("ETag"), `"`), nil
}

func (a *App) uploadCommand() *cobra.Command {
	var space, folder string
	var yes, dryRun bool
	cmd := &cobra.Command{
		Use:   "upload <本地文件>",
		Short: "上传文件到空间（占用空间容量，按网页角色和会员权益）",
		Example: "pan files upload ./成片_v3.mp4 --space <空间ID> --folder root --yes\n" +
			"pan files upload ./成片_v3.mp4 --space <空间ID> --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return client.Failure("invalid_argument", "需要一个本地文件路径", client.ExitUsage)
			}
			if !isUUID(space) {
				return client.Failure("invalid_argument", "--space 必须是空间 UUID", client.ExitUsage)
			}
			if folder != "root" && !isUUID(folder) {
				return client.Failure("invalid_argument", "--folder 必须是文件夹 UUID 或 root", client.ExitUsage)
			}
			f, err := os.Open(args[0])
			if err != nil {
				return client.Failure("invalid_argument", "无法打开文件："+args[0], client.ExitUsage)
			}
			defer f.Close()
			st, err := f.Stat()
			if err != nil || st.IsDir() || st.Size() == 0 {
				return client.Failure("invalid_argument", "只能上传非空的普通文件（不支持整个目录）", client.ExitUsage)
			}
			name := filepath.Base(args[0])
			s, err := a.session()
			if err != nil {
				return err
			}
			body := map[string]interface{}{"spaceId": space, "folderId": folder, "filename": name, "fsize": st.Size()}
			if !dryRun && !yes {
				return client.Failure("confirmation_required", "上传会占用空间容量：请先用 --dry-run 预览，确认无误后加 --yes 执行", client.ExitUsage)
			}
			prep, err := s.Call(cmd.Context(), client.Request{Method: "POST", Path: "/upload/prepare", Body: body, Confirm: yes, DryRun: dryRun, IdempotencyKey: newIdempotencyKey()})
			if err != nil {
				return err
			}
			if dryRun {
				return a.emit(prep)
			}
			var pr prepareResult
			if err = decodeInto(prep, &pr); err != nil || pr.Mode == "" {
				return client.Failure("invalid_response", "上传准备响应不完整", client.ExitGeneral)
			}
			if pr.Mode == "done" {
				return a.emit(map[string]interface{}{"file_id": pr.FileID, "filename": pr.Filename, "bytes": st.Size(), "message": "空间里已有相同文件，直接完成"})
			}
			ctx := cmd.Context()
			abort := func() {
				_, _ = s.Call(context.Background(), client.Request{Method: "POST", Path: "/upload/abort", Confirm: true, IdempotencyKey: newIdempotencyKey(),
					Body: map[string]interface{}{"spaceId": space, "fileId": pr.FileID, "filename": name}})
			}
			complete := map[string]interface{}{"spaceId": space, "fileId": pr.FileID, "key": pr.Key, "fsize": st.Size(), "filename": name}
			switch pr.Mode {
			case "single":
				terminalPrintf(a.Err, "上传 %s（%d 字节）…\n", name, st.Size())
				if _, err = putObject(ctx, f, pr.UploadURL, 0, st.Size(), ""); err != nil {
					abort()
					return &client.Error{Code: "upload_failed", Message: "上传失败（" + err.Error() + "），已取消这次上传，可重新运行", Retryable: true, Exit: client.ExitRetryable}
				}
			case "multipart":
				if pr.PartSize <= 0 || pr.PartCount <= 0 || pr.UploadID == "" {
					return client.Failure("invalid_response", "分片信息不完整", client.ExitGeneral)
				}
				parts := make([]map[string]interface{}, 0, pr.PartCount)
				for i := 1; i <= pr.PartCount; i++ {
					offset := int64(i-1) * pr.PartSize
					size := pr.PartSize
					if offset+size > st.Size() {
						size = st.Size() - offset
					}
					terminalPrintf(a.Err, "上传分片 %d/%d …\n", i, pr.PartCount)
					part, perr := s.Call(ctx, client.Request{Method: "POST", Path: "/upload/part", Confirm: true,
						Body: map[string]interface{}{"spaceId": space, "fileId": pr.FileID, "key": pr.Key, "uploadId": pr.UploadID, "partNumber": i, "fsize": st.Size(), "filename": name}})
					if perr != nil {
						abort()
						return perr
					}
					partURL, _ := part.(map[string]interface{})["upload_url"].(string)
					etag, perr := putObject(ctx, f, partURL, offset, size, "")
					if perr == nil && etag == "" {
						perr = fmt.Errorf("存储没有返回 ETag")
					}
					if perr != nil {
						abort()
						return &client.Error{Code: "upload_failed", Message: "分片上传失败（" + perr.Error() + "），已取消这次上传，可重新运行", Retryable: true, Exit: client.ExitRetryable}
					}
					parts = append(parts, map[string]interface{}{"ETag": etag, "PartNumber": i})
				}
				complete["uploadId"] = pr.UploadID
				complete["parts"] = parts
			default:
				return client.Failure("invalid_response", "未知的上传方式 "+pr.Mode, client.ExitGeneral)
			}
			if _, err = s.Call(ctx, client.Request{Method: "POST", Path: "/upload/complete", Confirm: true, IdempotencyKey: newIdempotencyKey(), Body: complete}); err != nil {
				return err
			}
			return a.emit(map[string]interface{}{"file_id": pr.FileID, "filename": name, "bytes": st.Size(), "space": space, "folder": folder})
		},
	}
	cmd.Flags().StringVar(&space, "space", "", "[必填] 目标空间 ID")
	cmd.Flags().StringVar(&folder, "folder", "root", "目标文件夹 ID；root 表示空间根目录")
	cmd.Flags().BoolVar(&yes, "yes", false, "确认上传")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "只预览，不上传")
	return cmd
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// dispositionFilename 从 Content-Disposition 里取文件名。片场盘服务端写的是
// filename*=utf-8”<原文>，原文没做百分号编码（含中文时 mime.ParseMediaType 会报错），所以先按标准解析，失败再手工取。
func dispositionFilename(cd string) string {
	if cd == "" {
		return ""
	}
	if _, params, err := mime.ParseMediaType(cd); err == nil && params["filename"] != "" {
		return params["filename"]
	}
	var plain string
	for _, part := range strings.Split(cd, ";") {
		part = strings.TrimSpace(part)
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "filename*":
			v = strings.TrimSpace(v)
			if i := strings.Index(v, "''"); i >= 0 {
				v = v[i+2:]
			}
			if dec, err := url.PathUnescape(v); err == nil {
				v = dec
			}
			if v = strings.Trim(v, `"`); v != "" {
				return v
			}
		case "filename":
			plain = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return plain
}

// safeFilename 只保留文件名本身，去掉路径和控制字符，防止服务端内容写到别的目录。
func safeFilename(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." || name == "/" || name == ".." {
		return "download"
	}
	return name
}
