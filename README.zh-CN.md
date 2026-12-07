# ClipDeck

[![Release](https://img.shields.io/github/v/release/szluyu99/clipdeck?label=release)](https://github.com/szluyu99/clipdeck/releases)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

macOS 剪贴板历史与片段工具，基于 [MyGo](https://github.com/egoist/mygo) 原生 UI。单个 Go
可执行文件，不依赖 cgo 和 Electron。

**[English](README.md)**

## 功能

**历史**

- 记录复制的文本、图片和访达中复制的文件；默认保留 2000 条，可另设保留天数。置顶的条目不会被
  淘汰或清空。
- 识别颜色、链接、JSON 和文件路径：颜色显示色块，可复制为 HEX、RGB、HSL；链接显示网页标题；
  JSON 可复制为格式化或压缩形式；路径可在访达中打开。
- 显示每条复制的来源应用；分类栏可按类型、来源应用或时间（今天、昨天、最近 7 天、最近 30 天）筛选。
- 搜索图片中的文字：每张图片在本机用 Vision 识别中英文，搜索结果显示命中的那一行；也识别二维码。
  图片的「复制为…」菜单可复制图中文字、打开二维码链接或复制二维码内容。
- 跳过密码管理器标记为隐藏的内容，以及在设置中或从分类栏排除的应用中复制的内容。

**使用**

- ⏎ 复制，或复制后粘贴到之前的应用（由设置决定）；⌘⏎ 执行另一种。
- 保留格式：网页、文档中复制的文字会保存 HTML 和 RTF，复制回去时连同格式；⇧⏎ 复制纯文本
  （设置为纯文本时则带格式）。
- 合并复制：用 ⇧ 多选，按换行、空行、空格或逗号连接。
- 依次粘贴：多选后，在任意应用中每按一次 ⌘V 按选择顺序粘贴下一条。
- 中英文加空格：⌥⏎ 把 `用Go写的3个工具` 复制为 `用 Go 写的 3 个工具`，也可在设置中对所有文字
  复制生效。JSON、链接、路径不做修改。
- 文件：⌘O 打开，⌘R 在访达中显示，⌘L 快速查看，⌥⌘C 复制路径；可直接拖到其他应用。
- 图片：⌘O 打开，⌘L 快速查看，⌥⏎ 复制为 PNG 文件，可粘贴到访达；行内「复制为…」菜单可复制
  Markdown 图片链接、Base64（data URL）或压缩的 JPEG 文件。
- 文本转换：文字的「复制为…」菜单（⌘K 打开，方向键选择）只列出适用的转换：时间戳与日期互转、URL
  与 Base64 编解码、JSON 转义与反转义、大小写、去掉空行、合并为一行；链接还可去掉跟踪参数
  （utm_*、spm、fbclid 等）。
- 改后复制：在历史中对文字按 ⌘E，修改后 ⌘⏎ 复制；原记录保持不变。
- 查看全文：对文字按 ⌘L，在面板里查看整段内容，可在全文中搜索并高亮所有结果（⏎ / ⇧⏎ 上下跳转）；⌘⏎ 复制，Esc 返回。

**片段**

- 保存常用的文字和文件，⌘E 就地编辑，拖动或 ⌘[ / ⌘] 排序。

**菜单栏**

- 暂停记录 15 分钟、1 小时或直到手动恢复；忽略下一次复制。
- 清除最近 15 分钟、1 小时或今天的记录，10 分钟内可撤销。
- 快速切换中英文加空格、回车粘贴、操作音效。
- 记录到复制时图标显示对勾，暂停时显示暂停标记。

**其他**

- 面板可在当前应用的输入光标处打开（设置项）；应用不提供光标位置时在鼠标处打开。
- 分页设置，支持搜索；按类型配置行内按钮的显示与顺序；统计每日复制数、来源应用和重复最多的
  内容。
- 中英文界面，跟随系统或在设置中选择。
- 从本仓库 Release 签名自动更新；片段和设置的备份与恢复，可选连同历史和图片一起备份，用于换机。

## 安装

使用 [Homebrew](https://brew.sh)：

```bash
brew tap szluyu99/clipdeck https://github.com/szluyu99/clipdeck
brew trust --cask szluyu99/clipdeck/clipdeck
brew install --cask clipdeck
```

Homebrew 7 只加载已信任的第三方 tap 中的 cask（第二行）。

或从 [Releases](https://github.com/szluyu99/clipdeck/releases) 下载：

| 平台 | 文件 |
|---|---|
| macOS（通用） | `clipdeck-<版本>.dmg` |
| Windows | `clipdeck-setup-<版本>-<架构>.exe`、`ClipDeck-portable-<架构>.exe` |
| Linux | `.deb`、`.rpm`、`.tar.gz` |

macOS 版使用自签名证书，而非苹果开发者 ID。下载版首次打开需在「系统设置 → 隐私与安全性」中
允许，或执行 `xattr -dr com.apple.quarantine /Applications/ClipDeck.app`；Homebrew 安装无需
此步骤。Windows 和 Linux 版为交叉编译，未经真机测试。

首次启动后按 ⌘⇧Space 打开面板。粘贴到其他应用需要「辅助功能」权限，首次使用时会请求。

## 快捷键

| 操作 | 按键 |
|---|---|
| 打开 / 关闭面板 | ⌘⇧Space（可修改） |
| 直接打开片段 | 默认无（可设置） |
| 复制 / 复制并粘贴 | ⏎ / ⌘⏎（顺序由设置决定） |
| 带格式的文字复制为纯文本（设置为纯文本时则带格式） | ⇧⏎ |
| 文字：加空格或按原文复制 · 图片：复制为 PNG 文件 · 多选：依次粘贴 | ⌥⏎ |
| 多选 | ⇧↑ ⇧↓、⇧ 点击 |
| 选中第 N 行，再按一次复制 | ⌘1 – ⌘9 |
| 切换历史 / 片段 | Tab、⇧Tab |
| 搜索 | ⌘F |
| 存为片段 / 新建片段 / 编辑片段 | ⌘S / ⌘N / ⌘E（⌘R） |
| 修改历史文字后复制 | ⌘E，再按 ⌘⏎（⇧⌘⏎ 执行另一种） |
| 打开所选行的「复制为…」菜单 | ⌘K，再按 ↑ ↓ ⏎ |
| 查看文字全文 | ⌘L，再按 ⌘⏎ 复制 |
| 置顶 / 删除 | ⌘P / ⌘D |
| 打开（链接、文件、图片） | ⌘O |
| 在访达中显示 / 快速查看 / 复制路径 | ⌘R / ⌘L / ⌥⌘C（文件；⌘L 也适用于图片） |
| 移动片段 | ⌘[ / ⌘] |
| 缩放 | ⌘+ / ⌘- / ⌘0 |
| 依次清除搜索、多选或筛选，最后关闭面板 | Esc |
| 关闭面板 | ⌘W |
| 设置 | ⌘, |

## 数据

所有数据保存在本机 `~/Library/Application Support/ClipDeck/`：`snippets.db` 存放历史、片段、
设置和统计；`images/` 存放图片，每张附带一份 128 像素缩略图。存储是只追加的日志
（[buntdb](https://github.com/tidwall/buntdb)）：每次复制只追加一条，不重写整个历史；崩溃最多丢失
最后一次写入；文件变大后自动压缩。旧版本的 `snippets.json` 会在首次启动时导入，并保留为
`snippets.json.bak`。

## 开发

需要 Go 1.27 及以上。MyGo 命令行工具已在 `go.mod` 中作为 Go tool 锁定。

```bash
go test ./...                    # 无头测试，界面由 ui.NewTester 构建
go run .                         # 从源码运行
go tool mygo build               # 打包本机平台，输出到 dist/
go tool mygo generate .          # 修改文案后重新生成 locales/catalog_gen.go
go test -bench . -run xxx        # 基准测试，含 5000 条历史的场景（bench_big_test.go）
./scripts/mac-test.sh            # macOS 真机检查：剪贴板、按键、菜单栏、粘贴
```

`scripts/dev-app.sh` 构建 **ClipDeck Dev**（`dist/ClipDeck Dev.app`），与已安装版本并存，使用
独立的标识、数据目录、快捷键（⌘⇧B）和橙色图标。它使用 [mygo.json](mygo.json) 中的
`ClipDeck Dev Signing` 证书签名，重新构建后辅助功能权限仍然有效。`CLIPDECK_DEV=1 go tool mygo dev`
以 Dev 的名称、数据目录、快捷键和菜单栏图标运行源码，并在变化时自动重建；Dev 的包标识和应用图标
（由 `scripts/devicon.go` 生成）只来自 `dev-app.sh`。

界面文字位于 [locales/](locales/)：[zh-Hans.json](locales/zh-Hans.json) 为源语言，
[en.json](locales/en.json) 为译文。生成的访问器一并提交。

代码结构见 [README.md](README.md#code-layout)。

## 发版

1. 修改 [mygo.json](mygo.json) 的 `version`，并在 [CHANGELOG.md](CHANGELOG.md) 中添加
   `## x.y.z` 小节（更新提示显示该小节）。
2. 提交后推送 tag：`git tag vX.Y.Z && git push origin vX.Y.Z`。

[release.yml](.github/workflows/release.yml) 会运行测试、构建所有平台、发布 Release，并更新
`main` 上的 Homebrew cask。手动运行时只构建 `mygo.json` 中的版本，产物保存在 artifacts，不发布。

仓库 secrets：

| Secret | 用途 |
|---|---|
| `MYGO_UPDATER_PRIVATE_KEY` | 为更新清单签名；已安装的应用只接受用它签名的更新 |
| `MACOS_SIGNING_CERT`、`MACOS_SIGNING_CERT_PASSWORD` | 自签名代码签名证书的 base64 `.p12` 及其密码 |

固定的证书使辅助功能权限在更新后保持有效；缺少时构建为 ad hoc 签名，每次更新都需重新授权。
发布流程只使用名为 `ClipDeck Release Signing` 的签名身份。更换证书时，创建同名、Key Usage 与
Extended Key Usage 均为 critical「Code Signing」的证书，导出为 `.p12`，并替换上述两个 secret。

## 许可

MIT。[MyGo](https://github.com/egoist/mygo) 同为 MIT。
