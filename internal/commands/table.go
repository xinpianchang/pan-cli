package commands

// 命令表：每条命令对应服务端网关的一个路由（/api/cli/v1 下）。客户端只负责参数、确认、幂等键、上传和下载，
// 业务规则一律由服务端复用的网页接口判断。

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/xinpianchang/pan-cli/internal/client"
)

// Param 是一个命令参数。
type Param struct {
	Name    string
	Kind    string // str,int,bool,ids（逗号分隔的 UUID）,strs（逗号分隔）
	Usage   string
	Query   bool // true 放 query，false 放 JSON body
	Require bool
	Default string
}

// Cmd 是一条 CLI 命令。
type Cmd struct {
	Group   string
	Name    string
	Short   string
	Method  string
	Path    string   // 网关路径，{name} 为位置参数
	Args    []string // 位置参数名，依次填到 Path 占位
	Params  []Param
	Maps    []ParamMap // CLI 参数名到网关字段名
	Write   bool       // 需要 --yes 和幂等键
	Example string
	Kind    string // "" 普通；"download" 下载到本机
}

// ParamMap 把 CLI 参数名映射到网关字段名。
type ParamMap struct{ From, To string }

// Groups 是顶层命令组的顺序与说明。
var Groups = []struct{ Name, Short string }{
	{"auth", "登录、授权状态、设备与退出"},
	{"me", "当前账号与用量"},
	{"spaces", "空间：列表、详情、创建、改名、删除"},
	{"files", "文件和文件夹：浏览、详情、新建文件夹、改名、审阅状态、复制、移动、删除、上传、下载"},
	{"recycle", "回收站：查看、恢复、彻底删除"},
	{"shares", "分享：我的分享、创建、修改、关闭、删除"},
	{"members", "成员与邀请链接（管理只限我是所有者的空间）"},
	{"comments", "文件评论（写入只限我是所有者的空间）"},
	{"tasks", "后台任务进度（复制、移动、删除）"},
	{"self", "版本"},
}

var page = []Param{
	{Name: "page", Kind: "int", Query: true, Usage: "页码，从 1 开始"},
	{Name: "limit", Kind: "int", Query: true, Usage: "每页条数，1–100"},
}

func withPage(ps ...Param) []Param { return append(append([]Param{}, ps...), page...) }

var nameParam = Param{Name: "name", Kind: "str", Require: true, Usage: "名称，1–30 字"}

