# WOLF CTI Lab の公開前チェック

## Git を使う人へ

研究データとは別に、プロジェクト単独のリポジトリを使う。親ディレクトリをまとめて公開しない。初めて作る場合だけプロジェクト直下で `git init -b main` を実行する。clone した場合も毎回、ソースを確認してから以下を実行する。Node.js 24 以上と Git を使う。

~~~sh
node tools/git-guard.cjs install
git config --local user.name "YOUR_PUBLIC_HANDLE"
git config --local user.email "YOUR_GITHUB_NOREPLY_ADDRESS"
node tools/test-guard.cjs
~~~

上の2つの値は公開名と GitHub のメール設定に表示された noreply アドレスに置き換える。[コミット用アドレスの設定](https://docs.github.com/en/account-and-profile/how-tos/email-preferences/setting-your-commit-email-address)も参照。アプリの GitHub OAuth とは別の設定。個人メールや実名を公開名として入力しない。

- `.gitignore` は SQLite、WAL、バックアップ、個別設定、収集物、生成画面、一般の画像、実行ファイルや配布物を除外する。`docs/guide/images/` の演習画面だけは、ファイル名と承認済みの SHA-256 の両方を Git フックで照合する。更新時は架空データだけの独立した環境で撮影し、画像を目視確認してから対応するハッシュを更新する。公開用サンプルは架空データだけにする。管理画面から出力したファイルをサンプルに上書きしない。
- 配布資料は `docs/guide/` のスライド PDF と全機能マニュアル HTML の2ファイルに限り、6,000,000 バイトまで許可する。ファイル名と全体の SHA-256 が登録値に一致する必要がある。更新前に全ページ、埋め込み画像、出典、リンク、メタデータを確認し、記事本文やアカウント情報を含めない。過去のコミットを検査できるように、確認済みのハッシュは `tools/git-guard.cjs` の `downloads` に追記する。
- `git diff --cached` で内容を目視し、`node tools/git-guard.cjs staged` でコミット前に確認する。許可したパス、UTF-8、バイナリのハッシュ、既知の鍵形式、メールアドレス、未承認の接続先などを検査する。新しいファイルや公開 API を加えるときは許可リストの変更もレビューする。
- 作成者・コミッター・注釈付きタグの作成者には GitHub の noreply 形式を要求する。Git のフックがコミットメッセージと push 対象の参照名・過去の全スナップショットも調べる。最新の版から機密情報を削除しただけでは通さない。完全な clone を使い、初回コミット後に `node tools/git-guard.cjs history` で全ローカル参照を確認する。
- フックはローカルの設定で、無効化や一部の Git クライアントによる迂回が可能。未知の鍵、断片、難読化した値、機微な研究内容、公開名の特定までは保証しない。リモート URL に資格情報を書かない。GitHub の個人メールを公開する push のブロックと [push protection](https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection) も有効にする。CI は送信後の検査であり、漏えいの予防にはローカル側の検査が必要。
- 流出の疑いがあれば配布を止め、鍵を失効・再発行する。公開済みの履歴、clone、ログ、配布物の影響範囲を調べて管理者と対応を決める。報告時は公開 Issue に実データや秘密を含めず、非公開の連絡手段を使う。

## 運用の境界

- デスクトップ版はその PC から管理者として開ける。共有端末やプロキシ、トンネルで公開しない。共同利用は HTTPS と GitHub OAuth、数値 ID の許可リストを使う。ローカル管理キーとの併用は起動時に拒否する。全利用者が同一チームの資料を閲覧できる。ケースごとに分離する必要があれば DB とインスタンスを分ける。
- 研究 DB とバックアップは暗号化されていない。ファイル権限とディスク暗号化で保護し、容量を監視する。自動削除は行わない。RSS 本文、引用、PDF の保存条件と利用権限は収集元ごとに確認する。再配布用のソースやサンプルに混ぜない。
- RSS 本文の取得は固定の HTTPS ホストとパスに限定し、リダイレクトや非公開アドレスを拒否する。DNS 検査後にその IP に接続する。追加取得は1回の巡回で最大20リクエスト、1ページ2 MiB、抽出本文は全体8 MiB まで。記事のリンクや手動で登録した URL を巡回しない。[OWASP の SSRF 対策](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)も参照。
- 記事はプレーンテキストとして表示し、実行可能な画面スクリプトを CSP のハッシュで制限する。PDF の無害化や外部リンク先の安全確認は行わない。照合結果や事象は確認前の候補。Review Queue の自動処理を有効にすると、抽出原案と完全一致する未編集の初版に推定を含む次版が追加される場合がある。手動編集済みのケースは上書きしない。
- 公開前に `npm --prefix docs/mock-src audit`、README のテストと [govulncheck](https://go.dev/doc/security/vuln/) を実行する。GitHub OAuth の本番経路、TLS 終端、アクセス制御、バックアップ復旧を実際の構成でも確認する。ライセンス、第三者素材・フォント・依存物の利用条件と配布時の表記を確認してから公開する。
