# rcmd-nsgo

[English](README.md) · **简体中文** · [日本語](README.ja.md) · [繁體中文](README.zh-TW.md) · [한국어](README.ko.md)

[![Release build](https://img.shields.io/github/actions/workflow/status/zhuhaoxlj/rcmd-nsgo/release.yml?branch=main&label=Release%20build)](https://github.com/zhuhaoxlj/rcmd-nsgo/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/zhuhaoxlj/rcmd-nsgo)](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)
[![MIT License](https://img.shields.io/github/license/zhuhaoxlj/rcmd-nsgo)](LICENSE)
[![Go 1.27.3+](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%28Xorg%29-blue)](#windows-和-ubuntu)
[![GitHub stars](https://img.shields.io/github/stars/zhuhaoxlj/rcmd-nsgo?style=social)](https://github.com/zhuhaoxlj/rcmd-nsgo/stargazers)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/rcmd-nsgo)

一个用 [NSGo](https://nsgo.dev/zh/) 复刻 [rcmd](https://lowtechguys.com/rcmd/) 的 macOS 菜单栏应用：按住右 Command 键，按应用对应的字母，松开即切换。

本项目是独立实现，不包含 rcmd 的代码。行为与协议参考见 [docs/REVERSE-ENGINEERING.md](docs/REVERSE-ENGINEERING.md)。

## 界面

![设置：键位图谱](site/screenshots/settings-shortcuts.png)

![设置：通用选项](site/screenshots/settings-general.png)

## 功能

- 按住右 Command 显示应用切换面板（字母 + 应用图标 + 窗口数）。
- 按字母选中，松开右 Command 聚焦对应应用；未运行的应用会启动。
- 左 Command 保留给应用自己的快捷键，例如在 Chrome 中用左 ⌘+W 关闭标签页。
- 按住右 Command 期间键盘由切换器接管：不是有效字母的键也会被吞掉，不会漏给前台应用去执行 ⌘W 关标签页、⌘R 刷新之类的操作。
- 按住触发键，再按 `Option + 空闲字母`，可给尚未绑定的前台应用分配字母。已有绑定在设置里修改。
- 设置窗口里每个 app 的字母都就地可改：点字母格，直接按你想要的键（按退格取消），不需要先删再分配。下面列出正在运行、且有窗口的应用，每行有「分配 / 移除」按钮和可写的字母格；每行还有一个「忽略」按钮，点一下就把该 app 移进下方的忽略列表（在忽略列表里可再移除）。被忽略的 app 即使有分配字母也不会出现在切换面板。
- 「不显示面板（盲操）」开关：打开后按住触发键不弹面板，直接按字母就切换。它同时让枚举跳过图标与窗口计数，一次列举从约 64 ms / 90 KiB 降到约 18 ms / 1 KiB。
- `Esc` 取消本次切换。
- 动态字母：没有静态分配的应用按名称获得可用字母。
- 窗口数只统计真正的窗口：app 常驻的 36×22 之类辅助对话框不算，避免把单窗口的 app 报成「2 windows」。
- 菜单栏图标：打开设置、暂停切换、跳转辅助功能设置、退出。
- 设置窗口：权限状态、字母分配、忽略列表、登录启动等。
- 中文界面，默认中文；设置窗口里的「语言」可切到 English，立即生效，选择会记住。

## Windows 和 Ubuntu

两个版本面向 x86-64，支持切换已有窗口的应用，并可以在设置中分配字母。三个平台的安装包均可从 [GitHub Releases](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest) 下载。

- **Windows**：运行下载的 `*-windows-x64-setup.exe` 安装。按住空格右侧的 Alt（AltGr），按字母后松开切换。需要为当前应用分配字母时，按住触发键再按左 Alt 加字母。
- **Ubuntu**：同一个 amd64 安装包支持 Ubuntu 22.04 和 24.04 LTS。请在登录界面选择「Ubuntu on Xorg」，然后在下载目录运行 `sudo apt install ./rcmd-nsgo-*-linux-x64.deb`。APT 会安装发行版自带的 GTK 4。按住空格右侧的 Alt（AltGr），按字母后松开切换。

使用 `make windows` 和 `make ubuntu` 生成安装包及 SHA-256 校验文件，输出到 `dist/releases/`。Windows 打包需要 `makensis`，Ubuntu 打包需要 `dpkg-deb` 或可运行 Debian 容器的 Docker。

## 宣传页

在线地址：<https://zhuhaoxlj.github.io/rcmd-nsgo/>

宣传页和 Three.js 火箭场景都在 `site/`。本地通过 HTTP 预览，浏览器才能加载 ES 模块：

```sh
python3 -m http.server 8000 --directory site
```

打开 <http://localhost:8000/>。按住 ⌘ 再按字母，或直接点一个应用，可以试用切换面板。

## 架构

```text
rcmd-nsgo（Go + NSGo）
   │  JSON Lines（stdin/stdout）
   ▼
rcmd-helper（Swift）
   │  CGEventTap / NSWorkspace / AXUIElement
   ▼
macOS
```

- **rcmd-nsgo**：界面、设置、状态机。NSGo 负责原生 AppKit 视图、面板与托盘。
- **rcmd-helper**：监听全局键盘、枚举/激活应用、枚举/聚焦/最小化窗口。与 rcmd 借助 Hammerspoon 的分工相同。

启用应用时用 LaunchServices（`NSWorkspace.openApplication`）而不是 `NSRunningApplication.activate(options:)`：后者在近几版 macOS 上返回 `true` 却不会真的把 app 提到前面。打开已在运行的 app 只会激活它，不会多开一个实例。

### 排查切换延迟

卡顿后可以从 macOS 统一日志读取最近的切换记录：

```sh
/usr/bin/log show --last 15m --style compact \
  --predicate 'subsystem == "dev.mark.rcmdnsgo" AND category == "switch-latency"'
```

同一个 helper 进程内，`hold` 关联松手、面板刷新和激活，`req` 关联单次 helper 请求。带 `Us` 后缀的值以微秒为单位。

- `release` 记录 helper 何时收到修饰键事件，或由 watchdog 补报松手。`eventAgeUs` 为 `-1` 时没有可用的系统事件时间。`capturedKeyDowns` 记录这次按住期间被拦截的按键次数，不含已拦截按键的自动重复。为零时，`hold_no_key_down` 额外记录按住与松开时的安全输入状态，以及松开时监听是否启用。单按右 Command 也会产生这条日志。
- `keyboard_context` 在按下右 Command 时已启用安全输入，或松开时没有捕获到任何按键的情况下，后台采样前台应用（`frontPID`、`frontBundle`、`frontName`）和系统报告的安全输入持有者（`ownerPID`、`ownerBundle`、`ownerName`）。两者可能不同。`ownerPID=0` 表示未取得持有者，不能据此认定是前台应用。`sampleDelayUs` 和 `secureInputAtSample` 可用来判断采样是否晚于状态变化。诊断不会记录按键内容。
- `hold_begin` 标记右 Command 触发。`shortcut_key` 记录字母键识别结果，`shortcut_go` 记录是否选中目标以及为何没有发起切换。两者都用 `hold` 关联，只记录判断结果，不记录字母键或键码。
- `activate_queued` 和 `activate_begin` 标记请求进入 helper 和开始处理的时刻。`goQueueUs` 是 Go 界面队列等待时间，`helperQueueUs` 是 helper 主队列等待时间。`apps_begin`、`apps_done` 记录应用列表刷新，`counts_begin`、`counts_done` 和 `apps_slow_ax` 记录后台窗口统计。
- `ax_windows`、`ax_filter`、`ax_raise` 分别记录目标窗口查询、筛选和抬起耗时。目标窗口操作共用 75 毫秒等待预算，超时后仍会提交应用激活。`open_submit` 到 `open_complete` 是系统打开请求的处理时间，`frontmost` 是 helper 观察到目标进入前台的时间。前台通知衡量应用激活，窗口最终绘制的时间仍需结合 WindowServer 日志分析。

## 构建

要求：

- macOS（本节命令用于构建 Apple Silicon 版）
- Go 1.27.3 或更新（NSGo 的要求）
- Xcode Command Line Tools（`swiftc`）

```sh
make helper   # 编译 Swift helper
make icon     # 由 packaging/icon/Icon.png 生成 AppIcon.icns
make build    # 构建 .app，放入 helper、重新签名、打包 dmg
```

应用在 `dist/rcmd-nsgo-<version>-macos_arm64/`。磁盘镜像、`.sha256` 和安装脚本在 `dist/releases/`。可以用 `make dmg` 单独重做镜像，也可用 `make build VERSION=…` 指定版本。

开发时可用：

```sh
make run
```

## 发布

[发布工作流](.github/workflows/release.yml)在推送到 `main` 或提交 PR 时测试、构建并校验三平台包。更新 `nsgo.yaml` 后，推送对应的 `v<version>` 标签会发布 macOS DMG、Windows EXE、Ubuntu DEB、校验文件和安装脚本。每个正式版本保留自己的标签和资产。

CI 上没有开发机那张证书（`CREATE_IDENTITY=0` 也不会现场造一张），所以默认是 **ad-hoc 签名**：它的 designated requirement 是 cdhash，等于每次更新都要重新授权。要固定身份就配上这四个 secret：

| secret | 内容 |
| --- | --- |
| `MACOS_SIGNING_P12` | 证书的 base64 `.p12`（`base64 -i cert.p12`） |
| `MACOS_SIGNING_P12_PASSWORD` | `.p12` 的密码 |
| `MACOS_SIGNING_KEYCHAIN_PASSWORD` | 临时钥匙串的密码，随便生成一个 |
| `MACOS_SIGNING_IDENTITY` | 证书的 common name，缺省用 `rcmd-nsgo Dev` |

两者都没有 notarize：用浏览器下载的 dmg 会被 Gatekeeper 拦下；`install.sh` 用 `curl` 下载不带 quarantine 属性，所以不受影响。

## 使用

1. 启动 app 时设置窗口会弹出，菜单栏出现 `⌘`；再次从 Finder 打开也会回到设置窗口。
2. 首次运行会请求辅助功能与输入监控权限；在系统设置中勾选 `rcmd-helper`（以及 `rcmd-nsgo`）。
3. 按住右 Command，面板出现。
4. 按应用对应的字母，松开右 Command。
5. 想固定某个字母：在设置窗口的字母分配区点选运行中的应用即可，或先填字母再点；也可以按住右 Command 按 `Option + 字母` 分配给当前前台应用。

## 权限

| 权限 | 用途 |
| --- | --- |
| 辅助功能 | 全局监听按键、读取/移动其他应用的窗口 |
| 输入监控 | 在 macOS 10.15+ 上接收全局键盘事件 |

重新构建或移动 app 后，可能需要在系统设置里重新授权。授权与构建的签名身份有关，详见下节。

## 签名与权限

macOS 把辅助功能与输入监控的授权绑定到应用的**代码签名**上，而不是路径。

- **ad-hoc 签名（`codesign -s -`）** 的 designated requirement 就是二进制的 cdhash。cdhash 是内容哈希，每次重新编译都会变，于是：系统设置里的开关还亮着（那是旧构建的记录），但新二进制匹配不上，app 里读到的仍是未授权。表现就是「面板里明明开了，app 却说没权限」。
- 本项目的 `make build` 默认用一张固定的自签名证书（`make signing-identity` 一次性创建，放在 gitignore 的 `.signing/` 里）。这样 designated requirement 变成 `identifier "dev.mark.rcmdnsgo" and certificate leaf = H"..."`，重建不再使其失效，授权只需给一次。

```sh
make signing-identity   # 只跑一次；没有它时 make build 会回退到 ad-hoc 并给出警告
make build
```

输入监控必须在系统设置里手动打开（系统只弹一次提示）。macOS 27 上辅助功能一栏已改名为「设备控制和数据访问」。

若某次仍然对不上，清掉旧记录再给一次：

```sh
tccutil reset Accessibility dev.mark.rcmdnsgo
tccutil reset ListenEvent dev.mark.rcmdnsgo
```

设置窗口在权限未就绪时会就地显示上面这段原因，不必再猜。

## 目录

```text
main.go                  NSGo 入口
internal/app/            状态机与界面
internal/helper/         helper 进程桥接
internal/model/          设置模型与持久化
helper/main.swift        Swift 原生 helper
docs/REVERSE-ENGINEERING.md  逆向笔记
```

## 已知限制

- 只复刻了应用级切换；窗口级切换器、每应用设置、Hide/Minimize 键尚未实现。
- 触发键按平台固定，macOS 为右 Command，Windows 和 Linux 为右 Alt。
- 面板不支持鼠标滚轮/键盘上下选择，只用字母。
- 动态字母排序是「当前应用优先，其余按名称」，与 rcmd 未逐项对齐。
- 构建产物使用项目自签名证书，只适合本机使用；换机器后需要重新跑一次 `make signing-identity` 并重新授权。

## 许可证

MIT License，见 [LICENSE](LICENSE)。
