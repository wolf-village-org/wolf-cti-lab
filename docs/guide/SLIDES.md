# WOLF CTI Lab 全機能ガイド　発表者ノート

[スライド全25枚](WOLF-CTI-Lab-Slides-JA.pdf) · [操作ガイド](README.md) · [検索用マニュアルの使い方](README.md#materials)

2026年12月28日の開発版での説明です。資料の公開時点で、8・15〜17枚目に登場する **Paths** は開発版の機能です。記事番号は収集環境ごとに異なります。各画面の操作は演習ケースで試し、記事の分析例はスライドの画像を参照してください。

## 01　WOLF CTI Lab

公開された記事を集め、どの部分を根拠にし、どこまで判断できるかを説明します。前半の請求書メールは架空の演習です。後半では公開された記事から抽出した候補を使います。

## 02　目次

PDF の目次から各章に移動できます。本文右下のページ番号を選ぶと目次に戻れます。

- **03　調査の始め方**　同じドメインが示すこと
- **06　資料の収集と照合**　RSSと調査メモの取り込み
- **10　事象の整理と推論**　Diamond Model と判定の読み方
- **15　記事からの経路抽出**　経路の候補と前提の検証
- **18　仮説と報告**　反証の記録と結果の保存
- **20　チーム運用**　権限、バックアップ、外部連携

## 03　同じドメインなら、同じ攻撃なのか？

架空の演習 Winter Invoice です。2つの記録から確認できる共通点を先に尋ねます。接続先の一致だけで実行者を特定できるかも考えてもらいます。

演習用データを用意して起動したときは [Diamond Model](http://127.0.0.1:8787/#diamond/training) から開始します。

参照　演習ケース Winter Invoice、EV-01、EV-02、EV-03。examples/tutorial.json

## 04　Dashboard で調査を選び、Cases で記録する

調査中、確認中、下書きの合計が Active cases です。期間はケースの更新日が基準です。コメントを追加しても版番号は進みません。

参照　WOLF CTI Lab 全機能ガイド「Dashboard」「Cases」「Activity Log」

## 05　Knowledge Graph で対象の関係をたどる

表示を絞る操作と記録を変える操作を区別します。編集者がノードを動かすと配置を保存し、ケースの版が進みます。関係の詳細は JSON に、簡略図は PNG に出力できます。

参照　WOLF CTI Lab 全機能ガイド「Knowledge Graph」「Entities」「Evidence」

## 06　Data Sources で記事と参照資料を集める

新規DBでは定期収集はオフです。実行間隔の初期値はRSSが60分、ATT&CKが7日、KEVが6時間、EPSSが24時間です。管理者が設定し、Job monitor で直近30回の結果を確認します。

参照　WOLF CTI Lab 全機能ガイド「Data Sources」。配信元の定義は feeds.go

## 07　Intel Inbox で原文と抽出候補を確認する

サンプルCSVを取り込む場合は examples/intel-sample.csv を使います。CSVとJSONは一度に500件かつ8 MiBまで、PDFは1件5 MiBまでです。本文取得に失敗したときは概要が残ります。

参照　WOLF CTI Lab 全機能ガイド「Intel Inbox」。intel.go と extraction.go

## 08　保存済み49記事のうち、10記事がレビュー待ち

Review Queue の Enable で保存分と今後の収集分を処理します。Pause でも RSS の定期取得は続きます。Run on saved articles は停止中でも一括処理できます。

登録済み5件は自動下書きで、全件が正しいと評価した結果ではありません。7件は分岐3件、併用1件、時系列5件の重複を除いた数です。

参照　WOLF CTI Lab ローカル版、2026年12月28日の /api/v1/automation と /api/v1/admin/feeds の集計。全機能ガイド「今回の実例」

## 09　Enrichment で資料や過去のケースと照合する

As of で指定日のUTC日末時点に戻れます。Timeline と Compare では関連ケースの事象を比較し、Changes only で違いを確認できます。

ATT&CK Matrix は6戦術15手法の固定早見表です。収集した Enterprise ATT&CK レコードは Intel Inbox で確認します。

参照　WOLF CTI Lab 全機能ガイド「Enrichment」「ATT&CK Matrix」。enrich.go

## 10　Diamond Model で事象を4つの頂点に整理する

New event で時刻と段階を指定し、Event details で各頂点の根拠を確認します。発生時刻が分からないときは空欄にします。複数の対象や根拠がある頂点はケースJSON経由で編集します。

参照　Winter Invoice、E01 と EV-01。WOLF CTI Lab 全機能ガイド「Diamond Model」

## 11　Activity Threads で時系列と共通点を調べる

演習ではメール受信の翌日に別の部署が通信しています。Timeline から Diamond Model に戻り、何が共通で何が違うかを参加者に説明してもらいます。

参照　WOLF CTI Lab 全機能ガイド「Activity Threads」。examples/tutorial.json、E01 と E02

## 12　根拠を一つ外すと、判定は Yes から Open に変わる

Observed は根拠が必要です。Inferred は根拠と理由、Hypothesis は理由が必要です。仮説と欠測は既知値に含めません。Reset を押して元の結果に戻します。

4頂点の一致数は各1点の集計です。確率として解釈しません。

参照　Winter Invoice、EV-01 と EV-02。inference.go の evaluate 関数

## 13　事象の発生条件と、活動群への分類を検査する

代替条件は複数が同時に成り立つことを許します。Group の Unassigned には情報不足も含まれます。確信度と基準値は調査者の入力です。

参照　WOLF CTI Lab 全機能ガイド「Inference」。inference.go、packages/diamond/engine.go

## 14　推論エンジンは証拠と両立する候補を調べる

メールの演習で、セキュリティ製品の自動検査があっても、利用者のクリックまで否定できない理由を確認します。

複数経路の参照例36条件で Lean の候補集合と判定に一致しました。自然言語の抽出精度は別途評価が必要です。

参照　『Lean 4 によるダイヤモンドモデルの形式化と形式検証』の推論手続き。packages/diamond/Reference.lean、packages/diamond/engine.go、開発版の paths_test.go の TestPathLean

## 15　実例①　侵入方法が2種類あると、候補は3通り

Review Queue の Paths で「根拠を読む」を開きます。本文12行目の記述と、画面右上にある Pattern の表示を照らし合わせます。

AIを使わず、日英の辞書と構文規則で同じ文にある2〜4個の手段を探します。対象は通信、初期アクセス、認証、収益化です。複数記事をつないで事件の全容を復元する機能はありません。

参照　Google Threat Intelligence「The Rise of LLMJacking: How Threat Actors Monetize Compromised Cloud and Model Resources」。ローカル保存記事 RSS-34、本文12行目。Review Queue の Paths

## 16　別の侵入方法も認めると、判定はどう変わるか

各手段の発生、不発生、指定なしも試せます。一覧外の可能性を認めた理由が分析者の仮定であることを説明し、最後に「初期条件に戻す」を押します。

標準結果は記事ID、本文ハッシュ、ルール版ごとに記録します。記事から抽出した経路はケースの事象や Activity Threads に自動登録されません。

参照　Google Threat Intelligence、保存記事 RSS-34、本文12行目。WOLF CTI Lab「Paths」の試算画面

## 17　実例②　手段の併用と、出来事の順序を区別する

本文13行目から取り出した二種類の情報です。Yes が示す範囲は、記事の記述を前提にした組み合わせです。実際の発生を独立に裏付ける資料も確認します。

保存した49記事で、OR は3記事、AND は1記事、時系列は5記事です。重複を除くと7記事です。OR のうち2記事は収益化の例です。

参照　Google Threat Intelligence、COLD RELIC の Case Study 1。ローカル保存記事 RSS-32、本文13行目。2026年12月28日の経路集計

## 18　同じドメインを使った別の利用者も考えられる

Hypotheses で EV-01 と EV-02 を支持証拠に、EV-03 を反証に指定します。ドメインの登録IDが一致しても、攻撃者が同じかという問いは残ります。

検討中は Open にします。Supported には支持証拠、Rejected には反証が少なくとも1件必要です。画面では同じ根拠を両側に指定できません。

参照　WOLF CTI Lab 演習用ケース「Winter Invoice」。Hypotheses の支持証拠と反証

## 19　Reports に判定と、その前提を一緒に残す

例では Group で活動群への分類を試し、その条件を保存しました。分類の根拠や、後から見直すべき仮定を本文に追記しておくと再検討できます。

New report から自由記述の報告書も作れます。Reviewed にしても外部へは公開されません。

参照　WOLF CTI Lab 演習用ケース「Winter Invoice」。Inference の Save report と Reports

## 20　チーム全員が同じケースと資料を閲覧できる

Members に数値IDと役割を登録すると Pending になります。共有環境でIDを確認して Active にします。アクセスを止めるには Suspended にします。

チームで使う場合は HTTPS と GitHub OAuth を構成します。ローカル版の待ち受け先は 127.0.0.1 です。研究用のデータを GitHub に自動同期する機能はありません。

参照　WOLF CTI Lab 全機能ガイド「データと権限」「Members」。auth.go、management.go

## 21　Storage で履歴と原本の使用量を確認する

Retention Policies の設定は0〜3650日で、0なら期限はありません。ここで集計するのは期限を迎えた件数です。記事を審査する Review Queue とは別に管理します。

RSS本文とPDF原本には、この見直し設定は適用されません。管理画面では再利用可能領域やSQLiteの補助ファイルの容量も読めます。

参照　WOLF CTI Lab 全機能ガイド「Storage」「Retention Policies」。management_storage.go

## 22　ケースは JSON で共有し、復元用に DB を複製する

バックアップは SQLite のコピーです。管理設定と自動判定履歴も保全できます。ダウンロードしたファイルは暗号化されていません。保管先と共有範囲を確認してください。

作成直後のバックアップは同じディスク上にあります。必要な世代は別の安全な保存先に保管します。復元時には過去の権限と収集設定も確認します。

参照　WOLF CTI Lab 全機能ガイド「Data Manager」「Backup & Restore」。management_storage.go

## 23　変更を調べるときは、何の履歴が必要かを選ぶ

共有環境で同じケースを別の人が先に更新すると、古い版での上書きは拒否されます。編集内容を控え、最新版を読み直します。

監査の対象はメンバーの変更や資料の採否など記録対象の操作です。全ログインの記録や改ざん防止機能はありません。Settings で変えた図の背景、補助線、関係名、一覧の密度は、そのブラウザに保存されます。

参照　WOLF CTI Lab 全機能ガイド「Activity Log」「Audit Logs」「Settings」。management.go

## 24　CLI と API で調査の手順を再現する

CLI には一覧、履歴、保存、コメントの操作もあります。API の /api/v1 配下に cases、intel、automation、admin があります。変更時には版の競合にも注意します。

ブラウザ内の図は Vue と SVG で操作します。WOLF Graph は Blood から生成した WASM をサーバーで実行し、1024×576の簡略図を生成します。

参照　WOLF CTI Lab 全機能ガイド「CLI」「API と構成」。cmd、graph.go、main.go、README.md

## 25　5分演習　同じ攻撃者だと言えるか？

演習ケース Winter Invoice を使います。Compare の Infrastructure で E01 と E02 を比較し、証拠を切り替えます。この操作では保存中のケースは変わりません。

EV-03 を開き、共有サービス以外の説明を絞るにはどんな記録が必要かを考えてください。例えば、対象の時間帯にサービスを使った契約者の記録があれば、利用者の違いを検討できます。

[Inference の演習を開く](http://127.0.0.1:8787/#inference/training)

参照　WOLF CTI Lab 演習用ケース「Winter Invoice」。Evidence の EV-01〜03 と Inference の Compare
