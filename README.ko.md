# rcmd-nsgo

[English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [繁體中文](README.zh-TW.md) · **한국어**

[![Release build](https://img.shields.io/github/actions/workflow/status/zhuhaoxlj/rcmd-nsgo/release.yml?branch=main&label=Release%20build)](https://github.com/zhuhaoxlj/rcmd-nsgo/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/zhuhaoxlj/rcmd-nsgo)](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)
[![MIT License](https://img.shields.io/github/license/zhuhaoxlj/rcmd-nsgo)](LICENSE)
[![Go 1.27.3+](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%28Xorg%29-blue)](#지원-플랫폼)
[![GitHub stars](https://img.shields.io/github/stars/zhuhaoxlj/rcmd-nsgo?style=social)](https://github.com/zhuhaoxlj/rcmd-nsgo/stargazers)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/rcmd-nsgo)

[rcmd](https://lowtechguys.com/rcmd/)에서 영감을 받아 [NSGo](https://nsgo.dev/)로 만든 키보드 앱 전환 도구입니다. 오른쪽 전환 키를 누른 상태에서 앱에 해당하는 문자 키를 누르고 전환 키를 놓으면 앱이 바뀝니다.

[데모 체험](https://zhuhaoxlj.github.io/rcmd-nsgo/) · [GitHub Releases](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)

## 스크린샷

![설정: 키 맵](site/screenshots/settings-shortcuts.png)

![설정: 일반 옵션](site/screenshots/settings-general.png)

## 지원 플랫폼

| 플랫폼 | 전환 키 | 설치 패키지 |
| --- | --- | --- |
| macOS(Apple Silicon) | 오른쪽 Command | GitHub Releases에서 `.dmg` 다운로드 |
| Windows(x86-64) | 오른쪽 Alt(AltGr) | GitHub Releases에서 `.exe` 설치 프로그램 다운로드 |
| Ubuntu 24.04(x86-64) | 오른쪽 Alt(AltGr) | GitHub Releases에서 `.deb` 다운로드 후 로그인 화면에서 **Ubuntu on Xorg** 선택 |

Windows와 Ubuntu에서는 열려 있는 창이 있는 앱으로 전환할 수 있습니다. 같은 amd64 패키지가 Ubuntu 22.04와 24.04 LTS의 Xorg 세션을 지원합니다.

## 사용 방법

1. rcmd-nsgo를 열면 설정 창이 나타납니다. macOS에서 권한을 요청하면 시스템 설정에서 손쉬운 사용 및 입력 모니터링을 허용합니다.
2. 전환 키를 누른 채 앱의 문자 키를 누르고 전환 키를 놓습니다. 취소하려면 `Esc`를 누릅니다. macOS에서는 문자가 지정된 앱이 꺼져 있어도 단축키로 실행할 수 있습니다.
3. 설정에서 실행 중인 앱에 문자를 지정하거나 전환 목록에서 앱을 제외할 수 있습니다. macOS에서는 오른쪽 Command를 누른 상태에서 `Option`과 문자 키를 누르면 현재 활성 앱에 해당 문자가 지정됩니다.

문자 배치에 익숙해지면 패널을 숨긴 상태로 앱을 전환할 수 있습니다. macOS의 왼쪽 Command는 `⌘W`와 `⌘R` 같은 활성 앱의 단축키에 계속 사용할 수 있습니다.

## 소스에서 빌드

Go 1.27.3 이상이 필요합니다. `GO=go`를 지정하면 `PATH`에 있는 Go 실행 파일을 사용합니다.

```sh
make build GO=go
make windows GO=go
make ubuntu GO=go
```

- macOS 패키지를 만들려면 Xcode Command Line Tools(`swiftc`)가 필요합니다. `make run GO=go`로 개발 버전을 실행할 수 있습니다.
- Windows 패키지를 만들려면 `makensis`가 필요합니다. 생성된 `*-windows-x64-setup.exe`를 실행해 설치합니다.
- Ubuntu 패키지를 만들려면 `dpkg-deb` 또는 Debian 이미지를 실행할 수 있는 Docker가 필요합니다. 패키지가 있는 디렉터리에서 `sudo apt install ./rcmd-nsgo-*-linux-x64.deb`를 실행합니다.

패키지와 SHA-256 체크섬은 `dist/releases/`에 저장됩니다. [릴리스 워크플로](.github/workflows/release.yml)는 `main`에 푸시하거나 Pull Request를 열 때 세 플랫폼의 빌드를 확인합니다. `nsgo.yaml`과 일치하는 버전 태그를 푸시하면 세 패키지가 함께 게시됩니다.

## 구조 및 문제 해결

Go 앱은 UI와 전환 상태를 관리합니다. 네이티브 헬퍼가 키보드 이벤트와 창 활성화를 담당하며, 앱과는 표준 입출력으로 JSON Lines 메시지를 주고받습니다. macOS 헬퍼는 Swift로 작성되었으며, Windows와 Ubuntu는 Go 백엔드를 자식 프로세스로 실행합니다.

macOS에서 임시(ad-hoc) 서명으로 다시 빌드하면 권한을 다시 승인해야 할 수 있습니다. 로컬 개발 시 `make signing-identity`로 같은 서명 ID를 계속 사용할 수 있습니다. [서명과 권한 안내(简体中文)](README.zh-CN.md#签名与权限)와 [전환 지연 로그](README.zh-CN.md#排查切换延迟)를 참고하세요.

## 라이선스

[MIT 라이선스](LICENSE)로 배포합니다.
