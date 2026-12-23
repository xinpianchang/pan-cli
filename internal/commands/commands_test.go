package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xinpianchang/pan-cli/internal/client"
)

type memSecrets struct {
	mu sync.Mutex
	m  map[string]string
}

func (s *memSecrets) Get(k string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[k]
	if !ok {
		return "", client.ErrSecretNotFound
	}
	return v, nil
}
func (s *memSecrets) Set(k, v string) error { s.mu.Lock(); defer s.mu.Unlock(); s.m[k] = v; return nil }
func (s *memSecrets) Delete(k string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, k)
	return nil
}
func (s *memSecrets) Backend() string { return "memory" }

const (
	spaceID = "33333333-3333-4333-8333-333333333333"
	fileID  = "55555555-5555-4555-8555-555555555555"
)

type req struct {
	Method, Path, Query string
	Headers             http.Header
	Body                map[string]interface{}
}

type fakeServer struct {
	mu        sync.Mutex
	approved  bool
	reqs      []req
	puts      []string // PUT 到存储的请求（含字节数）
	partSize  int64
	partCount int
	base      string
}

func (f *fakeServer) last(path string) *req {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.reqs) - 1; i >= 0; i-- {
		if f.reqs[i].Path == path {
			return &f.reqs[i]
		}
	}
	return nil
}

func (f *fakeServer) handler(t *testing.T) http.Handler {
	ok := func(w http.ResponseWriter, v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "data": v})
	}
	fail := func(w http.ResponseWriter, status int, code string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": map[string]interface{}{"code": code, "message": code}})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/storage/") {
			n, _ := io.Copy(io.Discard, r.Body)
			f.mu.Lock()
			f.puts = append(f.puts, r.URL.Path+":"+itoa(n))
			f.mu.Unlock()
			if r.Method == "PUT" {
				w.Header().Set("ETag", `"etag-`+strings.TrimPrefix(r.URL.Path, "/storage/")+`"`)
				return
			}
			_, _ = w.Write([]byte("file-content"))
			return
		}
		var body map[string]interface{}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.reqs = append(f.reqs, req{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), body})
		f.mu.Unlock()
		if !strings.HasPrefix(r.UserAgent(), "pan-cli/") {
			t.Errorf("unexpected UA %q", r.UserAgent())
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("CLI must not send Authorization/Cookie")
		}
		p := strings.TrimPrefix(r.URL.Path, "/api/cli/v1")
		if !strings.HasPrefix(p, "/auth/device-sessions") && !strings.HasPrefix(p, "/auth/token") && !strings.HasPrefix(p, "/auth/refresh") &&
			r.Header.Get("X-Pan-CLI-Token") != "panat_A1" {
			fail(w, 401, "auth_required")
			return
		}
		switch p {
		case "/auth/device-sessions":
			ok(w, map[string]interface{}{"session_id": "0123456789abcdef0123456789abcdef", "device_code": "dc_secret_dc_secret_dc_secret",
				"user_code": "BCDF-GHJK", "verification_url": f.base + "/api/cli-authorize?session=x", "expires_at": time.Now().Add(10 * time.Minute).Unix(), "interval": 1})
		case "/auth/token":
			if !f.approved {
				fail(w, 428, "authorization_pending")
				return
			}
			ok(w, map[string]interface{}{"access_token": "panat_A1", "refresh_token": "panrt_R1", "device_id": "dev_1",
				"access_expires_at": time.Now().Add(2 * time.Hour).Unix(), "refresh_expires_at": time.Now().Add(720 * time.Hour).Unix(),
				"scopes": AllScopes, "user": map[string]interface{}{"id": "11111111-1111-4111-8111-111111111111", "nickname": "我", "xpc_uid": 10001}})
		case "/spaces":
			if r.Method == "POST" {
				if r.Header.Get("X-Pan-Dry-Run") == "1" {
					ok(w, map[string]interface{}{"dry_run": true})
					return
				}
				if r.Header.Get("X-Pan-Confirm") != "yes" || r.Header.Get("X-Pan-Idempotency-Key") == "" {
					fail(w, 400, "confirmation_required")
					return
				}
			}
			ok(w, map[string]interface{}{"id": spaceID})
		case "/upload/prepare":
			size := int64(body["fsize"].(float64))
			if size >= 8 {
				ok(w, map[string]interface{}{"mode": "multipart", "file_id": fileID, "key": "k1", "upload_id": "u1", "part_size": f.partSize, "part_count": f.partCount})
				return
			}
			ok(w, map[string]interface{}{"mode": "single", "file_id": fileID, "key": "k1", "upload_url": f.base + "/storage/whole"})
		case "/upload/part":
			n := int(body["partNumber"].(float64))
			ok(w, map[string]interface{}{"upload_url": f.base + "/storage/p" + itoa(int64(n)), "part_number": n})
		case "/upload/complete", "/upload/abort":
			ok(w, map[string]interface{}{"success": true})
		case "/spaces/" + spaceID + "/files/" + fileID + "/download":
			cd := "attachment; filename=\"成片 定稿.mp4\"; filename*=utf-8''成片 定稿.mp4" // 与服务端拼法一致：filename* 未做百分号编码
			ok(w, map[string]interface{}{"origin": f.base + "/storage/c846b095-2d81-49f7-be76-12089f0dbec3.mp4?response-content-disposition=" + url.QueryEscape(cd), "expireAt": "x"})
		default:
			ok(w, map[string]interface{}{"path": p})
		}
	})
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func setup(t *testing.T) (*fakeServer, func(args ...string) (int, map[string]interface{})) {
	t.Helper()
	f := &fakeServer{partSize: 4, partCount: 3}
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	f.base = srv.URL
	t.Setenv("PAN_CLI_LOCAL_HTTP", "127.0.0.1")
	secrets := &memSecrets{m: map[string]string{}}
	dir := t.TempDir()
	run := func(args ...string) (int, map[string]interface{}) {
		var out, errb bytes.Buffer
		a := &App{Server: srv.URL, Secrets: secrets, StateDir: dir, Out: &out, Err: &errb}
		code := Run(context.Background(), args, a)
		var env map[string]interface{}
		if err := json.Unmarshal(out.Bytes(), &env); err != nil {
			t.Fatalf("stdout is not one JSON: %q", out.String())
		}
		return code, env
	}
	return f, run
}

