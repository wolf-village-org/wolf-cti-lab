# 初回公開の103ファイル

[操作ガイド](README.md) · [初回コミット 25258f4](https://github.com/wolf-village-org/wolf-cti-lab/tree/25258f4fd7f5b2f2b103bc91378c058af96244ee)

初回公開時の構成です。以下のリンクは当時のファイルを開きます。後から追加したこのガイドと画像は103件に含めていません。

| 分類 | ファイル数 |
|---|---:|
| 画面・ブラウザテスト | 38 |
| Go本体・CLI・テスト・依存関係 | 28 |
| Diamond Model と推論 | 7 |
| WOLF Graph | 7 |
| 演習用データ | 3 |
| 起動・配布・運用 | 7 |
| Git・CI・公開前検査 | 10 |
| 文書・ライセンス | 3 |
| **合計** | **103** |

バイナリは WOLF Brush のフォントと WOLF Graph の WASM の2件です。実際の研究用DB、収集済み記事、バックアップ、個別の認証設定、Windows実行ファイル、ローカル専用の画像は含みません。

## 画面・ブラウザテスト　38件

| ファイル | 用途 |
|---|---|
| [`docs/mock-src/admin.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/admin.css) | 管理画面のスタイル |
| [`docs/mock-src/admin.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/admin.html) | メンバー・保存容量・バックアップ等の画面 |
| [`docs/mock-src/admin.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/admin.js) | 管理APIとの通信と確認ダイアログ |
| [`docs/mock-src/api.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/api.js) | ケースの読込、更新、API形式への変換 |
| [`docs/mock-src/app.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/app.css) | 共通レイアウトと画面幅別のスタイル |
| [`docs/mock-src/app.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/app.html) | ナビゲーション、Dashboard、編集フォーム |
| [`docs/mock-src/app.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/app.js) | Vueの初期化、画面遷移、ケース操作 |
| [`docs/mock-src/article.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/article.html) | 記事本文、事象候補、照合結果の表示 |
| [`docs/mock-src/automation.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/automation.css) | レビュー一覧と判定履歴のスタイル |
| [`docs/mock-src/automation.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/automation.html) | Review Queue と判定比較表 |
| [`docs/mock-src/automation.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/automation.js) | 自動処理の設定、レビュー操作、履歴取得 |
| [`docs/mock-src/build.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/build.cjs) | Vue画面を単体HTMLにまとめるビルド処理 |
| [`docs/mock-src/canvas.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/canvas.html) | グラフの表示設定 |
| [`docs/mock-src/contours.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/contours.html) | 背景の等高線を描くテンプレート |
| [`docs/mock-src/feeds.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/feeds.html) | 配信元の設定と収集ジョブの表示 |
| [`docs/mock-src/fixtures.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/fixtures.js) | 画面定義とオフライン演習用の架空データ |
| [`docs/mock-src/graph.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/graph.html) | Knowledge Graph の描画と操作 |
| [`docs/mock-src/inference.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/inference.css) | 推論画面のスタイル |
| [`docs/mock-src/inference.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/inference.html) | 問い、根拠、判定を表示するテンプレート |
| [`docs/mock-src/inference.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/inference.js) | 推論条件、判定の取得、レポートの保存 |
| [`docs/mock-src/intel.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/intel.css) | Inbox と Enrichment のスタイル |
| [`docs/mock-src/intel.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/intel.html) | 資料登録、検索、照合結果の画面 |
| [`docs/mock-src/intel.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/intel.js) | 収集、登録、根拠の採否を扱う画面処理 |
| [`docs/mock-src/library.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/library.html) | エンティティ、根拠、仮説、レポートの一覧 |
| [`docs/mock-src/management.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/management.html) | 操作履歴、データ管理、設定の画面 |
| [`docs/mock-src/package-lock.json`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/package-lock.json) | 画面の依存パッケージとバージョンの固定 |
| [`docs/mock-src/package.json`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/package.json) | npmスクリプトと画面の依存関係 |
| [`docs/mock-src/pages.css`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/pages.css) | ページごとのレイアウト調整 |
| [`docs/mock-src/test-article.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test-article.cjs) | 本文から下書きを作るブラウザテスト |
| [`docs/mock-src/test-automation.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test-automation.cjs) | 自動処理とレビューのブラウザテスト |
| [`docs/mock-src/test-inference.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test-inference.cjs) | 推論、条件変更、保存のブラウザテスト |
| [`docs/mock-src/test-intel.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test-intel.cjs) | 資料取込と Enrichment のブラウザテスト |
| [`docs/mock-src/test-live.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test-live.cjs) | サーバー接続時の操作と管理機能のテスト |
| [`docs/mock-src/test.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/test.cjs) | オフライン版の画面と操作のテスト |
| [`docs/mock-src/threads.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/threads.html) | Activity Threads の時系列表示 |
| [`docs/mock-src/type/WOLF-Brush.woff2`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/type/WOLF-Brush.woff2) | ローカル画像がない環境でも使える書体 |
| [`docs/mock-src/type/make.py`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/type/make.py) | WOLF Brush の生成スクリプト |
| [`docs/mock-src/workspace.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/docs/mock-src/workspace.html) | ケース一覧と詳細画面 |

## Go本体・CLI・テスト・依存関係　28件

| ファイル | 用途 |
|---|---|
| [`main.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/main.go) | サーバー起動、APIルート、ケースの版管理 |
| [`auth.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/auth.go) | ローカル認証とGitHub OAuth |
| [`web.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/web.go) | 画面配信とワークスペースの読込 |
| [`model.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/model.go) | ケースのデータ構造と入力検証 |
| [`storage.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/storage.go) | SQLiteのバックアップと統計 |
| [`articles.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/articles.go) | 許可した記事の取得と本文抽出 |
| [`feeds.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/feeds.go) | RSS、ATT&CK、KEV、EPSSの収集とスケジュール |
| [`intel.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/intel.go) | 収集資料の保存、手動取込と検索 |
| [`extraction.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/extraction.go) | 文章から事象候補と根拠を抽出 |
| [`enrich.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/enrich.go) | ケースと資料の照合、採用・棄却 |
| [`automation.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/automation.go) | 自動処理、レビュー、判定履歴 |
| [`inference.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/inference.go) | ケースの情報を推論エンジンに渡すAPI |
| [`graph.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/graph.go) | ケースや事象からグラフを構成 |
| [`management.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/management.go) | メンバー管理、設定、監査記録 |
| [`management_storage.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/management_storage.go) | 容量表示、バックアップ検証、復元用コピー |
| [`cmd/wolf/main.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/cmd/wolf/main.go) | コマンドラインからの操作 |
| [`go.mod`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/go.mod) | Goバージョンと依存モジュール |
| [`go.sum`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/go.sum) | 依存モジュールのチェックサム |
| [`articles_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/articles_test.go) | 記事の取得条件と下書き作成のテスト |
| [`automation_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/automation_test.go) | 自動判定、権限、重複処理のテスト |
| [`extraction_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/extraction_test.go) | 日英の候補抽出と除外規則のテスト |
| [`feeds_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/feeds_test.go) | 配信形式の読込と収集処理のテスト |
| [`inference_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/inference_test.go) | 推論APIの判定と入力検証のテスト |
| [`intel_browser_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/intel_browser_test.go) | 一時DBでのブラウザテストの起動 |
| [`intel_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/intel_test.go) | 資料登録、権限、版管理などのテスト |
| [`lab_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/lab_test.go) | ケースの読込・更新と認証のテスト |
| [`management_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/management_test.go) | 管理操作とバックアップのテスト |
| [`web_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/web_test.go) | ローカル画面とセッションのテスト |

## Diamond Model と推論　7件

| ファイル | 用途 |
|---|---|
| [`packages/diamond/engine.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/engine.go) | 候補の列挙、判定、一致度、活動群の分類 |
| [`packages/diamond/engine_test.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/engine_test.go) | 判定器を参照データと突き合わせるテスト |
| [`packages/diamond/Reference.lean`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/Reference.lean) | 論文のLeanプロジェクトで動かす参照値生成コード |
| [`packages/diamond/reference.js`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/reference.js) | デモとテストで使う計算済み参照値 |
| [`packages/diamond/demo.html`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/demo.html) | 推論エンジンの単体デモ |
| [`packages/diamond/README.md`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/README.md) | 論文と判定関数の対応、保証の範囲 |
| [`packages/diamond/AUTOMATION.md`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/diamond/AUTOMATION.md) | 記事の自動処理とレビューの仕様 |

## WOLF Graph　7件

| ファイル | 用途 |
|---|---|
| [`packages/wolf-graph/graph.blood`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/graph.blood) | Bloodによるグラフ描画のソース |
| [`packages/wolf-graph/graph.go`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/graph.go) | GoからWASMを呼び出す処理 |
| [`packages/wolf-graph/index.ts`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/index.ts) | TypeScript向けの接続コード |
| [`packages/wolf-graph/package.blood`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/package.blood) | Bloodのビルド定義 |
| [`packages/wolf-graph/package.json`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/package.json) | TypeScript側のパッケージ設定 |
| [`packages/wolf-graph/test.mjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/test.mjs) | WASM描画の動作テスト |
| [`packages/wolf-graph/wolf.wasm`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/packages/wolf-graph/wolf.wasm) | ビルド済みの描画モジュール |

## 演習用データ　3件

| ファイル | 用途 |
|---|---|
| [`examples/tutorial.json`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/examples/tutorial.json) | 初回起動時に読み込む Winter Invoice の演習 |
| [`examples/case.json`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/examples/case.json) | CLIから登録できる架空のケース |
| [`examples/intel-sample.csv`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/examples/intel-sample.csv) | 照合演習に使う2件の架空資料 |

## 起動・配布・運用　7件

| ファイル | 用途 |
|---|---|
| [`start.ps1`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/start.ps1) | Windowsでローカル版を起動 |
| [`stop.ps1`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/stop.ps1) | Windowsでローカル版を停止 |
| [`test-local.ps1`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/test-local.ps1) | 一時DBで操作と復元を確認 |
| [`deploy/README.md`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/deploy/README.md) | Raspberry Pi や VPS への導入手順 |
| [`deploy/package.sh`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/deploy/package.sh) | Linux版のビルドと配布用ファイルの作成 |
| [`deploy/wolf-cti.env.example`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/deploy/wolf-cti.env.example) | 環境変数の記入例 |
| [`deploy/wolf-lab.service`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/deploy/wolf-lab.service) | systemdのサービス定義 |

## Git・CI・公開前検査　10件

| ファイル | 用途 |
|---|---|
| [`.gitattributes`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.gitattributes) | 改行コードとバイナリの扱い |
| [`.gitignore`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.gitignore) | DB、個別設定、生成物等の追跡除外 |
| [`.githooks/commit-msg`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.githooks/commit-msg) | コミット文の検査 |
| [`.githooks/pre-applypatch`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.githooks/pre-applypatch) | パッチ適用前の検査 |
| [`.githooks/pre-commit`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.githooks/pre-commit) | コミット前の検査 |
| [`.githooks/pre-merge-commit`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.githooks/pre-merge-commit) | マージコミット前の検査 |
| [`.githooks/pre-push`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.githooks/pre-push) | 送信する参照と履歴の検査 |
| [`.github/workflows/verify.yml`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/.github/workflows/verify.yml) | GitHub Actions のテストと検査 |
| [`tools/git-guard.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/tools/git-guard.cjs) | 公開対象のパス、内容、履歴、作成者情報の検査 |
| [`tools/test-guard.cjs`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/tools/test-guard.cjs) | 架空の入力を使った公開前検査のテスト |

## 文書・ライセンス　3件

| ファイル | 用途 |
|---|---|
| [`README.md`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/README.md) | 導入方法、機能、API、既知の制約 |
| [`SECURITY.md`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/SECURITY.md) | 公開前の確認事項と運用上の注意 |
| [`LICENSE`](https://github.com/wolf-village-org/wolf-cti-lab/blob/25258f4fd7f5b2f2b103bc91378c058af96244ee/LICENSE) | Apache License 2.0 本文 |
