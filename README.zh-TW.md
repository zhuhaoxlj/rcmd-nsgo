# rcmd-nsgo

[English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · **繁體中文** · [한국어](README.ko.md)

[![Release build](https://img.shields.io/github/actions/workflow/status/zhuhaoxlj/rcmd-nsgo/release.yml?branch=main&label=Release%20build)](https://github.com/zhuhaoxlj/rcmd-nsgo/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/zhuhaoxlj/rcmd-nsgo)](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)
[![MIT License](https://img.shields.io/github/license/zhuhaoxlj/rcmd-nsgo)](LICENSE)
[![Go 1.27.3+](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%28Xorg%29-blue)](#支援平台)
[![GitHub stars](https://img.shields.io/github/stars/zhuhaoxlj/rcmd-nsgo?style=social)](https://github.com/zhuhaoxlj/rcmd-nsgo/stargazers)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/rcmd-nsgo)

使用 [NSGo](https://nsgo.dev/) 開發的鍵盤應用程式切換器，靈感來自 [rcmd](https://lowtechguys.com/rcmd/)。按住右側觸發鍵，按下應用程式對應的字母，再放開觸發鍵即可切換。

[試用互動展示](https://zhuhaoxlj.github.io/rcmd-nsgo/) · [GitHub Releases](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)

## 介面

![設定：鍵位圖譜](site/screenshots/settings-shortcuts.png)

![設定：一般選項](site/screenshots/settings-general.png)

## 支援平台

| 平台 | 觸發鍵 | 安裝套件 |
| --- | --- | --- |
| macOS（Apple Silicon） | 右 Command | 從 GitHub Releases 下載 `.dmg` |
| Windows（x86-64） | 右 Alt（AltGr） | 從 GitHub Releases 下載 `.exe` 安裝程式 |
| Ubuntu 24.04（x86-64） | 右 Alt（AltGr） | 從 GitHub Releases 下載 `.deb`，登入時選擇 **Ubuntu on Xorg** |

Windows 和 Ubuntu 可切換已有開啟視窗的應用程式。同一個 amd64 安裝套件支援 Ubuntu 22.04 和 24.04 LTS 的 Xorg 工作階段。

## 使用方式

1. 開啟 rcmd-nsgo 即可進入設定。macOS 首次使用時，請依提示在「系統設定」授予輔助使用和輸入監控權限。
2. 按住觸發鍵，按應用程式對應的字母，放開觸發鍵即可切換。按 `Esc` 取消。在 macOS 上，已指定字母的應用程式如果尚未執行，也可透過快捷鍵啟動。
3. 在設定中為執行中的應用程式指定字母，或把特定應用程式從切換器排除。在 macOS 上，也能按住右 Command，再按 `Option` 加字母，將該字母指定給前景應用程式。

熟悉字母配置後，可以隱藏切換面板。在 macOS 上，左 Command 仍可用於前景應用程式自己的快捷鍵，例如 `⌘W` 和 `⌘R`。

## 從原始碼建置

需要 Go 1.27.3 或更新版本。`GO=go` 會使用 `PATH` 裡的 Go 執行檔。

```sh
make build GO=go
make windows GO=go
make ubuntu GO=go
```

- macOS 需要 Xcode Command Line Tools（`swiftc`）。使用 `make run GO=go` 啟動開發版本。
- Windows 打包需要 `makensis`。執行產生的 `*-windows-x64-setup.exe` 進行安裝。
- Ubuntu 打包需要 `dpkg-deb`，或能執行 Debian 映像的 Docker。在套件所在目錄執行 `sudo apt install ./rcmd-nsgo-*-linux-x64.deb` 安裝。

安裝套件與 SHA-256 校驗檔輸出至 `dist/releases/`。[發佈工作流程](.github/workflows/release.yml)會在推送到 `main` 或提交 Pull Request 時檢查三個平台的建置。推送與 `nsgo.yaml` 相符的版本標籤時，會一併發佈三個套件。

## 架構與疑難排解

Go 主程式負責介面與切換狀態，並透過標準輸入輸出以 JSON Lines 和原生輔助程式交換鍵盤及視窗事件。macOS 的輔助程式以 Swift 撰寫，Windows 和 Ubuntu 則在子行程執行 Go 後端。

macOS 的臨時簽名（ad-hoc）每次重建後可能需要重新授權。開發時可用 `make signing-identity` 建立固定簽名身分。權限重設和延遲診斷請參見[簽名與權限（简体中文）](README.zh-CN.md#签名与权限)與[切換延遲日誌](README.zh-CN.md#排查切换延迟)。

## 授權條款

採用 [MIT 授權條款](LICENSE)。
