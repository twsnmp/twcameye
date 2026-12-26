# twCamEye

**twCamEye** is a local-first AI video investigation desktop application in the TWSNMP series, built with **Wails v3.2 (FluidUI)** and **Go 1.27 (`github.com/mattn/tensai`)**.

PC に保存されたドライブレコーダーや防犯カメラの動画から、ローカル AI を中心に「人・動物（クマ等）・車・ナンバープレート・音声イベント」を解析し、自然言語検索で該当場面の静止画リストと調査レポートを作成します。

## Features

- **Single Binary / Zero External Dependencies**: Pure Go ベース、`bbolt` 組み込み DB、`ffmpeg` 等の外部 CLI 非依存
- **Wails v3.2 FluidUI**: WebView / Node.js を使わない GPU 描画ネイティブ UI（Docking Panels / Video / Data Grid / Map / PDF Viewer）
- **Local-First AI (`mattn/tensai`)**: オフラインでの自然言語検索・セマンティック検索・要約・音声解析（外部 VLM/LLM プロバイダ切替にも対応）
- **Dashcam & Security Camera Ready**: 移動カメラ（GPS 連動）と固定カメラ（設置場所・背景差分）の両方を統一的に管理
- **Cross-Platform Desktop Packaging**: macOS Universal（`.app` / 署名・公証済み `.pkg`）、Windows（`.zip` / NSIS / MSIX）、Linux（`.tar.gz` / AppImage / deb / rpm）に対応

## Requirements

- [mise](https://mise.jdx.dev/)（`mise.toml` による Go 1.27 および `GOEXPERIMENT=simd` の管理）
- [Wails v3 CLI](https://v3.wails.io/)（v3.2.0+ / FluidUI 対応版）
- Linux でビルドする場合: `sudo apt-get install -y libgtk-4-dev build-essential pkg-config`

## Development

```bash
# ツールチェーン（Go 1.27）のインストール
mise install

# 開発モード起動（GOEXPERIMENT=simd, -tags wgpu24）
mise run dev

# デスクトップバイナリのビルド
mise run build

# 静的解析・テスト実行
mise run vet
mise run test

# FluidUI ヘッドレススクリーンショット撮影
mise run shot

# FluidUI ビジュアルエディタ / ライブインスペクタ起動
mise run constructor

# ビルド成果物のクリーンアップ
mise run clear

# macOS Universal パッケージのビルド・署名・公証
mise run release-mac
```

プラットフォーム別タスクは `wails3 task`（`Taskfile.yml` / `build/`）から直接実行することもできます（例: `wails3 task darwin:package:universal`, `wails3 task windows:build ARCH=amd64`, `wails3 task linux:build ARCH=amd64`）。

## Documentation

- [SPEC.md](./SPEC.md) — 機能・アーキテクチャ仕様書
- [AGENTS.md](./AGENTS.md) — AI コーディングエージェント向け開発ガイドライン

## License

Apache-2.0