// AllCommands 是全部命令。
var AllCommands = []Cmd{
	// me
	{Group: "me", Name: "get", Short: "当前登录账号和已授权的权限", Method: "GET", Path: "/me"},
	{Group: "me", Name: "usage", Short: "我的存储用量、空间数和会员权益（同网页设置页）", Method: "GET", Path: "/usage"},

	// spaces
	{Group: "spaces", Name: "list", Short: "我能访问的空间（我的 + 别人邀请我的）", Method: "GET", Path: "/spaces", Params: page},
	{Group: "spaces", Name: "get", Short: "空间详情、我的角色和权限、可选审阅状态", Method: "GET", Path: "/spaces/{space}", Args: []string{"space"}},
	{Group: "spaces", Name: "create", Short: "创建个人空间（数量上限同网页会员权益）", Method: "POST", Path: "/spaces", Write: true,
		Params: []Param{nameParam}, Example: "pan spaces create --name 品牌片交付 --yes"},
	{Group: "spaces", Name: "rename", Short: "修改空间名称（按网页角色）", Method: "POST", Path: "/spaces/{space}/rename", Args: []string{"space"}, Write: true,
		Params: []Param{nameParam}},
	{Group: "spaces", Name: "delete", Short: "删除我的空间（只限所有者，高风险）", Method: "DELETE", Path: "/spaces/{space}", Args: []string{"space"}, Write: true},

	// files
	{Group: "files", Name: "list", Short: "文件夹里的文件和子文件夹（folder 写 root 表示根目录）", Method: "GET", Path: "/spaces/{space}/folders/{folder}/children",
		Args: []string{"space", "folder"}, Params: withPage(Param{Name: "type", Kind: "str", Query: true, Default: "all", Usage: "all / file / folder"},
			Param{Name: "sort", Kind: "str", Query: true, Usage: "排序字段，同网页"}, Param{Name: "asc", Kind: "str", Query: true, Usage: "asc 或 desc"}),
		Example: "pan files list <空间ID> root --type file"},
	{Group: "files", Name: "folder", Short: "文件夹详情", Method: "GET", Path: "/spaces/{space}/folders/{folder}", Args: []string{"space", "folder"}},
	{Group: "files", Name: "get", Short: "文件详情（含预览地址）", Method: "GET", Path: "/spaces/{space}/files/{file}", Args: []string{"space", "file"}},
	{Group: "files", Name: "mkdir", Short: "新建文件夹", Method: "POST", Path: "/spaces/{space}/folders/{folder}/folders", Args: []string{"space", "folder"}, Write: true,
		Params: []Param{nameParam, {Name: "rename", Kind: "bool", Usage: "重名时自动改名"}}, Example: "pan files mkdir <空间ID> root --name 第一版 --yes"},
	{Group: "files", Name: "rename", Short: "文件改名（按网页角色）", Method: "POST", Path: "/spaces/{space}/files/{file}/rename", Args: []string{"space", "file"}, Write: true,
		Params: []Param{nameParam, {Name: "rename", Kind: "bool", Usage: "重名时自动改名"}}},
	{Group: "files", Name: "rename-folder", Short: "文件夹改名（按网页角色）", Method: "POST", Path: "/spaces/{space}/folders/{folder}/rename", Args: []string{"space", "folder"}, Write: true,
		Params: []Param{nameParam, {Name: "rename", Kind: "bool", Usage: "重名时自动改名"}}},
	{Group: "files", Name: "review", Short: "设置文件审阅状态（可选值见 spaces get 的 reviewCates）", Method: "POST", Path: "/spaces/{space}/files/{file}/review",
		Args: []string{"space", "file"}, Write: true, Params: []Param{{Name: "status-id", Kind: "str", Require: true, Usage: "审阅状态 ID"}},
		Maps: []ParamMap{{"status-id", "reviewCateId"}}},
	{Group: "files", Name: "copy", Short: "复制到另一个空间或文件夹（后台任务）", Method: "POST", Path: "/copy", Write: true,
		Params: []Param{{Name: "space", Kind: "str", Require: true, Usage: "来源空间"}, {Name: "folder", Kind: "str", Usage: "来源文件夹，默认根目录"},
			{Name: "ids", Kind: "ids", Require: true, Usage: "要复制的文件/文件夹 ID，逗号分隔"},
			{Name: "to-space", Kind: "str", Require: true, Usage: "目标空间"}, {Name: "to-folder", Kind: "str", Usage: "目标文件夹，默认根目录"}},
		Maps: []ParamMap{{"space", "spaceId"}, {"folder", "folderId"}, {"ids", "fileSystemIds"}, {"to-space", "newSpaceId"}, {"to-folder", "newFolderId"}}},
	{Group: "files", Name: "move", Short: "移动（别人空间里只能移动我自己上传的）", Method: "POST", Path: "/move", Write: true,
		Params: []Param{{Name: "space", Kind: "str", Require: true, Usage: "来源空间"}, {Name: "folder", Kind: "str", Usage: "来源文件夹，默认根目录"},
			{Name: "ids", Kind: "ids", Require: true, Usage: "要移动的文件/文件夹 ID，逗号分隔"},
			{Name: "to-space", Kind: "str", Require: true, Usage: "目标空间"}, {Name: "to-folder", Kind: "str", Usage: "目标文件夹，默认根目录"}},
		Maps: []ParamMap{{"space", "spaceId"}, {"folder", "folderId"}, {"ids", "fileSystemIds"}, {"to-space", "newSpaceId"}, {"to-folder", "newFolderId"}}},
	{Group: "files", Name: "trash", Short: "文件移到回收站（别人空间里只能删我自己上传的）", Method: "POST", Path: "/spaces/{space}/files/{file}/trash", Args: []string{"space", "file"}, Write: true},
	{Group: "files", Name: "trash-folder", Short: "文件夹移到回收站", Method: "POST", Path: "/spaces/{space}/folders/{folder}/trash", Args: []string{"space", "folder"}, Write: true},
	{Group: "files", Name: "trash-many", Short: "批量移到回收站", Method: "POST", Path: "/spaces/{space}/trash", Args: []string{"space"}, Write: true,
		Params: []Param{{Name: "ids", Kind: "ids", Require: true, Usage: "文件/文件夹 ID，逗号分隔"}, {Name: "folder", Kind: "str", Query: true, Usage: "所在文件夹，默认根目录"}},
		Maps:   []ParamMap{{"ids", "fileSystemIds"}, {"folder", "folderId"}}},
	{Group: "files", Name: "download", Short: "下载文件到本机（按网页下载权限）", Method: "GET", Path: "/spaces/{space}/files/{file}/download", Args: []string{"space", "file"}, Kind: "download",
		Params:  []Param{{Name: "out", Kind: "str", Usage: "保存路径或目录；默认当前目录"}, {Name: "url-only", Kind: "bool", Usage: "只返回临时下载地址，不下载"}},
		Example: "pan files download <空间ID> <文件ID> --out ~/Downloads"},

	// recycle
	{Group: "recycle", Name: "list", Short: "空间回收站", Method: "GET", Path: "/spaces/{space}/recycle", Args: []string{"space"}, Params: page},
	{Group: "recycle", Name: "restore", Short: "从回收站恢复", Method: "POST", Path: "/spaces/{space}/recycle/restore", Args: []string{"space"}, Write: true,
		Params: []Param{{Name: "ids", Kind: "ids", Require: true}}, Maps: []ParamMap{{"ids", "fileSystemIds"}}},
	{Group: "recycle", Name: "purge", Short: "从回收站彻底删除（不能恢复；不提供清空回收站）", Method: "POST", Path: "/spaces/{space}/recycle/purge", Args: []string{"space"}, Write: true,
		Params: []Param{{Name: "ids", Kind: "ids", Require: true}}, Maps: []ParamMap{{"ids", "fileSystemIds"}}},

	// shares
	{Group: "shares", Name: "list", Short: "我创建的分享", Method: "GET", Path: "/shares", Params: withPage(Param{Name: "status", Kind: "str", Query: true, Usage: "all / available / expired"})},
	{Group: "shares", Name: "visited", Short: "我看过的分享", Method: "GET", Path: "/shares/visited", Params: page},
	{Group: "shares", Name: "collected", Short: "我收藏的分享", Method: "GET", Path: "/shares/collected", Params: page},
	{Group: "shares", Name: "get", Short: "我的一个分享的设置（参数是分享短码）", Method: "GET", Path: "/shares/{code}", Args: []string{"code"}},
	{Group: "shares", Name: "visitors", Short: "我的分享的访客", Method: "GET", Path: "/shares/{code}/visitors", Args: []string{"code"}, Params: page},
	{Group: "shares", Name: "create", Short: "创建分享（次数上限同网页会员权益）；创建后用 shares update 设置", Method: "POST", Path: "/shares", Write: true,
		Params: []Param{{Name: "space", Kind: "str", Require: true}, {Name: "folder", Kind: "str", Usage: "分享整个文件夹时填"},
			{Name: "ids", Kind: "ids", Usage: "只分享这些文件，逗号分隔"}},
		Maps:    []ParamMap{{"space", "spaceId"}, {"folder", "folderId"}, {"ids", "fileSystemIds"}},
		Example: "pan shares create --space <空间ID> --ids <文件ID> --yes"},
	{Group: "shares", Name: "update", Short: "修改我创建的分享；没传的设置保持原值（不支持付费分享和邮件发送）", Method: "POST", Path: "/shares/{share}", Args: []string{"share"}, Write: true,
		Params: []Param{{Name: "name", Kind: "str"}, {Name: "description", Kind: "str"}, {Name: "expire-day", Kind: "int", Usage: "有效天数"},
			{Name: "password", Kind: "str", Usage: "访问密码"}, {Name: "max-view", Kind: "int", Usage: "最多查看次数"},
			{Name: "can-download", Kind: "bool"}, {Name: "can-upload", Kind: "bool"}, {Name: "can-save", Kind: "bool", Usage: "允许转存"},
			{Name: "can-comment", Kind: "bool"}, {Name: "can-search", Kind: "bool"}, {Name: "quality", Kind: "str", Usage: "VIDEO_1080P / VIDEO_4K / VIDEO_ORIGIN（4K、原画需会员）"},
			{Name: "no-screen-record", Kind: "bool", Usage: "防录屏"}, {Name: "theme", Kind: "str", Usage: "分享主题 ID"}},
		Maps: []ParamMap{{"expire-day", "expireDay"}, {"max-view", "maxViewNum"}, {"can-download", "canDownLoad"}, {"can-upload", "canUpload"},
			{"can-save", "canTransferSave"}, {"can-comment", "canComment"}, {"can-search", "canSearch"}, {"quality", "videoQuality"},
			{"no-screen-record", "preventScreenRecording"}, {"theme", "shareThemeId"}}},
	{Group: "shares", Name: "disable", Short: "关闭或重新开启我创建的分享", Method: "POST", Path: "/shares/{share}/disable", Args: []string{"share"}, Write: true,
		Params: []Param{{Name: "off", Kind: "bool", Require: true, Usage: "true 关闭，false 重新开启"}}, Maps: []ParamMap{{"off", "disable"}}},
	{Group: "shares", Name: "delete", Short: "删除我创建的分享", Method: "DELETE", Path: "/shares/{share}", Args: []string{"share"}, Write: true},

	// members
	{Group: "members", Name: "list", Short: "空间成员（按网页角色可见）", Method: "GET", Path: "/spaces/{space}/members", Args: []string{"space"},
		Params: []Param{{Name: "page", Kind: "int", Query: true}, {Name: "limit", Kind: "int", Query: true}}},
	{Group: "members", Name: "invites", Short: "我发出的邀请链接", Method: "GET", Path: "/invites", Params: withPage(Param{Name: "status", Kind: "str", Query: true})},
	{Group: "members", Name: "invite", Short: "生成邀请链接（只限我的空间）", Method: "POST", Path: "/spaces/{space}/invites", Args: []string{"space"}, Write: true,
		Params: []Param{{Name: "role", Kind: "str", Require: true, Default: "viewMember", Usage: "viewMember 可查看 / editMember 可编辑 / admin 可管理"}}},
	{Group: "members", Name: "invite-disable", Short: "关闭或重新开启邀请链接", Method: "POST", Path: "/spaces/{space}/invites/{invite}/disable", Args: []string{"space", "invite"}, Write: true,
		Params: []Param{{Name: "off", Kind: "bool", Require: true}}, Maps: []ParamMap{{"off", "disable"}}},
	{Group: "members", Name: "invite-role", Short: "修改邀请链接给的角色", Method: "POST", Path: "/spaces/{space}/invites/{invite}/role", Args: []string{"space", "invite"}, Write: true,
		Params: []Param{{Name: "role", Kind: "str", Require: true}}},
	{Group: "members", Name: "set-role", Short: "修改成员角色（只限我的空间）", Method: "POST", Path: "/spaces/{space}/members/{user}/role", Args: []string{"space", "user"}, Write: true,
		Params: []Param{{Name: "role", Kind: "str", Require: true, Usage: "viewMember / editMember / admin"}}},
	{Group: "members", Name: "remove", Short: "把成员移出我的空间", Method: "POST", Path: "/spaces/{space}/members/{user}/remove", Args: []string{"space", "user"}, Write: true},

	// comments
	{Group: "comments", Name: "list", Short: "文件评论", Method: "GET", Path: "/spaces/{space}/files/{file}/comments", Args: []string{"space", "file"},
		Params: withPage(Param{Name: "review", Kind: "str", Query: true, Usage: "按处理状态筛选"}), Maps: []ParamMap{{"review", "reviewCate"}}},
	{Group: "comments", Name: "points", Short: "评论打点（时间轴位置）", Method: "GET", Path: "/spaces/{space}/files/{file}/comment-points", Args: []string{"space", "file"}, Params: page},
	{Group: "comments", Name: "add", Short: "发评论（只限我的空间）", Method: "POST", Path: "/spaces/{space}/files/{file}/comments", Args: []string{"space", "file"}, Write: true,
		Params: []Param{{Name: "content", Kind: "str", Require: true}, {Name: "at", Kind: "float", Usage: "打点开始秒数（视频）"},
			{Name: "at-end", Kind: "float", Usage: "打点结束秒数"}, {Name: "page-number", Kind: "int", Usage: "第几页（PDF）"},
			{Name: "reply-to", Kind: "str", Usage: "回复的评论 ID"}, {Name: "mentions", Kind: "ids", Usage: "@ 的成员用户 ID"}},
		Maps:    []ParamMap{{"at", "frameTime"}, {"at-end", "frameTimeEnd"}, {"page-number", "pageNumber"}, {"reply-to", "parentCommentId"}},
		Example: "pan comments add <空间ID> <文件ID> --content \"00:12 字幕错别字\" --at 12 --yes"},
	// 不提供 comments edit：网页暂无编辑评论入口
	{Group: "comments", Name: "review", Short: "标记我自己发的评论的处理状态", Method: "POST", Path: "/comments/{comment}/review", Args: []string{"comment"}, Write: true,
		Params: []Param{{Name: "status", Kind: "str", Usage: "处理状态"}}, Maps: []ParamMap{{"status", "reviewCate"}}},
	{Group: "comments", Name: "delete", Short: "删除我自己发的评论", Method: "DELETE", Path: "/comments/{comment}", Args: []string{"comment"}, Write: true},

	// tasks
	{Group: "tasks", Name: "list", Short: "我发起的后台任务", Method: "GET", Path: "/tasks"},
	{Group: "tasks", Name: "get", Short: "任务进度", Method: "GET", Path: "/tasks/{task}", Args: []string{"task"}},
}

