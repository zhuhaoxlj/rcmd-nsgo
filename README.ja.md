# rcmd-nsgo

[English](README.md) · [简体中文](README.zh-CN.md) · **日本語** · [繁體中文](README.zh-TW.md) · [한국어](README.ko.md)

[![Release build](https://img.shields.io/github/actions/workflow/status/zhuhaoxlj/rcmd-nsgo/release.yml?branch=main&label=Release%20build)](https://github.com/zhuhaoxlj/rcmd-nsgo/actions/workflows/release.yml)
[![Latest release](https://img.shields.io/github/v/release/zhuhaoxlj/rcmd-nsgo)](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)
[![MIT License](https://img.shields.io/github/license/zhuhaoxlj/rcmd-nsgo)](LICENSE)
[![Go 1.27.3+](https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Ubuntu%20%28Xorg%29-blue)](#対応プラットフォーム)
[![GitHub stars](https://img.shields.io/github/stars/zhuhaoxlj/rcmd-nsgo?style=social)](https://github.com/zhuhaoxlj/rcmd-nsgo/stargazers)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/rcmd-nsgo)

[rcmd](https://lowtechguys.com/rcmd/) を参考に、[NSGo](https://nsgo.dev/) で開発したキーボード操作のアプリ切り替えツールです。右側のトリガーキーを押しながら対象アプリの文字キーを押し、トリガーキーを離すと切り替わります。

[操作できるデモ](https://zhuhaoxlj.github.io/rcmd-nsgo/) · [GitHub Releases](https://github.com/zhuhaoxlj/rcmd-nsgo/releases/latest)

## スクリーンショット

![設定：キーマップ](site/screenshots/settings-shortcuts.png)

![設定：一般オプション](site/screenshots/settings-general.png)

## 対応プラットフォーム

| プラットフォーム | トリガーキー | インストールパッケージ |
| --- | --- | --- |
| macOS（Apple Silicon） | 右 Command | GitHub Releases から `.dmg` を取得 |
| Windows（x86-64） | 右 Alt（AltGr） | GitHub Releases から `.exe` インストーラーを取得 |
| Ubuntu 24.04（x86-64） | 右 Alt（AltGr） | GitHub Releases から `.deb` を取得し、ログイン時に **Ubuntu on Xorg** を選択 |

Windows と Ubuntu では、ウィンドウを開いているアプリを切り替えられます。同じ amd64 パッケージが Ubuntu 22.04 と 24.04 LTS の Xorg セッションに対応します。

## 使い方

1. rcmd-nsgo を開くと設定画面が表示されます。macOS で権限を求められた場合は、「システム設定」でアクセシビリティと入力監視を許可します。
2. トリガーキーを押しながら対象アプリの文字キーを押し、トリガーキーを離します。`Esc` でキャンセルできます。macOS では、文字キーを割り当てたアプリが起動していない場合も、そのキーで起動できます。
3. 設定画面で、実行中のアプリに文字キーを割り当てたり、切り替えの対象から外したりできます。macOS では、右 Command を押しながら `Option` と文字キーを押すと、その文字を最前面のアプリに割り当てられます。

割り当てを覚えたら、パネルを非表示のまま切り替えることもできます。macOS の左 Command は、`⌘W` や `⌘R` など、前面にあるアプリのショートカットに使えます。

## ソースからのビルド

Go 1.27.3 以降が必要です。`GO=go` を指定すると、`PATH` 上の Go を使います。

```sh
make build GO=go
make windows GO=go
make ubuntu GO=go
```

- macOS のパッケージ作成には Xcode Command Line Tools（`swiftc`）が必要です。開発版は `make run GO=go` で起動できます。
- Windows のパッケージ作成には `makensis` が必要です。生成された `*-windows-x64-setup.exe` を実行してインストールします。
- Ubuntu のパッケージ作成には `dpkg-deb`、または Debian イメージを実行できる Docker が必要です。パッケージのあるディレクトリで `sudo apt install ./rcmd-nsgo-*-linux-x64.deb` を実行します。

パッケージと SHA-256 チェックサムは `dist/releases/` に出力されます。[リリースワークフロー](.github/workflows/release.yml) は `main` へのプッシュと Pull Request で 3 種類のビルドを確認します。`nsgo.yaml` と一致するバージョンタグをプッシュすると、3 つのパッケージがまとめて公開されます。

## 構成とトラブルシューティング

Go のメインプロセスが UI と切り替え処理の状態を管理し、キーボード入力やウィンドウ操作を担当するネイティブヘルパーと標準入出力を介して JSON Lines で通信します。macOS のヘルパーは Swift 製です。Windows と Ubuntu では Go のバックエンドを子プロセスで実行します。

macOS では、アドホック署名で再ビルドすると権限を再度許可する必要がある場合があります。ローカル開発では `make signing-identity` で継続して使える署名用 ID を作成できます。詳細は[署名と権限（简体中文）](README.zh-CN.md#签名与权限)と[切り替え遅延のログ](README.zh-CN.md#排查切换延迟)を参照してください。

## ライセンス

[MIT ライセンス](LICENSE)で公開しています。
