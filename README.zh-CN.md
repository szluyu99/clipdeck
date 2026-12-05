# ClipDeck

[![Release](https://img.shields.io/github/v/release/szluyu99/clipdeck?label=release)](https://github.com/szluyu99/clipdeck/releases)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

macOS 上的剪贴板历史和片段工具，用 [MyGo](https://github.com/egoist/mygo) 的原生 UI 画出来。
按快捷键唤出面板，搜一下刚复制的东西，回车复制。纯 Go 单文件，没有 cgo，也不是 Electron。

**[English](README.md)**

## 它做什么

- **剪贴板历史**：复制过的文本和图片自动记录，上限自己定（默认 100 条）。条目可以置顶，
  置顶的既不会被自动淘汰，也不会被「清空历史」删掉。
- **片段**：长期反复用的内容。按 ⌘E（或行尾的笔）面板就地变成编辑器，标题和正文一起改，
  ⌘S 保存、Esc 取消。可以拖动排序，也可以用 ⌘[ 和 ⌘] 挪。
- **搜索**：标题和正文都能搜；⌘F 把光标放回搜索框。
- **只看文字或只看图片**：列表里两种都有时，上面会出现一行分类——全部 / 文字 / 图片。一百行文字里夹着几张截图，想找那张图的时候很难翻。
- **悬浮预览**：只在条目显示不全时出现——多行文本、被截断的一行、图片。卡片开在条目旁边，
  可以滚动查看；等待时间在设置里调。
- **出现位置**：屏幕上方、中间、下方，跟随鼠标，或上次的位置。拖面板的任意空白处可以移动，
  拖边缘可以改大小。
- **面板会告诉你回车要做什么**：底栏一直写着「⏎ 复制 · ⌘⏎ 复制并粘贴」，跟着设置变；
  ⌘⏎ 永远做另外那件事。
- **粘贴到刚才的应用**（可选）：回车除了复制，还直接粘进唤起面板之前那个应用，省一次 ⌘V。
  需要系统「辅助功能」权限；粘不进去时面板会说原因。
- **复制音效**：让「复制成功」听得见，尤其面板复制完就收起的时候。
- **菜单栏图标**：点开能显示面板、进设置、退出。快捷键被别的应用占住时，这是进来的路。
- **中英双语**：跟随系统，或在设置里选。
- **自动更新**：每天在后台查一次，从本仓库的 release 下载签过名的更新，装好后提示重启；菜单栏「检查更新…」可以立刻查。
- **备份**：片段和设置可以导成一个 JSON 文件，换台 Mac 或者误操作之后导回来。历史不在备份里——那是你复制过的东西，不是你攒下来的东西。
- **只跑一个**：再次启动会把这次启动交给已经在跑的那一份并显示它的面板，而不是并排再开一个。

## 安装

macOS 上可以用 [Homebrew](https://brew.sh)：

```bash
brew tap szluyu99/clipdeck https://github.com/szluyu99/clipdeck
brew trust --cask szluyu99/clipdeck/clipdeck
brew install --cask clipdeck
```

Homebrew 7 只加载被信任的第三方 tap 里的 cask，所以要第二行。这样装的第一次打开不会被系统拦，
之后和下载版一样自己更新。

也可以从 [Releases](https://github.com/szluyu99/clipdeck/releases) 下载：

| 平台 | 文件 |
|---|---|
| macOS（Intel 和 Apple 芯片通用） | `clipdeck-<版本>.dmg` |
| Windows | `clipdeck-setup-<版本>-<架构>.exe` 安装版，或 `ClipDeck-portable-<架构>.exe` 免安装版 |
| Linux | `.deb`、`.rpm`、`.tar.gz` |

应用用的是自己的签名证书，不是苹果开发者 ID。macOS 第一次打开要右键点「打开」，或者执行
`xattr -cr /Applications/ClipDeck.app`。Windows 会弹 SmartScreen，点「更多信息」→「仍要运行」。
**Windows 和 Linux 版只是交叉编译出来的，没在真机上跑过**；macOS 才是这个项目真正对着写的平台。

装好之后：启动一次，然后按快捷键（没改过的话是 ⌘⇧Space）。应用留在菜单栏，从那时起你复制的
东西都会被记下来。

## 快捷键

第一行以外，每一个都能用鼠标完成；只有第一行是进来的路。

| 操作 | 快捷键 |
|---|---|
| 唤出 / 收起面板 | ⌘⇧Space（设置里可改） |
| 复制，或复制并粘贴 | ⏎（按设置选其一） |
| 上面那两件事的另一件 | ⌘⏎ |
| 在面板里编辑片段 | ⌘E 或 ⌘R |
| 收起面板 | Esc 或 ⌘W |
| 移动选中项 | ↑ / ↓ |
| 选中第 N 行；已选中时再按一次即复制 | ⌘1 – ⌘9 |
| 切换历史 / 片段 | Tab |
| 回到搜索框 | ⌘F |
| 把一条历史存成片段 | ⌘S |
| 新建片段 | ⌘N |
| 用浏览器打开链接 | ⌘O |
| 置顶 / 取消置顶（历史） | ⌘P |
| 删除 | ⌘D |
| 片段上移 / 下移 | ⌘[ / ⌘] |
| 设置 | ⌘, |

## 数据在哪

全部只在本机：`~/Library/Application Support/ClipDeck/snippets.json`，图片在同目录的
`images/` 下。设置里可以直接打开这个文件夹。

每张图片旁边存一份 128 像素的小图（`<名字>.png.small`），列表行画的是这份小图，所以画一行
不需要把整张截图解码一遍。配置文件是先写到旁边的临时文件再改名过去的，复制到一半崩掉也不会
留下一个读不出来的半个文件（那会被当成「没有历史」，然后被示例数据盖掉）。

## 怎么构建

需要 Go 1.27 以上。

```bash
go test ./...          # 单元测试，无头：面板由 ui.NewTester 构建
go run .               # 从源码跑
```

打包用的 MyGo 命令行工具已在 `go.mod` 里锁成 Go tool，不用另外装：

```bash
go tool mygo build                       # 本机平台，产物在 dist/
go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64
go test -bench . -run xxx                # 满 100 条历史时的一帧、一次搜索、记录一次复制
go tool mygo generate .                  # 改过文案之后
```

### 代码结构

| 文件 | 内容 |
|---|---|
| [main.go](main.go) | 程序入口、`app` 的字段、启动流程 |
| [panel.go](panel.go) | 面板的窗口、出现位置、尺寸、显示与收起 |
| [view.go](view.go) | 面板画什么：标签页、列表行、底栏 |
| [rows.go](rows.go) | 列表：过滤、刷新、每行折叠成的一行、相对时间 |
| [card.go](card.go) | 悬浮预览卡片 |
| [copy.go](copy.go) | 复制、粘贴、音效 |
| [store.go](store.go) | 读写配置、清空历史、快捷键注册 |
| [settings.go](settings.go) | 设置窗口 |
| [editor.go](editor.go) | 面板内的片段编辑器 |
| [images.go](images.go) | 图片、缩略图、清理 |
| [hotkey.go](hotkey.go) | 快捷键的组合与显示 |
| [menubar.go](menubar.go) | 菜单栏图标 |
| [language.go](language.go) | 语言选择 |
| [labels.go](labels.go) | 面板上的固定文案，按语言说一次 |
| `sound_*.go` `paste_*.go` | 按平台分开：系统提示音、向别的应用粘贴 |

### 多语言

界面文字都在 [locales/](locales/) 下，每种语言一个 ARB 风格的 JSON：
[zh-Hans.json](locales/zh-Hans.json)（源语言）和 [en.json](locales/en.json)。改文案只改这两个
文件，然后 `go tool mygo generate .` 生成 `locales/catalog_gen.go`；生成出来的访问器一起提交，
这样 `go build` 和 `go test` 都不需要这个工具。

没参数的文案会被 catalog 缓存；带参数的每次都要格式化，所以面板上的固定文案是按语言说一次，
而不是每行说一次（见 [labels.go](labels.go)）。

## 发版

改 [mygo.json](mygo.json) 里的 `version`，提交，然后推一个同名 tag：

```bash
git tag v0.5.1 && git push origin v0.5.1
```

[`.github/workflows/release.yml`](.github/workflows/release.yml) 先跑测试，再同时打包三个平台，
把产物传到这个 tag 的 Release 并发布。手动运行时只打包不发布，产物在运行记录的 artifacts 里。

## 许可

MIT。[MyGo](https://github.com/egoist/mygo) 也是 MIT。