func login(t *testing.T, f *fakeServer, run func(args ...string) (int, map[string]interface{})) {
	t.Helper()
	if code, env := run("auth", "login", "--begin"); code != 0 || env["data"].(map[string]interface{})["status"] != "pending" {
		t.Fatalf("begin: %d %v", code, env)
	}
	if code, env := run("auth", "login", "--complete"); code == 0 || env["error"].(map[string]interface{})["code"] != "authorization_pending" {
		t.Fatalf("complete before approve: %d %v", code, env)
	}
	f.approved = true
	if code, env := run("auth", "login", "--complete"); code != 0 {
		t.Fatalf("complete: %d %v", code, env)
	}
}

func TestLoginAndTokenHeader(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	code, env := run("spaces", "list", "--limit", "20")
	if code != 0 {
		t.Fatalf("list: %v", env)
	}
	r := f.last("/api/cli/v1/spaces")
	if r.Query != "limit=20" {
		t.Errorf("query %q", r.Query)
	}
	code, env = run("auth", "status")
	d := env["data"].(map[string]interface{})
	if code != 0 || d["logged_in"] != true || d["user_id"] != "11111111-1111-4111-8111-111111111111" {
		t.Errorf("status %v", env)
	}
}

func TestWriteNeedsConfirmAndIdempotency(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	if code, env := run("spaces", "create", "--name", "交付"); code != client.ExitUsage || env["error"].(map[string]interface{})["code"] != "confirmation_required" {
		t.Fatalf("no --yes: %d %v", code, env)
	}
	if code, _ := run("spaces", "create", "--name", "交付", "--dry-run"); code != 0 {
		t.Fatal("dry-run failed")
	}
	if f.last("/api/cli/v1/spaces").Headers.Get("X-Pan-Dry-Run") != "1" {
		t.Error("dry-run header missing")
	}
	if code, env := run("spaces", "create", "--name", "交付", "--yes", "--idempotency-key", "k-12345678"); code != 0 {
		t.Fatalf("create: %v", env)
	}
	r := f.last("/api/cli/v1/spaces")
	if r.Headers.Get("X-Pan-Idempotency-Key") != "k-12345678" || r.Body["name"] != "交付" {
		t.Errorf("create req %+v", r)
	}
}

func TestArgValidation(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	if code, _ := run("files", "list", "not-a-uuid", "root"); code != client.ExitUsage {
		t.Error("bad space id should be usage error")
	}
	if code, _ := run("files", "trash-many", spaceID, "--ids", "a,b", "--yes"); code != client.ExitUsage {
		t.Error("bad ids should be usage error")
	}
	if code, env := run("files", "list", spaceID, "root", "--type", "file"); code != 0 {
		t.Fatalf("list: %v", env)
	}
	if r := f.last("/api/cli/v1/spaces/" + spaceID + "/folders/root/children"); r == nil || r.Query != "type=file" {
		t.Errorf("children req %+v", r)
	}
	// 必填有默认值（members invite --role 默认 viewMember）
	if code, env := run("members", "invite", spaceID, "--yes"); code != 0 {
		t.Fatalf("invite: %v", env)
	}
	if r := f.last("/api/cli/v1/spaces/" + spaceID + "/invites"); r.Body["role"] != "viewMember" {
		t.Errorf("invite body %v", r.Body)
	}
	// 字段映射
	if code, _ := run("shares", "update", fileID, "--expire-day", "7", "--can-download", "--yes"); code != 0 {
		t.Fatal("share update")
	}
	if r := f.last("/api/cli/v1/shares/" + fileID); r.Body["expireDay"] != float64(7) || r.Body["canDownLoad"] != true {
		t.Errorf("share body %v", r.Body)
	}
}

