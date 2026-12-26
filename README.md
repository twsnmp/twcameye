# twCamEye

**twCamEye** is a local-first AI video investigation desktop application in the TWSNMP series, built with **Wails v3.2 (FluidUI)** and **Go (`github.com/mattn/tensai`)**.

PC に保存されたドライブレコーダーや防犯カメラの動画から、ローカル AI を中心に「人・動物（クマ等）・車・ナンバープレート・音声イベント」を解析し、自然言語検索で該当場面の静止画リストと調査レポートを作成します。

## Features

- **Single Binary / Zero External Dependencies**: Pure Go ベース、`bbolt` 組み込み DB、`ffmpeg` 等の外部 CLI 非依存
- **Wails v3.2 FluidUI**: WebView を使わない GPU 描画ネイティブ UI（Docking Panels / Video / Data Grid / Map / PDF Viewer）
- **Local-First AI (`mattn/tensai`)**: オフラインでの自然言語検索・セマンティック検索・要約・音声解析（外部 VLM/LLM プロバイダ切替にも対応）
- **Dashcam & Security Camera Ready**: 移動カメラ（GPS 連動）と固定カメラ（設置場所・背景差分）の両方を統一的に管理

## Requirements

- Go (latest stable)
- Wails v3.2.0+ (`wails3`)

## Development

```bash
# Run in development mode
wails3 dev

# Open FluidUI visual editor / live inspector
wails3 constructor

# Run tests
go test ./...

# Capture headless UI screenshot
wails3 shot
```

## Documentation

- [SPEC.md](./SPEC.md) — 機能・アーキテクチャ仕様書
- [AGENTS.md](./AGENTS.md) — AI コーディングエージェント向け開発ガイドライン

## License

Apache-2.0
