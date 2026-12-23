# 空间与文件

## 浏览

```sh
pan spaces list                          # 我能访问的空间，含我的角色
pan spaces get <空间ID>                   # 空间详情、我的权限、可选审阅状态 reviewCates
pan files list <空间ID> root --type all   # 根目录；--type file / folder
pan files list <空间ID> <文件夹ID>
pan files get <空间ID> <文件ID>           # 文件详情（含预览地址）
pan me usage                              # 容量、空间数、会员权益
```

翻页用 `--page`、`--limit`（1–100）。

## 上传

```sh
pan files upload ./成片_v3.mp4 --space <空间ID> --folder root --dry-run
pan files upload ./成片_v3.mp4 --space <空间ID> --folder root --yes
```

- 小于 8MB 一次传，否则自动分片（8MB 一片）。失败会自动取消这次上传并退回占用的容量，可直接重跑。
- 空间里已有完全相同的文件时直接完成（秒传）。
- 一次只传一个文件；目录要逐个文件上传，先 `files mkdir` 建好文件夹。
- 别人的空间要有可编辑以上角色。

## 下载

```sh
pan files download <空间ID> <文件ID> --out ~/Downloads
pan files download <空间ID> <文件ID> --url-only   # 只要临时地址
```

规则同网页下载权限，会记一次下载日志。临时地址会过期，不要转给别人。

## 整理

```sh
pan files mkdir <空间ID> root --name 第一版 --dry-run
pan files rename <空间ID> <文件ID> --name 成片_定稿.mp4 --dry-run
pan files rename-folder <空间ID> <文件夹ID> --name 素材 --dry-run
pan files review <空间ID> <文件ID> --status-id <审阅状态ID> --dry-run
pan files copy --space <来源空间> --ids <ID,ID> --to-space <目标空间> [--to-folder <文件夹ID>] --dry-run
pan files move --space <来源空间> --ids <ID,ID> --to-space <目标空间> --dry-run
```

复制、移动返回任务，用 `pan tasks get <任务ID>` 查进度。别人空间里只能移动我自己上传的。

## 删除与回收站

```sh
pan files trash <空间ID> <文件ID> --dry-run           # 移到回收站，可恢复
pan files trash-folder <空间ID> <文件夹ID> --dry-run
pan files trash-many <空间ID> --ids <ID,ID> --dry-run
pan recycle list <空间ID>
pan recycle restore <空间ID> --ids <ID,ID> --dry-run
pan recycle purge <空间ID> --ids <ID,ID> --dry-run    # 彻底删除，不能恢复
pan spaces delete <空间ID> --dry-run                   # 只限我的空间，不能恢复
```

别人空间里只能删我自己上传的；文件夹里只要有别人上传的内容就不能删整个文件夹。CLI 不提供“清空回收站”。

## 空间

```sh
pan spaces create --name 品牌片交付 --dry-run
pan spaces rename <空间ID> --name 新名字 --dry-run
```

名称 1–30 字，过敏感词检查。空间数量上限同网页会员权益（`quota_exceeded`）。