func TestUploadMultipartAndSingle(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	dir := t.TempDir()
	big := filepath.Join(dir, "big.mp4")
	_ = os.WriteFile(big, []byte("0123456789"), 0o644) // 10 字节，按 4 字节分 3 片
	if code, env := run("files", "upload", big, "--space", spaceID); code != client.ExitUsage {
		t.Fatalf("upload without --yes: %d %v", code, env)
	}
	code, env := run("files", "upload", big, "--space", spaceID, "--yes")
	if code != 0 {
		t.Fatalf("upload: %v", env)
	}
	if strings.Join(f.puts, ",") != "/storage/p1:4,/storage/p2:4,/storage/p3:2" {
		t.Errorf("parts %v", f.puts)
	}
	c := f.last("/api/cli/v1/upload/complete").Body
	parts := c["parts"].([]interface{})
	if c["uploadId"] != "u1" || len(parts) != 3 || parts[2].(map[string]interface{})["ETag"] != "etag-p3" {
		t.Errorf("complete body %v", c)
	}
	f.puts = nil
	small := filepath.Join(dir, "s.txt")
	_ = os.WriteFile(small, []byte("abc"), 0o644)
	if code, env := run("files", "upload", small, "--space", spaceID, "--folder", "root", "--yes"); code != 0 {
		t.Fatalf("single: %v", env)
	}
	if strings.Join(f.puts, ",") != "/storage/whole:3" {
		t.Errorf("single put %v", f.puts)
	}
}

func TestDownload(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	dir := t.TempDir()
	code, env := run("files", "download", spaceID, fileID, "--out", dir)
	if code != 0 {
		t.Fatalf("download: %v", env)
	}
	saved := env["data"].(map[string]interface{})["saved_to"].(string)
	if filepath.Base(saved) != "成片 定稿.mp4" {
		t.Errorf("saved %s", saved)
	}
	if b, _ := os.ReadFile(saved); string(b) != "file-content" {
		t.Errorf("content %q", b)
	}
	if code, env := run("files", "download", spaceID, fileID, "--out", dir); code != client.ExitUsage {
		t.Errorf("should not overwrite: %v", env)
	}
}

func TestDispositionFilename(t *testing.T) {
	cases := map[string]string{
		"attachment; filename=\"a.pdf\"; filename*=utf-8''CLI测试文件_已改名.pdf": "CLI测试文件_已改名.pdf",
		"attachment; filename*=UTF-8''%E6%88%90%E7%89%87.mp4":              "成片.mp4",
		"attachment; filename=\"plain.mov\"":                               "plain.mov",
		"attachment":                                                       "",
	}
	for in, want := range cases {
		if got := dispositionFilename(in); got != want {
			t.Errorf("%q => %q, want %q", in, got, want)
		}
	}
	if got := safeFilename("../../etc/passwd"); got != "passwd" {
		t.Errorf("safeFilename %q", got)
	}
}

func TestRevokeDeviceValidation(t *testing.T) {
	f, run := setup(t)
	login(t, f, run)
	for _, bad := range []string{"../other", "dev/1", "dev?x=1", "dev#frag"} {
		if code, _ := run("auth", "revoke-device", "--device-id", bad); code != client.ExitUsage {
			t.Errorf("bad device id %q: got exit %d, want %d", bad, code, client.ExitUsage)
		}
	}
	if code, env := run("auth", "revoke-device", "--device-id", "dev_1"); code != 0 {
		t.Fatalf("valid device id failed: %d %v", code, env)
	}
	if r := f.last("/api/cli/v1/auth/devices/dev_1/revoke"); r == nil {
		t.Error("expected revoke request for dev_1")
	}
}

func TestShortSessionIDNoPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok": true,
			"data": map[string]interface{}{
				"session_id":       "ab",
				"device_code":      "dc_1",
				"user_code":        "ABCD-EFGH",
				"verification_url": "http://" + r.Host + "/api/cli-authorize?session=ab",
				"expires_at":       time.Now().Add(10 * time.Minute).Unix(),
				"interval":         1,
			},
		})
	}))
	defer srv.Close()
	t.Setenv("PAN_CLI_LOCAL_HTTP", "127.0.0.1")
	var out, errb bytes.Buffer
	a := &App{Server: srv.URL, Secrets: &memSecrets{m: map[string]string{}}, StateDir: t.TempDir(), Out: &out, Err: &errb}
	if code := Run(context.Background(), []string{"auth", "login", "--begin"}, a); code != 0 {
		t.Fatalf("short session_id failed: %d %s", code, out.String())
	}
}
