# WOLF CTI Lab 操作ガイド

[はじめに](../../README.md) · [初回公開の103ファイル](FILES.md) · [自動処理の仕様](../../packages/diamond/AUTOMATION.md) · [運用の注意点](../../SECURITY.md)

架空の請求書メールと翌日の通信を比較し、どこまで同じと言えるかを確かめます。最初の6手順は外部のフィードや API キーなしで試せます。画面のオレンジ色の番号は操作の目印です。

- **演習で判定を試す**　[手順 01　演習ケースを開く](#step-01)
- **自分の資料を使う**　[手順 07　自分のケースに調査対象を登録する](#step-07)
- **RSSを収集して審査する**　[手順 11　RSSを一度取得してから定期化する](#step-11)
- **バックアップを取る**　[手順 16　研究データをバックアップする](#step-16)
- [用語と困ったときの確認先](#help)

<a id="materials"></a>
## スライドと全機能マニュアル

| 目的 | 資料 | 使い方 |
| --- | --- | --- |
| 全体の流れを知る | [スライド全25枚（PDF）](WOLF-CTI-Lab-Slides-JA.pdf) | 2枚目の目次から各章へ移動できます。最後に5分の演習があります。 |
| 勉強会で説明する | [発表者ノート](SLIDES.md) | ページごとに操作手順、判定の前提、出典を確認できます。 |
| 機能を調べる | [全機能マニュアル（HTML）](WOLF-CTI-Lab-Features-JA.html) | GitHub の「Download raw file」で保存し、ブラウザで開きます。全30項目を検索でき、33枚の画像を拡大できます。 |

資料はアプリを起動せずに読めます。マニュアルからアプリの各画面を開く場合は、同じ端末でローカル版を起動してください。演習ケースは `training` です。

2026年12月28日の開発版で作成しました。スライド8・15〜17枚目とマニュアルの **Paths** は、資料公開時点では開発版のみで利用できます。画面は演習用のデータベースで撮影し、公開記事を使った集計と経路の例は別途明記しています。記事番号や件数は収集環境によって変わります。

## Windowsで起動する

すでに起動している人は [ローカル画面](http://127.0.0.1:8787/) を開いて手順01に進んでください。初めての人は Git、Node.js 24 以上、Go 1.27.5 以上を用意し、PowerShell で実行します。

~~~powershell
git clone https://github.com/wolf-village-org/wolf-cti-lab.git
Set-Location wolf-cti-lab
npm --prefix docs/mock-src ci --ignore-scripts
node docs/mock-src/build.cjs
go build -trimpath -o bin/wolf-lab.exe .
go build -trimpath -o bin/wolf.exe ./cmd/wolf
.\start.ps1
~~~

起動後に [ローカル画面](http://127.0.0.1:8787/) を開きます。次回からは同じフォルダで `.\start.ps1`、停止は `.\stop.ps1` を使います。この起動方法は専用PCでのローカル利用向けです。共有環境には [サーバー導入手順](../../deploy/README.md) を使ってください。

<a id="step-01"></a>

## 01　演習ケースを開く

**Dashboard**

最初は「Winter Invoice」で、請求書メールと翌日の通信にどんな共通点があるかを調べます。

![Dashboard の操作箇所　Cases、Diamond Model、New case](images/home.png)

1. **Cases**　左メニューから一覧を開き、training ／ 演習 · Winter Invoice を探します。
2. **Diamond Model**　左メニューから進みます。別のケースが表示されたら上部で training を選びます。
3. **New case**　自分の調査を始めるときは、ここで名前を付けて作成します。演習では作成不要です。

> **ゴール**　E01 と E02 でドメインが一致する理由を説明し、根拠を外すと結論が変わることを確かめます。

<a id="step-02"></a>

## 02　1件の事象を4つの頂点で読む

**Diamond Model**

上が攻撃主体、右が手法、左がインフラ、下が被害対象です。まずメールを受信した事象を開きます。

![Diamond Model の操作箇所　ケースを選ぶ、事象を選ぶ、Infrastructure、Compare](images/diamond.png)

1. **ケースを選ぶ**　画面上部で training を選びます。
2. **事象を選ぶ**　E01 · Invoice delivery を表示します。右側の Event details で記録と出典を読めます。
3. **Infrastructure**　リンク先は billing.example.org です。Adversary は Unknown のままです。
4. **Compare**　右上から2件の比較へ進みます。

> **確認ポイント**　Unknown は主体を特定する情報が足りない状態です。攻撃者が存在しないという意味にはなりません。

<a id="step-03"></a>

## 03　共通点と相違点を見分ける

**Diamond Model  /  Compare**

初日は経理部に届いたメール、翌日は営業部の端末で記録された通信です。

![Diamond Model  /  Compare の操作箇所　比較対象を指定、Shared の行を読む、Inference](images/compare.png)

1. **比較対象を指定**　左列に E01、右列に E02 · Network observation を選びます。
2. **Shared の行を読む**　Infrastructure だけが一致します。Capability と Victim は異なり、Adversary は両方 Unknown です。
3. **Inference**　右上から推論画面へ進みます。根拠を変えて、どの条件で一致と言えるかを試します。

> **読み方**　共通のドメインは手掛かりです。メールをクリックしたことや、2件の攻撃主体が同一であることは確認できていません。

<a id="step-04"></a>

## 04　登録IDの一致を確かめる

**Inference  /  Compare**

問いを「2件のインフラの登録IDは一致するか」に絞ります。最初の判定は Yes です。

![Inference  /  Compare の操作箇所　Infrastructure、Yes を確認、EV-01 をオフ](images/yes.png)

1. **Infrastructure**　中央の比較表でこの行を選びます。右側の Assessment が Compare であることを確認します。
2. **Yes を確認**　両事象に同じ登録IDがあり、必要な根拠がそろっています。下の一致数は4項目中の一致数です。
3. **EV-01 をオフ**　Evidence の「請求書メールの受信」のスイッチだけを切ります。EV-02 はオンのままにします。

> **操作の影響**　スイッチを切ると今回の計算からその根拠を除外します。保存済みの根拠や事象の内容は変わりません。

<a id="step-05"></a>

## 05　根拠を戻してレポートを保存する

**Inference  /  Evidence**

EV-01 を外した状態です。記録した2件のドメイン名は画面に残っています。

![Inference  /  Evidence の操作箇所　Open に変わる、Reset、Save report](images/open.png)

1. **Open に変わる**　片方の根拠が欠け、一致とも不一致とも判定できなくなりました。
2. **Reset**　除外を解除し、観測のみの条件に戻します。判定が Yes に戻るまで待ちます。
3. **Save report**　Yes を確認してから押します。対象版、条件、結果、根拠を含む下書きが作成されます。

> **保存前の確認**　Open のまま保存すれば、その条件のレポートになります。計算結果をファイルで持ち出す場合は JSON を選べます。

<a id="step-06"></a>

## 06　保存した判定を読み返す

**Reports**

判定時のケースの版と、根拠に使った項目を後から確認できます。

![Reports の操作箇所　Reports、下書きの内容を確認](images/report.png)

1. **Reports**　保存後は一覧が開きます。後から見るときは左メニューの Reports を選びます。
2. **下書きの内容を確認**　見出しの Yes、対象の training、版番号、Infrastructure の登録内容を確認します。右下の TXT から書き出せます。

> **版の違い**　Save report でケースの版が1つ進みます。レポート本文に記録されるのは計算時の版です。標準の自動判定履歴は別に保存されます。

<a id="step-07"></a>

## 07　自分のケースに調査対象を登録する

**Knowledge Graph**

ここからは手動調査の方法です。新規作成する場合は Dashboard の New case から始めます。

![Knowledge Graph の操作箇所　Entity、Link、Evidence](images/graph.png)

1. **Entity**　対象ケースを選び、ドメイン、ツール、組織などを1件ずつ登録します。演習では既存の点を押して詳細を確認できます。
2. **Link**　関係が分かる場合は始点・終点・関係を入力します。観測や推定の登録には先に根拠を用意します。
3. **Evidence**　New evidence で出典と内容を入力できます。資料の取り込みと照合で追加する方法は次の手順で扱います。

> **事象を組み立てる**　Diamond Model → New event で、登録した対象を各頂点に割り当てます。根拠のない頂点は Unknown のままにできます。

[演習用のケース定義](../../examples/tutorial.json)

<a id="step-08"></a>

## 08　同梱のCSVを取り込む

**Intel Inbox  /  Import**

外部のフィードを使わずに、手元の演習資料で Enrichment を試せます。

![Intel Inbox  /  Import の操作箇所　Import、CSV、ファイルを選択、Save to inbox](images/import.png)

1. **Import**　Intel Inbox を開き、右上の Import を押します。
2. **CSV**　形式の選択欄で CSV を指定します。
3. **ファイルを選択**　リポジトリ内の examples フォルダから intel-sample.csv を選びます。
4. **Save to inbox**　保存して「演習 · 請求書配信の記録」など2件の資料を確認します。

> **取り込み範囲**　CSV は照合用の資料です。手動で取り込んだ資料から RSS 用の事象候補は生成されません。チーム全員が閲覧できる資料だけを登録します。

[演習用CSVを開く](../../examples/intel-sample.csv)

<a id="step-09"></a>

## 09　一致した資料を根拠に追加する

**Enrichment  /  Matches**

Enrichment を開き、画面上部の対象ケースを training に戻します。

![Enrichment  /  Matches の操作箇所　対象を絞り込む、レビュー理由を記入、Add evidence](images/enrich.png)

1. **対象を絞り込む**　Matches で All entities から billing.example.org を選びます。台帳の記載と一致した語を読みます。
2. **レビュー理由を記入**　任意で、どの判断に使えるかを書きます。ここでは複数部署でのサービス利用を確認します。
3. **Add evidence**　採用するとケースに引用が追加されます。対象外なら Reject を選びます。採否は同じ資料の版に対して一度だけです。

> **確認ポイント**　採用後は View evidence で出典を確認します。頂点の判断種別や根拠の割り当てを変える場合は、次の手順で編集します。

<a id="step-10"></a>

## 10　頂点の判断と根拠を見直す

**Diamond Model  /  Edit event**

Single event 表示で対象事象を選び、Event details 右上の鉛筆を押します。画面は E01 の編集例です。

![Diamond Model  /  Edit event の操作箇所　Assessment、Evidence、Save changes](images/edit.png)

1. **Assessment**　観測なら Observed、根拠付きの推定なら Inferred、仮説なら Hypothesis を選びます。推定と仮説には Reason を入力します。
2. **Evidence**　主張を直接支える資料を選びます。受信記録とサービス台帳は、それぞれ裏付けられる内容が違います。
3. **Save changes**　内容を確認して保存します。演習の元データを変えずに確認だけで終える場合は Cancel を押します。

> **注意**　この画面で根拠を選び直すと、その頂点の参照先が変わります。複数の対象や根拠を含む頂点の編集には CLI を使います。

<a id="step-11"></a>

## 11　RSSを一度取得してから定期化する

**Administration  /  Data Sources**

管理者が配信元ごとに設定します。演習用のCSVとは別の流れです。ここから先の記事例にはテスト用の架空の本文を使用しています。

![Administration  /  Data Sources の操作箇所　Run now、Schedule、Save schedule](images/feeds.png)

1. **Run now**　JPCERT/CC または Google Threat Intelligence の行から実行し、Job monitor と Intel Inbox で結果を確認します。
2. **Schedule**　定期収集を有効にする場合は、対象の行で Schedule を押し、チェックを入れて分単位の間隔を指定します。最短は60分です。
3. **Save schedule**　設定を保存します。停止時は同じ欄のチェックを外して保存します。

> **照合データの準備**　ATT&CK と KEV は RSS より先に、EPSS は RSS 取得後に更新すると初回から照合しやすくなります。定期収集はサーバー稼働中だけ動きます。

<a id="step-12"></a>

## 12　記事の自動処理を設定する

**Intelligence  /  Review Queue**

新規DBの初期設定は Paused です。配信元の定期収集と記事の自動判定は、別々に切り替えられます。

![Intelligence  /  Review Queue の操作箇所　Review Queue、Enable、Run on saved articles](images/enable.png)

1. **Review Queue**　管理者が左メニューから開きます。収集直後は Refresh で表示を更新します。
2. **Enable**　保存済みの記事も処理し、以降は収集後に自動処理します。自動判定を止める場合は Pause を押します。
3. **Run on saved articles**　保存済みの記事だけを一度処理します。まず一度だけ試す場合は、Enable を押さずこちらを使います。

> **実行前に**　処理条件を満たすと下書きを作成します。抽出原案と完全に一致する未編集の初版には、新しい版が追加される場合があります。

<a id="step-13"></a>

## 13　人の判断が必要な記事を振り分ける

**Review Queue  /  Review**

例では手法と被害対象を抽出できましたが、攻撃主体を特定できませんでした。

![Review Queue  /  Review の操作箇所　Review、下書きを作成して編集、見送る](images/queue.png)

1. **Review**　記事を選び、理由を読みます。各頂点の三角印で抜粋を、Article text で本文全体を確認します。
2. **下書きを作成して編集**　調査対象として残す場合に選びます。候補は Hypothesis から始まります。主体が分からなければ Unknown のままにします。
3. **見送る**　今回は登録しない場合に選びます。後から Dismissed → レビューへ で再検討できます。

> **振り分けの目安**　事象を切り出せない記事は Inbox に残ります。登録済みの記事が更新された場合は、旧版を開いて元の根拠も確認します。

<a id="step-14"></a>

## 14　自動判定を版ごとに確認する

**Review Queue  /  Registered**

これは2件の事象を含む架空のRSS記事です。記事番号や件数は環境によって変わります。

![Review Queue  /  Registered の操作箇所　Registered、判定の列を比べる、Inference](images/registered.png)

1. **Registered**　登録済みのケースを選びます。Auto は自動で作った下書き、Manual は手動作成や手動更新を含むケースです。
2. **判定の列を比べる**　Observed only は観測のみ、+ Inferred は根拠付きの推定も含めた結果です。Rev. ごとに展開できます。
3. **Inference**　判定の前提を変えて試します。内容を修正する場合は隣の Diamond Model を開きます。

> **自動で調べる問い**　1事象では各頂点の先頭の登録IDがその集合に含まれるか、複数事象では保存順で隣り合う2件の登録ID集合が等しいかを調べます。

<a id="step-15"></a>

## 15　推定を含めた場合の違いを試す

**Inference  /  Evidence**

前の演習では根拠を1件外しました。今度は推定を含めてよいかという採用条件を変えます。

![Inference  /  Evidence の操作箇所　Adversary、根拠のある推定を含める、Yes の範囲を読む](images/inferred.png)

1. **Adversary**　2事象の攻撃主体を比較します。どちらも Inferred なので、観測だけを使う初期条件では Open になります。
2. **根拠のある推定を含める**　スイッチをオンにします。2件の主体についてそれぞれ根拠が採用されているかを確認します。
3. **Yes の範囲を読む**　この例では同じ登録IDが採用されるため Yes です。Reset で観測のみの条件に戻せます。

> **帰属の限界**　同じ記事の2か所に記載があっても、独立した発行元が2つあることにはなりません。自動処理では Observed に昇格しません。

<a id="step-16"></a>

## 16　研究データをバックアップする

**Administration  /  Backup & Restore**

管理者が操作します。ケースの JSON やレポートの TXT だけでは、チーム全体のDBを復元できません。

![Administration  /  Backup & Restore の操作箇所　Create backup、Verify、Restore copy](images/snapshots.png)

1. **Create backup**　確認画面を読んで実行します。作成されたファイルが Snapshots に表示されます。
2. **Verify**　整合性を検査し、Integrity check passed を確認します。Download でコピーを別の安全な保存先にも保管します。
3. **Restore copy**　必要なときだけ、検査したDBを別名で作成します。稼働中のDBはこの操作では切り替わりません。

> **切り替えるとき**　編集を止めてサーバーを停止し、復元用コピーを指定して起動します。共有を再開する前に、メンバーの権限と収集設定を確認します。

<a id="help"></a>

## 用語と困ったときの確認先

### 4つの頂点

- **Adversary**　攻撃主体。誰が関わったか。
- **Capability**　手法やツール。何を使ったか。
- **Infrastructure**　通信先などの基盤。どこを経由したか。
- **Victim**　標的や被害対象。誰が影響を受けたか。

### 判断種別

- **Observed**　根拠のある観測記録。
- **Inferred**　根拠と理由を添えた推定。
- **Hypothesis**　検討中の仮説。採用には理由が必要。
- **Unknown**　対象をまだ特定できない状態。

### 推論の問い

- **Compare**　2件の事象で登録IDの集合を比較します。
- **Entity**　頂点に指定のIDが含まれるかを調べます。
- **Thread**　指定した先行条件から、事象の発生を検討します。
- **Group**　共通の特徴と手入力の確信度・閾値で分類案を検査します。

### 推論の答え

- **Yes**　採用した条件で、問いを肯定する候補だけが残ります。
- **No**　否定する候補だけが残ります。
- **Open**　肯定と否定の両方が残ります。
- **Conflict**　条件と両立する候補がありません。

### トラブルシューティング

- **training が見つからない**　新規DBの初回に演習データが入ります。既存DBを保ったまま試すには、停止後に .\start.ps1 -Database .\practice.db で未使用のファイル名を指定します。
- **定期収集が進まない**　サーバーの起動、配信元の Schedule、Job monitor を確認します。Review Queue の Enable だけでは RSS は取得されません。
- **記事を取得したのに候補がない**　Intel Inbox で本文の有無を確認してください。手法しか抽出できない記事や事象の記述が見つからないものは、Inbox に残ります。
- **操作ボタンが見当たらない**　viewer は閲覧中心です。ケース編集とレビューは analyst と admin、収集設定・自動処理の切り替え・バックアップは admin が行います。
- **判定が思った通りにならない**　ケース、事象、比較項目を確認し、Reset で除外を解除します。仮説や未知の値は、推定を含めても既知の値として扱われません。
- **保存時に別の更新があると出る**　入力した内容を控え、再読み込みして現在の版を開きます。ほかの人の変更を確認し、必要な修正だけを改めて保存してください。

[ガイド冒頭に戻る](#wolf-cti-lab-操作ガイド) · [初回公開の103ファイル一覧](FILES.md)
