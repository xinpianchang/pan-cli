# 分享 / 成员 / 评论

## 分享（只管我自己创建的）

```sh
pan shares list --status available          # all / available / expired
pan shares get <分享短码>
pan shares visitors <分享短码>
pan shares create --space <空间ID> --ids <文件ID> --dry-run          # 分享几个文件
pan shares create --space <空间ID> --folder <文件夹ID> --dry-run     # 分享整个文件夹
pan shares update <分享ID> --expire-day 7 --password 1234 --can-download --dry-run
pan shares disable <分享ID> --off=true --dry-run                    # 关闭；--off=false 重新开启
pan shares delete <分享ID> --dry-run
```

`create` 返回分享 ID 和短码；分享链接是 `https://pan.xinpianchang.com/s/<短码>`。创建后用 `update` 设有效期、密码、下载、转存、评论、画质、防录屏；只传要改的项，没传的保持原值，关闭开关写 `--can-download=false`。画质 `--quality` 只能是 VIDEO_1080P / VIDEO_4K / VIDEO_ORIGIN（后两档需会员）。不支持付费分享和邮件发送。分享次数上限同网页会员权益。

## 成员与邀请链接

```sh
pan members list <空间ID>                    # 别人的空间也能看（按网页角色）
pan members invites                          # 我发出的邀请链接
pan members invite <空间ID> --role viewMember --dry-run      # 只限我的空间
pan members invite-disable <空间ID> <邀请ID> --off=true --dry-run
pan members invite-role <空间ID> <邀请ID> --role editMember --dry-run
pan members set-role <空间ID> <成员用户ID> --role editMember --dry-run
pan members remove <空间ID> <成员用户ID> --dry-run
```

角色：`viewMember` 可查看、`editMember` 可编辑、`admin` 可管理。邀请链接是 `https://pan.xinpianchang.com/invite/<邀请ID>`。现在的邀请链接用一次就失效（网页同样）。成员上限同网页会员权益。

只有空间所有者能用 CLI 管理成员和邀请；在别人的空间里返回 `not_owner`。

## 评论（审片批注）

```sh
pan comments list <空间ID> <文件ID>
pan comments points <空间ID> <文件ID>                 # 时间轴打点
pan comments add <空间ID> <文件ID> --content "字幕错别字" --at 12.5 --dry-run   # 只限我的空间
pan comments add <空间ID> <文件ID> --content "同意" --reply-to <评论ID> --dry-run
pan comments review <评论ID> --status <处理状态> --dry-run
pan comments delete <评论ID> --dry-run
```

- 读评论：能看到文件就能读。
- 写评论：只限我是所有者的空间；删、标记只限我自己发的评论。不能修改已发的评论（网页也没有这个功能），要改就删掉重发。别人空间里返回 `not_owner`，请用户去网页评论。
- `--at` / `--at-end` 是视频秒数，`--page-number` 是 PDF 页码。`--mentions` 填成员用户 ID，会给对方发通知，发之前跟用户确认。
