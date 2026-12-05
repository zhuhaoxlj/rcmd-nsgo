# rcmd-nsgo

**English** · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [繁體中文](README.zh-TW.md) · [한국어](README.ko.md)

[![Release build](https://img.shields.io/github/actions/workflow/status/zhuhaoxlj/rcmd-nsgo/release.yml?branch=main&label=Release%20build)](https://github.com/zhuhaoxlj/rcmd-nsgo/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/zhuhaoxlj/rcmd-nsgo)](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)
[![MIT License](https://img.shields.io/github/license/zhuhaoxlj/rcmd-nsgo)](LICENSE)
[![Go 1.27.3+](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%28Xorg%29-blue)](#platforms)
[![GitHub stars](https://img.shields.io/github/stars/zhuhaoxlj/rcmd-nsgo?style=social)](https://github.com/zhuhaoxlj/rcmd-nsgo/stargazers)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/rcmd-nsgo)

A keyboard-driven app switcher built with [NSGo](https://nsgo.dev/), inspired by [rcmd](https://lowtechguys.com/rcmd/). Hold the right-side trigger key, press the letter shown for an app, and release the trigger to switch.

[Try the interactive demo](https://zhuhaoxlj.github.io/rcmd-nsgo/) · [GitHub Releases](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)

## Screenshots

![Settings: the keyboard map](site/screenshots/settings-shortcuts.png)

![Settings: general options](site/screenshots/settings-general.png)

## Platforms

| Platform | Trigger | Package |
| --- | --- | --- |
| macOS, Apple Silicon | Right Command | `.dmg` from GitHub Releases |
| Windows, x86-64 | Right Alt (AltGr) | `.exe` installer from GitHub Releases |
| Ubuntu 24.04, x86-64 | Right Alt (AltGr) | `.deb` from GitHub Releases. Select **Ubuntu on Xorg** at login |

Windows and Ubuntu switch between apps with open windows. The same amd64 package supports Ubuntu 22.04 and 24.04 LTS in an Xorg session.

## Using the switcher

1. Open rcmd-nsgo to bring up Settings. On macOS, grant Accessibility and Input Monitoring permissions if prompted. Both permissions are managed in System Settings.
2. Hold the trigger key and press the app's letter. Release the trigger to switch, or press `Esc` to cancel. On macOS, a pinned app can launch if it is closed.
3. In Settings, assign letters to running apps or exclude apps from the switcher. On macOS, hold Right Command and press `Option` plus a letter to assign that letter to the frontmost app.

The switcher can run with its panel hidden for switching by memory. On macOS, Left Command remains available for shortcuts in the foreground app, such as `⌘W` and `⌘R`.

## Build from source

Use Go 1.27.3 or later. `GO=go` tells Make to use the Go executable on `PATH`.

```sh
make build GO=go       # macOS: build, sign, and package a DMG
make windows GO=go     # Windows: create the x86-64 NSIS installer
make ubuntu GO=go      # Ubuntu: create the amd64 Debian package
```

- macOS packaging requires Xcode Command Line Tools (`swiftc`). `make run GO=go` starts the development build on macOS.
- Windows packaging requires `makensis`. Run the resulting `*-windows-x64-setup.exe` to install.
- Ubuntu packaging requires `dpkg-deb` or Docker with the Debian image. Install the downloaded `.deb` with `sudo apt install ./rcmd-nsgo-*-linux-x64.deb` from the package directory.

Packages and SHA-256 checksums are written to `dist/releases/`. The [Release workflow](.github/workflows/release.yml) checks all three builds on pushes to `main` and on pull requests. A version tag matching `nsgo.yaml` publishes the three packages together.

## Architecture and troubleshooting

The Go app owns the interface and switcher state. It exchanges JSON lines over standard streams with a native helper for keyboard events and window activation. On macOS the helper is written in Swift. Windows and Ubuntu run their Go backends in a child process.

On macOS, a new ad-hoc signed build can require Accessibility and Input Monitoring approval again. For local builds, `make signing-identity` creates a stable development signing identity. See the [detailed macOS notes (简体中文)](README.zh-CN.md#签名与权限) for permission recovery and [switch-latency logging](README.zh-CN.md#排查切换延迟).

## License

Released under the [MIT License](LICENSE).