func (c Cmd) fieldName(name string) string {
	for _, m := range c.Maps {
		if m.From == name {
			return m.To
		}
	}
	return strings.ReplaceAll(name, "-", "_")
}

// buildCommand 把 Cmd 变成 cobra 命令。
func (a *App) buildCommand(c Cmd) *cobra.Command {
	cmd := &cobra.Command{Use: c.Name + argsUse(c), Short: c.Short, Args: cobra.ArbitraryArgs, DisableFlagsInUseLine: true, Example: c.Example}
	for _, p := range c.Params {
		usage := p.Usage
		if p.Require {
			usage = "[必填] " + usage
		}
		switch p.Kind {
		case "bool":
			cmd.Flags().Bool(p.Name, p.Default == "true", usage)
		case "int":
			cmd.Flags().Int64(p.Name, 0, usage)
		case "float":
			cmd.Flags().Float64(p.Name, 0, usage)
		default:
			cmd.Flags().String(p.Name, p.Default, usage)
		}
	}
	var yes, dryRun bool
	var idem string
	if c.Write {
		cmd.Flags().BoolVar(&yes, "yes", false, "确认执行（写操作必须；建议先用 --dry-run 预览）")
		cmd.Flags().StringVar(&idem, "idempotency-key", "", "幂等键；不传则自动生成，重试时沿用同一键")
		cmd.Flags().BoolVar(&dryRun, "dry-run", false, "只预览将发送的请求，不执行")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return a.runCmd(cmd, c, args, yes, dryRun, idem)
	}
	return cmd
}

