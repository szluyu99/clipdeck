# ClipDeck

ClipDeck 是 macOS 上的剪贴板历史和片段工具，用 [MyGo](https://github.com/egoist/mygo) 的原生 UI 写成。它参考了 Maccy 的核心用法：按快捷键唤出面板，搜索后复制。整个程序是一个纯 Go 的单文件应用，没有用 cgo。

## 功能

- **剪贴板历史**：自动记录复制过的文本和图片，最多 100 条。历史条目可以置顶，置顶的条目不会被自动淘汰，也不会被「清空历史」删掉。
- **片段**：常用文本可以长期保存。片段可以改名，可以拖动排序，也可以用按钮或快捷键排序。
- **搜索**：按标题、正文和标签搜索。
- **悬浮预览**：只有条目显示不全时才出现，比如多行文本、超出一行的长文本、图片。鼠标停一会儿，面板右侧显示完整内容或原图；鼠标可以移到预览上滚动查看。等待时间可以在设置里调整。
- **出现位置**：可选屏幕上方、屏幕中间、屏幕下方、跟随鼠标，或者上次的位置。面板空白处都可以拖动。
- **钉住**：点面板右上角的图钉，点别的地方面板也不会收起，复制后也保留。
- **菜单栏图标**：菜单栏有一个剪贴板图标，点开能显示面板、进设置、退出；快捷键万一被别的应用占住，也能从这里打开面板。可以在设置里关掉。
- **设置**：可以自定义唤起快捷键（按 Esc 取消，按「恢复默认」拿回 ⌘⇧Space）、最多保存多少条历史、开机启动、是否显示菜单栏图标，并能看到内存占用和数据、图片占用的磁盘空间。
- **复制方式**：单击复制或双击复制；复制后可以选择关闭面板，也可以保持打开。

## 快捷键

| 操作 | 快捷键 |
|---|---|
| 唤出 / 收起面板 | ⌘⇧Space（可在设置里改） |
| 菜单栏图标 | 点一下打开菜单，可以显示面板（可在设置里关掉） |
| 收起面板 | Esc / ⌘W |
| 移动选中项 | ↑ / ↓ |
| 选中第 N 行（已选中时再按一次即复制） | ⌘1 – ⌘9 |
| 复制选中项 | Enter |
| 切换历史 / 片段 | Tab |
| 回到搜索框 | ⌘F |
| 收藏历史条目为片段 | ⌘S |
| 置顶 / 取消置顶（历史） | ⌘P |
| 删除 | ⌘D |
| 片段改名 | ⌘R |
| 片段上移 / 下移 | ⌘[ / ⌘] |
| 设置 | ⌘, |

## 数据

所有数据只存在本机：`~/Library/Application Support/ClipDeck/snippets.json`，图片存在同目录的 `images/` 下。设置里可以直接打开这个文件夹。每张图片旁边有一份 128 像素的小图（`<名字>.png.small`），列表和缩略图读这份小图，不用每次把原图解码一遍。

## 开发

需要 Go 1.27 及以上版本。

```bash
go test ./...
go run .
```

打包用的 MyGo 命令行工具已在 `go.mod` 里锁定版本，不用另外安装：

```bash
go tool mygo build                      # 本机平台，产物在 dist/
go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64
go test -bench . -run xxx               # 性能基准：满 100 条历史时的一帧、搜索、记录一次复制
```

## 下载与发版

打包好的安装包在 [Releases](https://github.com/szluyu99/clipdeck/releases)：

| 平台 | 文件 |
|---|---|
| macOS（Intel 和 Apple 芯片通用） | `clipdeck-<版本>.dmg` |
| Windows | `clipdeck-setup-<版本>-<架构>.exe` 安装版，`ClipDeck-portable-<架构>.exe` 免安装版 |
| Linux | `.deb`、`.rpm`、`.tar.gz` |

应用没有签名：macOS 第一次打开时要右键点"打开"，或者执行 `xattr -cr /Applications/ClipDeck.app`；Windows 会弹出 SmartScreen 提示，点"仍要运行"。Windows 和 Linux 版还没在真机上测过，属于实验版本。

发新版本的步骤：改 `mygo.json` 里的 `version`，提交，然后推送同名 tag。

```bash
git tag v0.2.0 && git push origin v0.2.0
```

[`.github/workflows/release.yml`](.github/workflows/release.yml) 先跑测试，再同时打包三个平台，上传到这个 tag 的 Release 并发布。在 Actions 页面手动运行这个工作流时，只打包不发布，产物可以在运行记录里下载。

## 许可

MIT
