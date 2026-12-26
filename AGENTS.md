# AGENTS.md — twCamEye 開発ガイドライン

本ファイルは `twCamEye` の実装・保守を担当する AI コーディングエージェント向けの作業規約である。機能要件およびフェーズ分割の正本は `SPEC.md` を参照すること。

## 1. 最優先ルール（厳守事項）

1. **外部依存なしの単一バイナリを維持すること**
   - `ffmpeg`、`ffprobe`、`python3` 等の外部 CLI コマンド呼び出し（`exec.Command`）を必須要件として組み込まないこと。
   - CGO 依存を安易に追加しないこと。OS ネイティブ API や GPU 連携が必要な場合は Pure Go または `purego` ベースを優先する。
   - 永続化は組み込み DB（`go.etcd.io/bbolt`）のみを使用し、外部 DB サーバーを前提としない。
2. **UI は Wails v3.2.0 FluidUI のみで実装すること**
   - HTML / CSS / JavaScript / TypeScript / Svelte / WebView フロントエンドを作成しないこと。
   - FluidUI は実験的機能であるため、API の細部が不明な場合は推測で書かず、ローカルの Wails v3.2 パッケージ定義や `fluid-components` テンプレート、`wails3 mcp` のツールを参照して確認すること。
3. **ローカル AI 完結（`github.com/mattn/tensai`）を基準に設計すること**
   - 外部 API キーが未設定（オフライン）でもアプリが起動・動作し、検索・閲覧・レポート出力が破綻しないこと。
   - 視覚認識（`VisionAnalyzer`）および動画デコード（`VideoDecoder`）は必ず Go のインターフェースで抽象化し、テスト用のモック実装を用意すること。
4. **秘密情報の保護**
   - 外部 LLM/VLM の API キーやユーザー動画データ・モデルキャッシュ（`.gguf` / `.safetensors` / `.cache`）をリポジトリにコミットしないこと。

## 2. ビルド・実行・検証コマンド

ツールチェーン（Go 1.27）と環境変数（`GOEXPERIMENT=simd`）は `mise.toml` で管理し、デスクトップ各 OS（macOS / Windows / Linux）のビルド・パッケージングは `Taskfile.yml` および `build/*/Taskfile.yml`（`-tags wgpu24` 有効）で行う。

```bash
# ツールチェーンのセットアップ
mise install

# Wails CLI バージョン確認（v3.2.0 以上）
wails3 version

# 開発起動（ホットリロード / GOEXPERIMENT=simd, -tags wgpu24）
mise run dev

# デスクトップバイナリビルド（本番: -tags production,wgpu24）
mise run build

# 静的解析・ユニットテスト実行（-tags wgpu24）
mise run vet
mise run test

# ビジュアルエディタ / ライブインスペクタ起動
mise run constructor

# ヘッドレス UI スクリーンショット撮影（CI / レイアウト確認用）
mise run shot

# ビルド成果物の削除
mise run clear

# macOS Universal パッケージのビルド・署名・公証
mise run release-mac
```

プラットフォーム別の個別ビルド・パッケージングは `wails3 task` で実行する（例: `wails3 task darwin:package:universal`, `wails3 task windows:build ARCH=amd64`, `wails3 task linux:build ARCH=amd64`）。Windows / Linux のリリースビルドと GitHub Release 作成は `.github/workflows/release.yml` で自動化されている。

## 3. 作業フローとフェーズ進行ルール

- `SPEC.md` の **Phase 1 → Phase 2 → Phase 3 → Phase 4** の順序で進め、前フェーズの受け入れ確認が完了するまで次フェーズの実装を混ぜないこと。
- 変更ごとに以下を実行し、失敗した状態で完了報告しないこと。
  1. `mise run vet`（または `go vet ./...`）
  2. `mise run test`（または `go test -tags wgpu24 ./...`）
  3. UI 変更を含む場合は `mise run shot`（`wails3 shot`）で描画確認を行う（または確認手順を明示する）。
- FluidUI や `mattn/tensai` の実験的仕様に起因する制約・不具合に当たった場合は、勝手に WebView へ切り替えたり外部 CLI 依存へ逃げたりせず、発生したエラーと回避案をユーザーに報告して判断を仰ぐこと。

## 4. コーディング規約

- パッケージ分割は `SPEC.md` セクション 3.1 の `internal/` 構成に従う。
- 重い処理（動画スキャン・フレーム抽出・AI 推論・PDF 生成）は必ずバックグラウンド goroutine で実行し、`context.Context` によるキャンセルと進捗通知を実装して FluidUI の描画スレッドをブロックしないこと。
- エラーは握りつぶさず、文脈を添えて `fmt.Errorf("...: %w", err)` でラップする。UI 側ではユーザーに分かる日本語メッセージとして通知する。
- 日本語ファイル名・日本語パス・タイムゾーン（JST 等）を含むドラレコ／防犯カメラ動画を前提にテストケースを作成すること。