func argsUse(c Cmd) string {
	if len(c.Args) == 0 {
		return ""
	}
	parts := make([]string, 0, len(c.Args))
	for _, a := range c.Args {
		parts = append(parts, "<"+a+">")
	}
	return " " + strings.Join(parts, " ")
}

// pathArg 校验位置参数：ID 是 UUID；folder 可写 root；分享码是短码。
func pathArg(name, v string) (string, error) {
	v = strings.TrimSpace(v)
	switch {
	case name == "folder" && v == "root":
		return v, nil
	case name == "code":
		if isShortCode(v) || isUUID(v) {
			return v, nil
		}
		return "", client.Failure("invalid_argument", "分享短码格式不对", client.ExitUsage)
	case isUUID(v):
		return strings.ToLower(v), nil
	}
	hint := name + " 必须是 UUID（在网页地址里，或先用 list 命令查）"
	if name == "folder" {
		hint = "folder 必须是 UUID 或 root"
	}
	return "", client.Failure("invalid_argument", hint, client.ExitUsage)
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

func isShortCode(s string) bool {
	if len(s) < 4 || len(s) > 32 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// runCmd 把参数转成网关请求。
func (a *App) runCmd(cmd *cobra.Command, c Cmd, args []string, yes, dryRun bool, idem string) error {
	if len(args) != len(c.Args) {
		need := "不接受位置参数"
		if len(c.Args) > 0 {
			need = "需要 " + strings.Join(c.Args, " ") + " 参数"
		}
		return client.Failure("invalid_argument", cmd.CommandPath()+" "+need, client.ExitUsage)
	}
	path := c.Path
	for i, name := range c.Args {
		v, err := pathArg(name, args[i])
		if err != nil {
			return err
		}
		path = strings.ReplaceAll(path, "{"+name+"}", url.PathEscape(v))
	}
	for _, p := range c.Params {
		if p.Require {
			if f := cmd.Flags().Lookup(p.Name); f == nil || (!f.Changed && p.Default == "") {
				return client.Failure("invalid_argument", "缺少必填参数 --"+p.Name, client.ExitUsage)
			}
		}
	}
	query := url.Values{}
	body := map[string]interface{}{}
	for _, p := range c.Params {
		if p.Name == "out" || p.Name == "url-only" {
			continue
		}
		f := cmd.Flags().Lookup(p.Name)
		if f == nil || (!f.Changed && !(p.Require && p.Default != "")) {
			continue
		}
		raw := f.Value.String()
		field := c.fieldName(p.Name)
		if p.Query {
			query.Set(field, raw)
			continue
		}
		switch p.Kind {
		case "int":
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return client.Failure("invalid_argument", "--"+p.Name+" 需要整数", client.ExitUsage)
			}
			body[field] = n
		case "float":
			n, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return client.Failure("invalid_argument", "--"+p.Name+" 需要数字", client.ExitUsage)
			}
			body[field] = n
		case "bool":
			body[field] = raw == "true"
		case "ids":
			items := splitList(raw)
			for _, it := range items {
				if !isUUID(it) {
					return client.Failure("invalid_argument", "--"+p.Name+" 需要逗号分隔的 UUID", client.ExitUsage)
				}
			}
			body[field] = items
		default:
			body[field] = raw
		}
	}
	s, err := a.session()
	if err != nil {
		return err
	}
	if c.Kind == "download" {
		out := ""
		if f := cmd.Flags().Lookup("out"); f != nil && f.Changed {
			out = f.Value.String()
		}
		urlOnly, _ := cmd.Flags().GetBool("url-only")
		return a.downloadFile(cmd, s, path, out, urlOnly)
	}
	if c.Write && !dryRun && !yes {
		return client.Failure("confirmation_required", "这是写操作：请先用 --dry-run 预览，确认无误后加 --yes 执行", client.ExitUsage)
	}
	if c.Write && idem == "" {
		idem = newIdempotencyKey()
	}
	var reqBody interface{}
	if c.Method != "GET" {
		reqBody = body
	}
	out, err := s.Call(cmd.Context(), client.Request{Method: c.Method, Path: path, Query: query, Body: reqBody, Confirm: yes, DryRun: dryRun, IdempotencyKey: idem})
	if err != nil {
		return err
	}
	return a.emit(out)
}

func splitList(raw string) []string {
	parts := strings.FieldsFunc(strings.TrimSpace(raw), func(r rune) bool { return r == ',' || r == '，' })
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
