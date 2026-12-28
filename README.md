# WOLF CTI Lab

WOLF CTI Lab は、公開された脅威情報を Diamond Model で整理し、根拠を変えると判定がどう変わるかを検証できる研究用アプリケーションです。Vue の画面、Go の API と CLI、SQLite、WOLF Graph で構成されています。

- Google Threat Intelligence と JPCERT/CC の記事を収集し、ATT&CK、KEV、EPSS の参照資料と照合できます。
- 外部の AI サービスを使わずに4頂点の候補を抽出します。条件を満たす記事を下書きにし、人の判断を要する候補を Review Queue に送ります。
- 観測のみの判定と、根拠付きの推定を含めた判定を比較できます。最初は架空の演習ケースだけで試せます。

**[スクリーンショット付き操作ガイド](docs/guide/README.md)**　／　[初回公開の103ファイルと用途](docs/guide/FILES.md)

[解説スライド（PDF・25枚）](docs/guide/WOLF-CTI-Lab-Slides-JA.pdf) · [発表者ノート](docs/guide/SLIDES.md) · [検索できる全機能マニュアル（HTML）](docs/guide/README.md#materials)

資料は2026年12月28日の開発版で作成しました。記事から経路の候補を抽出する **Paths** は資料公開時点では開発版の機能です。

[自動処理とレビュー](packages/diamond/AUTOMATION.md) · [推論エンジン](packages/diamond/README.md) · [Raspberry Pi と VPS](deploy/README.md) · [セキュリティ](SECURITY.md) · [Apache-2.0](LICENSE)

1つの DB が1チームに対応し、認証された全員が全ケースを閲覧できます。研究用 DB、収集した記事の全文、ロゴやキャラクターの元画像は同梱していません。開発に参加する場合は最初に [Git の公開前チェック](SECURITY.md) を確認してください。

## Windows x64 で試す

Go 1.27.5 以上、Node.js 24 以上、Git、PowerShell を用意します。ローカルのデスクトップ版は GitHub OAuth の設定なしで試せます。

~~~powershell
git clone https://github.com/wolf-village-org/wolf-cti-lab.git
Set-Location wolf-cti-lab
npm --prefix docs/mock-src ci --ignore-scripts
node docs/mock-src/build.cjs
go build -trimpath -o bin/wolf-lab.exe .
go build -trimpath -o bin/wolf.exe ./cmd/wolf
.\start.ps1
~~~

起動後に [ローカル画面](http://127.0.0.1:8787/) を開く。停止は `.\stop.ps1`。新規DBの初回だけ `training` が入る。Diamond Model → Compare で2件の架空の事象を比較できる。空で始めるには `.\start.ps1 -Empty -Database .\new.db` のように別名を指定する。通常の保存先はこのディレクトリの wolf.db。設計モックを file:// で開いた時のブラウザ内データは独立しており、自動移行しない。

ローカル画面はこのPCを使える人が管理者として開ける。専用PCでの試用向け。プロキシやトンネルで公開しないこと。起動ごとにCLI管理用トークンが生成され、このシェルの環境変数に残る。CLIは同じシェルから使う。以下は停止状態からの例。

~~~powershell
$server = .\start.ps1
.\bin\wolf.exe put demo 0 examples/case.json
.\bin\wolf.exe list
.\bin\wolf.exe graph demo e1
.\bin\wolf.exe png demo event.png e1
.\bin\wolf.exe png demo knowledge.png
.\bin\wolf.exe comment demo 1 "確認しました"
.\bin\wolf.exe comments demo
.\bin\wolf.exe history demo
.\bin\wolf.exe csv demo entities.csv
.\bin\wolf-lab.exe backup wolf.db snapshot-01.db
.\stop.ps1
~~~

既存ケースには put の第2引数に取得した版番号を渡す。JSONはUTF-8（BOMなし）。get demo 1 で過去の版も取得できる。CSVは ID,Kind,Name 順の新しいエンティティのみ。import-csv demo 1 add.csv で指定版に追記する。重複IDは拒否。表計算用に先頭の数式記号をエスケープするため、完全な往復にはケースJSONを使う。認証トークンと研究データは共有しない。SQLiteや出力は暗号化されない。

## ケースの判定

サーバー版の Analysis → Inference で、SQLiteに保存したケースの版を使う。ローカルの [演習ケース](http://127.0.0.1:8787/#inference/training) では Infrastructure を選び、EV-01 を外すと Yes が Open に変わる。Reset で根拠を戻せる。

- Compare では2つのイベントの各項目に登録されたIDの集合を比較する。Entity では選んだIDがその項目に含まれるかを調べる。観測記録を初期条件とし、推定は明示的に採用した場合だけ使う。仮説、欠測、必要な根拠を外した項目は答えを保留する。
- Thread では発生・不発生と先行条件を指定する。発生集合を全列挙し、選んだ事象が肯定される例と否定される例を示す。上限は16事象。条件に両立する候補がなければ Conflict と表示する。
- Group は最初の事象で選んだ項目を基準に、2件目の分類案を検査する。提案の確信度と基準値は手入力。既存の活動群は書き換えない。

判定は読み取り専用。Save report を押すと、対象版、条件、判定、参照した根拠を下書きとして追加し、ケースの版を1つ進める。閲覧者は計算とJSONのダウンロードができる。判定は指定したモデルの範囲に限られる。[論文との対応と前提](packages/diamond/README.md)も参照。

## ビルドとテスト

Go 1.27.5、Node.js 26で確認。Bloodで生成した wolf.wasm は同梱。ソースからの初回ビルドと画面変更後は、先に Vue をビルドする。ローカル専用の画像がない場合は文字ロゴで起動する。HTTPではGo APIを使用する。ブラウザ内で保存するのは表示設定のみ。Chrome導入済みのWindowsでサーバーを停止してから `.\test-local.ps1` で一時DBを使った画面・競合・バックアップ復旧のテストを実行できる。

~~~sh
npm --prefix docs/mock-src ci --ignore-scripts
node docs/mock-src/build.cjs
go test ./...
go vet ./...
go build -o bin/wolf-lab .
go build -o bin/wolf ./cmd/wolf
node packages/wolf-graph/test.mjs
sh deploy/package.sh
~~~

Windows向けの再ビルドは出力名を .exe に変更する。上の最終行はLinux用の配布アーカイブ作成。LinuxでCLIだけ使う場合はWOLF_DBに保存先、WOLF_TOKENにランダムな32バイト以上の秘密値を設定し bin/wolf-lab を実行。待受は127.0.0.1:8787のみ。認証を一つも構成しないと起動しない。backup は起動中でも別名の新規ファイルへDBを複製して integrity_check を実施。復元時は停止してから別ディレクトリのコピーを WOLF_DB で指定する。古いWALファイルと混ぜないこと。

## GitHub アカウントで研究者を識別する場合

GitHub OAuth App のコールバックを https://自分のホスト/auth/callback に設定し、HTTPSでこのAPIへ転送する。次の環境変数を設定したプロセスでサーバーを直接起動する。

- WOLF_ORIGIN に https://自分のホスト
- GITHUB_CLIENT_ID と GITHUB_CLIENT_SECRET にOAuth Appの設定
- WOLF_USERS に数値のGitHub IDと権限を列挙。例は 123:admin,456:analyst,789:viewer
- 共有環境では WOLF_TOKEN を未設定にする。GitHub 認証と管理者キーの同時設定は起動時に拒否する。ローカル専用の start.ps1 は使わない。

/auth/login から開始。OAuth state とPKCEを使用し、GitHub側の数値IDで照合する。セッションはSecure、HttpOnly、8時間、各IDにつき最新1つ。サーバー再起動で失効。adminとanalystはケース編集可、viewerは閲覧・出力のみ。管理機能はadmin専用。Cloudflare AccessのJWTを信頼する方式は未実装。CLIはローカル管理キー専用。

## 情報収集と Enrichment

Windows 版・Linux 版ともにサーバー起動時に既存の SQLite に intel_* テーブルを追加する。旧ケースを書き換える移行処理はない。新機能は HTTP 版で利用できる。オフラインの HTML は引き続きデザインモック。

1. [Intel Inbox](http://127.0.0.1:8787/#inbox) の Import から CSV を選び、[演習データ](examples/intel-sample.csv)を取り込む。2回目は同じ内容をスキップする。
2. ケース training を選び [Enrichment](http://127.0.0.1:8787/#enrichment/training) を開く。Matches で候補を選ぶ。名称、別名、資料の照合語は大文字小文字や空白、末尾のピリオドを正規化する。別ケースでは種別も照合する。採用した資料・別ケースの引用文を次の照合対象に自動展開しない。照合対象にしたい識別子は Entity や調査メモに明記する。Entity の Aliases は1行1件。All entities で1件に絞り込める。
3. Add evidence で引用をケースに追加し、Reject で候補を棄却する。資料の版・参照先・判断者・判断日時・理由を保存する。採否はケースと候補の版ごとに一度確定する。関係や帰属、Diamond の各頂点の確定は研究者が行う。後からの変更は新しい版として登録する。別の人が変更した場合は再読込する。
4. Timeline で4頂点の内容と判断種別を表示し、Compare で2事象の頂点、根拠、日時、Phase、Result、Direction、Methodology、Resources を比較する。緑は同じ表記、Unknown は欠損。既存の Graph と Diamond の表示は引き続きケース単位。
5. As of は UTC 日末までにこの DB に保存されたケースの最新版と、その時点までに取得した公開済み資料で再計算する。日付のない事象は除外。資料の公開日が空なら取得日時を使う。後日入力した古い記事は入力前の分析には現れない。手動入力の自由記述の内容や当時の未収集情報まで復元する機能はない。

### RSS から Diamond Model まで

[Review Queue](http://127.0.0.1:8787/#review) で管理者が Enable を押すと、保存済みの記事に続いて今後の収集分も処理する。新規DBでは初期設定はオフ。Run on saved articles は保存済みの記事を1回処理する。Pause は自動判定を停止する。記事の定期取得は [Data Sources](http://127.0.0.1:8787/#management/feeds) の Schedule で別に設定する。

[自動処理の条件・手動レビュー・判定履歴](packages/diamond/AUTOMATION.md) も参照。

1. 管理者が Data Sources で必要な参照資料と RSS を取得する。定期実行は収集元ごとに設定する。ATT&CK と KEV は RSS の前、EPSS は RSS の後に実行すると初回から照合しやすい。
2. RSS 収集時に本文を抽出し、記事の版ごとに本文、取得状態、SHA-256、ルールの版と候補を SQLite に保存する。Google は配信内の本文を優先し、短い場合は許可した記事ページを参照する。JPCERT/CC の週報は対象節だけを読む。本文の取得や解析に失敗しても概要を閲覧できる。全文取得の保証はない。
3. Intel Inbox で記事を選ぶ。Article text で本文、Enrichment で本文中の CVE・ATT&CK ID・別名などとローカル資料との一致を確認できる。参照資料は記事表示時にも再照合する。識別子の言及だけで事象を作らない。
4. Diamond drafts では日英のルールで事例を最大8件に分け、各節に事象を示す記述と Capability、および他の頂点の手掛かりがあるときだけ候補を表示する。根拠のある頂点は Hypothesis、欠損は Unknown。公開日は発生日時に転用しない。複数事件の混同、否定表現の誤読、見落としがあり得る。
5. Review Queue では自動登録分を Registered、判断が必要な記事を Review に表示する。編集権限があれば候補を手動で下書きとして登録できる。Intel Inbox の Save draft case も利用できる。原案と完全に一致する未編集の初版のみ、自動処理で新しい版を追記する場合がある。下書きもチーム全員が閲覧できる。

### 記事を分類するルール

`diamond-2` は日英の本文を文ごとに読み、否定・仮定・演習や統計だけの表現を除外する。通常は同じ文を使い、指示語などでつながる場合だけ同じ段落の隣の文を参照する。番号付き事例は同じ節の最大7段落を使い、異なる攻撃者候補をまたいで統合しない。原則1事例1候補で、番号がない記事は最大1候補。複数の事件を網羅するものではない。脆弱性の影響を受ける製品名や公表した企業名を被害者として自動補完しない。

Intel Inbox の All results で以下の分類を絞り込める。

| 表示 | API の値 | 意味 |
|---|---|---|
| Diamond draft | draft | 事象を示す表現と手口、それ以外の頂点が少なくとも1つある |
| Lead only | partial | 手口とその根拠の抜粋を保持。ほかの頂点が特定できずケース化は保留 |
| No method | no_method | 事象に関係する語句はあるが近くに手口が見つからない |
| No signal | no_signal | 事象を示す記述を検出できない。事件がなかったことの証明にはならない |

サーバー起動時に従来の `diamond-1` から未ケース化の下書きをバックグラウンドで順次再計算する。保存済みの本文を使用し、記事の再取得は行わない。本文、ハッシュ、既存ケース、レビューには変更を加えない。すでにケース化した旧版の記事には新しい分類が付かない。

`extraction_test.go` に日英の肯定・否定・統計・注意喚起・文脈分離のテストがある。開発時に調整したテストなので、未見の記事での適合率や再現率は別の評価が必要。

### 収集元と保存

[Administration → Data Sources](http://127.0.0.1:8787/#management/feeds) から Run now で1回取得する。Schedule は初期状態で無効。管理者が有効にするとサーバー稼働中の次の巡回から開始する。1分に1回、期限を過ぎたものを1件ずつ確認する。同時実行は1件で、一時停止中に逃した更新の全件再生は行わない。Job monitor には最新30回を表示する。失敗時は取り込みをロールバックし、次回の予定または手動実行で再試行する。

| 収集元 | 初期間隔 | 保存するデータ |
|---|---|---|
| JPCERT/CC・Google Threat Intelligence | 60分 | タイトル、URL、日時、概要（最大1,600バイト）、抽出本文（最大512 KiB）、照合語、下書き |
| MITRE ATT&CK Enterprise | 7日 | STIX の識別子、別名、分類、説明の抜粋、uses の参照先。失効・非推奨レコードを新規採用しない |
| CISA KEV | 6時間 | 掲載日、CVE、製品名、説明 |
| FIRST EPSS | 24時間 | 配信 CSV とチームの最新ケース・最新版の収集記事をローカルで照合した CVE のスコア・パーセンタイル・算出日時。該当 CVE がなければ0件 |

接続先は公開元に固定。入力した URL は参照用に保存する。ケースの内容や識別子は収集先に送らない。Original source はユーザー操作でブラウザから開く。外部サイトに関する情報は閲覧前に確認する。

- 手動登録は1件ずつ、または UTF-8 の CSV・JSON 配列で1回500件、リクエスト8 MiB まで。CSV の列は Title,Source,URL,Published,Summary,Terms。Title と Source が必須。Published は YYYY-MM-DD または RFC3339、Terms は CSV では | 区切り、JSON では文字列配列。例は `[{"Title":"Lab note","Source":"Training","Terms":["Doc Viewer"]}]`。
- PDF は1件5 MiB 以下。要約と照合語は手動で登録する。ファイルは SQLite 内の専用テーブルで SHA-256 ごとに1つにまとめる。PDF の本文解析、無害化、クラウドへの転送は行わない。許可された資料のみ登録し、出典不明の原本は開かない。
- 資料は収集元・出典・URL（なければタイトル）単位で最新版の正規化済みレコードのハッシュを比較する。EPSS は CVE ごとに版管理。別の発行元の転載は自動的に独立した根拠と見なさない。Include past versions で旧版も確認できる。自動削除なし。Storage に本文・PDF の合計を表示する。管理画面の DB バックアップには資料、PDF、採否も含まれる。ケース JSON 出力には引用のみ含まれる。
- 同じチームの全員が収集資料と PDF を読める。admin と analyst は登録・審査ができる。収集設定と手動実行は admin 専用。MCP、内蔵 AI、外部サービスによる自動帰属は行わない。

### Intelligence API

すべて /api/v1 以下。認証と書き込みの条件は既存 API と共通。

| Method / Path | 用途 |
|---|---|
| GET intel | q、provider、screening、offset、versions=all で検索。1ページ25件 |
| GET intel/articles/{doc} | 本文、取得状態、ダイジェスト、照合結果、事象候補 |
| POST intel/articles/{doc}/case | Digest を指定して独立した下書きを作成。画面は Rules も送り、表示中にルールが変わった場合は再確認する。作成済み・不一致・事象なしは409 |
| GET intel/files/{hash} | 登録 PDF のダウンロード |
| POST intel/import?format=json または csv または pdf | JSON 配列、CSV 本文、または Doc と base64 の PDF を持つ JSON オブジェクト |
| GET intel/analysis/{id} | entity と asOf=YYYY-MM-DD は任意。資料候補は最新250件。ケース候補と事象は別枠 |
| POST intel/review/{id} | Ref、Decision（accepted または rejected）、Reason、任意の Entity。If-Match にケースの版番号が必要 |
| GET admin/feeds | 設定・保存量と収集履歴 |
| PUT / POST admin/feeds/{source} | Enabled・Minutes・Version による更新、または手動収集 |

オフラインの検証は `go test ./...`。実際の5配信元を検査する場合は WOLF_LIVE_TEST=1 を指定する。Chrome と Node、docs/mock-src の依存パッケージがある場合は WOLF_BROWSER_TEST=1 で一時 DB と空きポートを使う TestIntelBrowser を実行できる。

## Administration

起動時にSQLiteへ lab_members、lab_policy、lab_audit を追加する。既存のケースとコメントのテーブルは変更しない。管理画面はHTTP版の管理者向け。オフラインのHTMLモックには表示しない。

- [Members](http://127.0.0.1:8787/#management/members) でGitHubの数値ID、表示名、役割を登録する。初期状態は Pending。通知やGitHubへの照会は行わない。共有環境で WOLF_USERS に少なくとも1名の管理者を指定し、GitHubでログインした管理者が数値IDを確認して Active にする。有効化は該当OAuthアプリでのみ有効。変更・停止で本人の既存セッションが失効する。環境変数で指定したアカウントは設定を優先し、UIでは編集できない。
- [Storage](http://127.0.0.1:8787/#management/storage) はSQLiteの論理サイズ、DB・WAL・SHMファイル、管理画面で生成したバックアップ、ケース本文と旧版のサイズを表示する。Refresh で再取得する。
- Retention Policies は旧版、コメント、バックアップの見直し期限を0～3650日で設定する。0は期限なし。自動削除は行わない。
- Backup & Restore はDBと同じディレクトリの `<DB名>.backups` に整合性を検査したコピーを保存する。Verify はSQLiteの整合性と主要テーブルの存在を検査する。Download の内容は暗号化されていない。Restore copy は別のファイルを作る。稼働DBへの切替は旧版の権限や設定が適切か確認してから、停止後に `start.ps1 -Database <コピーのパス>` か WOLF_DB で行う。独立した保存先への退避は別途必要。
- Audit Logs にはケースの変更、コメントの追加、管理操作の直近500件を表示する。絞り込み後にJSON出力できる。ログイン履歴や改ざん防止機能は含まない。
- Settings の表示設定はブラウザごとに保存する。認証方法はサーバー側で設定する。

## API

/health 以外のデータ操作は認証必須。GitHubのセッションCookieまたは Authorization ヘッダーの Bearer 値を使用。書き込みには X-Wolf を 1 に設定する。ケース保存とコメントは If-Match に二重引用符付きのリビジョン番号が必要。新規は "0"、更新はGETのETagを使用。412は他者による更新、422は整合性エラー。更新の単位はケース全体。初期JSON形式は examples/case.json と model.go を参照。

| /api/v1 以下 | 用途 |
|---|---|
| GET /me、POST /logout | 現在のユーザーとログアウト |
| GET /workspace | 画面用。各ケースの最新版、直近250件の変更、全コメント、チームと自分の権限 |
| GET /stats | 最新版のケース・エンティティ・関係・事象などの件数 |
| GET /cases?q=文字列 | 最新JSONの部分一致。大文字小文字の正規化はASCII |
| GET /cases/{id}?rev=1 | 版指定は任意 |
| PUT /cases/{id} | JSONで新規作成または全体置換。上限8 MiB |
| GET /cases/{id}/history | 編集者・UTC日時・版番号 |
| GET または POST /cases/{id}/comments | 版に紐づくコメント。POSTの本文はプレーンテキスト |
| GET /cases/{id}/entities.csv | 一覧出力 |
| GET /cases/{id}/graph または /graph.png | エンティティ関係図。event=e1でダイヤモンドに切替。rev指定可 |
| GET /wolf.wasm | TypeScript連携用の同一モジュール |

IDはケース内で一意。observed は根拠、inferred は根拠と理由、hypothesis は理由が必要。未知の頂点にはエンティティを登録しない。スレッドは順序付き事象参照、活動群はスレッド参照。因果関係や帰属の自動判定、Leanでのモデル検証は行わない。コメントは別テーブルで版に紐づく。履歴は追記型で、共同編集時は先に保存した版を優先する。版ごとに全文保持するため容量に注意。

## WOLF Graph

packages/wolf-graph の Blood 0.0.25 ソース、生成済みWASM、GoとTypeScriptのアダプターを使用。既存の実測用描画コードから派生。再生成はそのディレクトリで Clang と wasm-ld を用意し blood build graph.draw --release --opt 3 --target wasm32-unknown-unknown --cdylib -o wolf.wasm を実行してGoを再ビルド。

Go版はwazeroで実行し、PNGは1024×576の点と線のみ。名称や方向はグラフJSONに保持。事象は4頂点5辺。通常は決定的な螺旋配置。最大1万ノード・5万辺は入力制限であり性能保証ではない。対話画面はVueとSVGで、PNG出力はWASMを使う。ブラウザ側のWASM高速描画は未接続。ATT&CKは参考一覧。Activity Threadsは時系列と共有エンティティ候補を示す。複数要素を含む頂点は先頭を図示し、編集はCLIで行う。新しい変更は再読み込みで取得する。ATT&CK の Enterprise STIX 2.1 と公開フィードは Intel Inbox から利用できる。汎用 STIX/TAXII 接続、汎用推論、改ざん防止監査は未実装。
