# ClipDeck

ClipDeck 是 macOS 上的剪贴板历史和片段工具，用 [MyGo](https://github.com/egoist/mygo) 的原生 UI 写成。它参考了 Maccy 的核心用法：按快捷键唤出面板，搜索后复制。整个程序是一个纯 Go 的单文件应用，没有用 cgo。

## 功能

- **剪贴板历史**：自动记录复制过的文本和图片，最多 100 条。历史条目可以置顶，置顶的条目不会被自动淘汰，也不会被「清空历史」删掉。
- **片段**：常用文本可以长期保存。按 ⌘E（或行尾的笔）面板就地变成编辑器，标题和正文一起改，⌘S 保存、Esc 取消；可以拖动排序，也可以用按钮或快捷键排序。
- **搜索**：按标题、正文和标签搜索。
- **悬浮预览**：只有条目显示不全时才出现，比如多行文本、超出一行的长文本、图片。鼠标停一会儿，面板右侧显示完整内容或原图；鼠标可以移到预览上滚动查看。等待时间可以在设置里调整。
- **出现位置**：可选屏幕上方、屏幕中间、屏幕下方、跟随鼠标，或者上次的位置。面板空白处都可以拖动。
- **钉住**：点面板右上角的图钉，点别的地方面板也不会收起，复制后也保留。
- **菜单栏图标**：菜单栏有一个剪贴板图标，点开能显示面板、进设置、退出；快捷键万一被别的应用占住，也能从这里打开面板。可以在设置里关掉。
- **设置**：可以自定义唤起快捷键（按 Esc 取消，按「恢复默认」拿回 ⌘⇧Space）、最多保存多少条历史、开机启动、是否显示菜单栏图标、按回车是只复制还是复制并粘贴、复制音效。
- **面板与设置不打架**：打开设置时面板先收起（它是浮在所有窗口之上的，留着会挡住设置），设置关掉后面板原位回来，搜索框接着能用。
- **复制方式**：单击复制或双击复制；复制后可以选择关闭面板，也可以保持打开。
- **粘贴到刚才的应用**（可选）：回车直接把内容粘到唤起面板之前的那个应用里，省一次 ⌘V；需要系统「辅助功能」权限。面板底部一直写着回车会做什么，另一个动作是 ⌘⏎。
- **面板可以缩放**：宽高都能拖，最窄 420 点（再窄行就挤了），大小会记住。

## 快捷键

| 操作 | 快捷键 |
|---|---|
| 唤出 / 收起面板 | ⌘⇧Space（可在设置里改） |
| 复制 / 复制并粘贴 | ⏎（按设置在两者之间选一个） |
| 另一个动作 | ⌘⏎ |
| 编辑片段（面板就地变编辑器） | ⌘E / ⌘R |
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

## 多语言

界面文字都在 [locales/](locales/) 下，每种语言一个 ARB 风格的 JSON：[zh-Hans.json](locales/zh-Hans.json)（源语言）和 [en.json](locales/en.json)。改文案只改这两个文件，`locales/catalog_gen.go` 是 `go tool mygo generate .` 生成的访问器，跟着一起提交。

设置里的「语言」可以选「跟随系统」、简体中文或 English，选择会记住；也可以用 `MYGO_LOCALE=en` 只对一次运行生效。整个应用一起切换，包括 MyGo 提供的菜单和控件。

```bash
go tool mygo generate .   # 改过 JSON 之后重新生成
```

## 代码结构

| 文件 | 内容 |
|---|---|
| [main.go](main.go) | 程序入口、`app` 的字段、启动流程 |
| [panel.go](panel.go) | 面板的窗口、出现位置、尺寸、显示与收起 |
| [view.go](view.go) | 面板的画面：标签页、列表行、底栏 |
| [rows.go](rows.go) | 列表的数据：过滤、刷新、折叠成一行、相对时间 |
| [card.go](card.go) | 悬浮预览卡片 |
| [copy.go](copy.go) | 复制、粘贴、音效 |
| [store.go](store.go) | 读写配置、清空历史、快捷键注册 |
| [settings.go](settings.go) | 设置窗口 |
| [editor.go](editor.go) | 面板内的片段编辑器 |
| [images.go](images.go) | 图片、缩略图、清理 |
| [hotkey.go](hotkey.go) | 快捷键的组合与显示 |
| [menubar.go](menubar.go) | 菜单栏图标 |
| [language.go](language.go) | 语言选择 |
| `sound_*.go` `paste_*.go` | 按平台分开：系统提示音、向别的应用粘贴 |
