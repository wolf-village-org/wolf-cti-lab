# WOLF CTI Lab を別のマシンで動かす

研究用に2〜5人で使う想定。利用人数の上限や実機の性能は未検証。アプリ本体と画面は単一の実行ファイルに含まれ、別のDBサーバー、Go、Node.js、Dockerは不要。DBはホストのローカルディスクに置く。

## 配布物

対象のLinuxで `uname -m` を確認する。配布ファイルには鍵や研究データを含めていない。

| 表示 | アーカイブ |
| --- | --- |
| aarch64 | wolf-cti-lab-linux-arm64.tar.gz |
| x86_64 | wolf-cti-lab-linux-amd64.tar.gz |

`armv7l` など32ビット環境は対象外。Pi 4 または 5 なら [Raspberry Pi OS Lite 64-bit](https://www.raspberrypi.com/software/operating-systems/) を選ぶ。SSDと安定した給電が望ましい。共有機では所有者もデータを閲覧できる前提で、まず架空の演習だけに限る。VPSは契約上のRAMより既存サービス稼働中の空きメモリ、ディスク空き、他サイトとの分離を確認する。

`SHA256SUMS` と必要なアーカイブを同じディレクトリに置き、展開する。以下はARM64の例。

~~~sh
sha256sum -c --ignore-missing SHA256SUMS
mkdir -p wolf-trial
tar -xzf wolf-cti-lab-linux-arm64.tar.gz -C wolf-trial
cd wolf-trial
~~~

## 友人のラズパイで一時的に試す

許可を得たマシンでSSHを使う。借りた端末の他ユーザーからも開けるローカルモードなので、演習用の別DBを使う。ポートを公開せず、Tunnelやリバースプロキシには接続しない。

~~~sh
umask 077
export WOLF_TOKEN="$(openssl rand -hex 32)"
trial="$(mktemp -d)"
WOLF_DB="$trial/training.db" WOLF_DESKTOP=1 ./wolf-lab &
labpid=$!
until curl -fsS http://127.0.0.1:8787/health; do kill -0 "$labpid" || break; sleep 1; done
kill -0 "$labpid" && ./wolf put training 0 examples/tutorial.json
~~~

手元のWindows版を停止し、別のPowerShellから `ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 user@pi-host` を実行する。user と pi-host は実際のユーザー名と接続先に合わせる。手元で http://127.0.0.1:8787/ を開き、Diamond Model → Compare を試す。終わったら転送を Ctrl+C で終了し、Piの同じシェルで `kill "$labpid"` と `unset WOLF_TOKEN` を実行する。演習DBは一時ディレクトリに残る。

## 研究グループ向けの継続運用

LinuxのsystemdとGitHub OAuthを使用する。以下は新規インストール例。既存のディレクトリやユーザーと衝突しないことを確認してから行う。作業前に既存サービスとDBのバックアップを取る。ここから先は未デプロイ。

1. [GitHub OAuth App](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app) のURLを専用ホスト名にしてコールバックを `https://cti.example.org/auth/callback` にする。example.org は管理下のドメインに置き換える。
2. 以下の新規セットアップを行い、環境ファイルに同じ公開URL、GitHubのクライアントID、秘密鍵、許可するGitHubの数値IDと権限を記入する。実際の秘密情報はリポジトリに追加しない。すべてのメンバーがすべてのケースを読める。

~~~sh
sudo useradd --system --user-group --home-dir /var/lib/wolf-cti --shell /usr/sbin/nologin wolf-cti
sudo install -D -m 0755 wolf-lab /opt/wolf-cti/wolf-lab
sudo install -m 0644 deploy/wolf-lab.service /etc/systemd/system/wolf-lab.service
sudo install -m 0600 deploy/wolf-cti.env.example /etc/wolf-cti.env
sudoedit /etc/wolf-cti.env
sudo systemctl daemon-reload
sudo systemctl enable --now wolf-lab
curl -fsS http://127.0.0.1:8787/health
curl -i http://127.0.0.1:8787/api/v1/workspace
~~~

3. healthが200、未認証APIが401になることを確認する。サービスはローカル管理者キーとデスクトップモードを無効化する。
4. 外部から使う場合は同一ホストで [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/get-started/create-remote-tunnel/) を設定する。公開先は専用ホスト名、転送先は `http://127.0.0.1:8787`。8787番を外部に開放しない。Cloudflareで当該ホストのキャッシュをバイパスする。追加の入口制限が必要なら、ルートを公開する前に [Cloudflare Access](https://developers.cloudflare.com/cloudflare-one/access-controls/applications/http-apps/) で対象ホストの許可ルールを作る。アプリ側のGitHub認証も必要。公開URLから許可ID、未許可ID、viewerの保存拒否を確認してから研究を始める。
5. 研究データに第三者を経由させてよいか、管理者、共有範囲、保存期間を決める。OS更新、空き容量、サービス死活、復旧試験はホスト側で管理する。大規模データ向けの負荷試験は行っていない。画面は全ケースの最新版と全コメントをまとめて読み込む。更新ごとにケース全文を保存する。

## データの移行と復旧

SQLiteの稼働中にDB本体だけをコピーするとWALに残った更新を取りこぼす可能性がある。移行時はまず各メンバーの編集を止め、バックアップ専用コマンドで新規ファイルを作る。Windowsではプロジェクト直下で次を実行する。

~~~powershell
.\bin\wolf-lab.exe backup .\wolf.db .\transfer-01.db
~~~

Linuxで稼働中のDBを保存する例。

~~~sh
sudo -u wolf-cti /opt/wolf-cti/wolf-lab backup /var/lib/wolf-cti/wolf.db "/var/lib/wolf-cti/snapshot-$(date +%F-%H%M%S).db"
~~~

コマンドは整合性検査を行い既存ファイルへの上書きを拒否する。バックアップは暗号化して別ホストにも保管する。新規の移行先に復元するときはサービスを止め、旧DB・WAL・SHMが存在しない新しいディレクトリを使う。例として `/var/lib/wolf-cti/restored-01/wolf.db` を所有者 wolf-cti、モード0600で配置し、`/etc/wolf-cti.env` に `WOLF_DB=/var/lib/wolf-cti/restored-01/wolf.db` を追加してサービスを起動する。ケース数、コメント、履歴、PNGを確認するまで元のDBを残す。JSON出力は最新版だけで、履歴やコメントを含まない。
