# 仲介サーバーを自分の Cloudflare で動かす

フォークの GitHub Actions から手動で配備します。アプリに配備用トークンは不要です。

## 準備

- Cloudflare で管理している有効なゾーンに、例として `desk.example.org` のような未使用のサブドメインを決めます。DNS レコードは空けておきます。
- 同じアカウントで Zero Trust の初期設定を済ませ、[メールのワンタイム PIN](https://developers.cloudflare.com/cloudflare-one/integrations/identity-providers/one-time-pin/)など、使うログイン方法を有効にします。
- [API トークンを作成](https://developers.cloudflare.com/fundamentals/api/get-started/create-token/)します。対象アカウントで Workers Scripts の編集と Access: Apps and Policies の編集、対象ゾーンで Zone と DNS の読み取りを許可します。対象を配備先に限定してください。


フォークの Settings → Secrets and variables → Actions を開きます。変数やシークレットの値をコードにコミットする必要はありません。

| 登録先 | 名前 | 値の例 |
| --- | --- | --- |
| Variables | `SANDWICH_DOMAIN` | `desk.example.org`（ホスト名のみ） |
| Secrets | `SANDWICH_EMAILS` | `alice@example.org,bob@example.org`（1件でも可） |
| Secrets | `CLOUDFLARE_API_TOKEN` | 作成した API トークン |

許可メールは Access と Worker の両方に登録されます。GitHub 上では Secret ですが、Cloudflare の管理権限がある人は確認できます。ドメインは実行ログに表示されます。

## 配備と確認

1. フォークで Actions を有効にし、「セルフホスト」→ Run workflow で既定ブランチと `check` を選びます。DNS・Worker・Access の競合を確認します。書き込み権限は配備時に判明します。
2. 同じ画面の `deploy` でホスト名専用の Access アプリ、Worker、Durable Object、カスタムドメインを設定します。[Worker 単位の保護](https://developers.cloudflare.com/workers/configuration/cloudflare-access/)は WebSocket を拒否するためホスト名単位で保護します。テスト用の `local.json` は配備しないでください。
3. DNS と証明書の反映後、ブラウザで `https://desk.example.org/` にログインし、`sandwich` と表示されることを確認します。両端に同じ URL を設定して[接続](../README.md#接続する)します。

## 更新と停止

初回登録を導入するときは、両端に「この端末を登録」に対応したアプリを用意してから仲介サーバーを更新します。すでに「自分の端末」にある端末はそのまま使えます。旧アプリは新しい仲介サーバーで初回登録できません。新しいアプリでも旧サーバーでは従来の自動登録が続きます。

- 同じホスト名で `check` → `deploy` を実行し、仲介サーバーを先に更新してから両端のアプリを更新します。古い仲介サーバーは、共有の継続に必要な端末登録の確認通知を送れません。既存名を引き継ぐ独自の配備では `SANDWICH_WORKER`（Worker と Access アプリの共通名）と `SANDWICH_POLICY`（許可ポリシー名）を両方指定します。既存設定が一致する場合のみ更新できます。
- 許可メールは Access の Allow ポリシーと `SANDWICH_EMAILS` を同じ内容にして再配備します。仲介先は接続交渉時と共有中の定期確認（通常30秒ごと）で所有者を照合します。リストから外しても端末登録は残るため、再許可後も使わせたくない端末は先に「自分の端末」で失効させます。
- 失敗時は作成済みの設定を確認します。ドメインの関連付けだけが残った場合、Worker と Access を照合し、同じカスタムドメインを関連付けて再度 `check` します。
- 廃止時は受信を止め、対象ドメインの関連付け、Worker、不要な Durable Object と Access アプリを削除し、トークンを失効させます。

## 独自ビルドの更新配信（任意）

標準のセルフホスト手順では `/updates/` は認証後も404です。以下は[署名済みファイル](../docs/build.md#独自ビルドの更新)を同じ Access で配る場合の追加手順です。

1. 未使用の Worker 名を選び、空のディレクトリに次の `wrangler.json` を作ります。`assets/` に各 OS の `.bin` と `.txt` だけを揃えます。[静的ファイルの上限](https://developers.cloudflare.com/workers/platform/limits/)は1個25 MiB です。超える場合は R2 などを使う配信用 Worker が別途必要です。

```json
{
  "name": "desk-files",
  "compatibility_date": "2026-12-01",
  "workers_dev": false,
  "preview_urls": false,
  "assets": { "directory": "./assets" }
}
```

2. `wrangler deploy --config wrangler.json` で配備します。ルート・カスタムドメイン・workers.dev・プレビューをすべて無効にして、外部から直接取得できないことを確認します。
3. 独自の仲介配備環境で前述の3項目に `SANDWICH_UPDATES=desk-files` を加え、`signaling/` で `node deploy/run.mjs check` → `node deploy/run.mjs deploy` を実行します。毎回指定しないと Service binding の `UPDATES` が外れます。仲介側は許可済みの GET だけを処理し、Cookie やメールは配信側へ渡しません。

## 所有端末の管理

署名を検証した端末を Access のメールアドレスに紐付けます。同じメールアドレスを共有する人は互いの端末を管理できるので、利用者ごとにアドレスを分けてください。端末名、公開鍵、ID、最終認証日時は同じ仲介先の Durable Objects に保存します。利用者が登録した端末が一覧に載ります。

仲介先は接続中の端末の公開鍵、部屋、接続ごとの識別子を保存します。通常は切断時に削除します。失効時は端末登録をすぐに削除し、切断通知が届くまで通知先だけを再送用に保持します。端末一覧には接続先を含めません。

失効時は同じ所有者の別端末が一覧取得時の登録識別子と公開鍵に署名し、該当する登録を削除します。通常の接続では復活しません。紛失時は Access のセッションも失効させてください。有効な本人確認があれば同じ鍵でも再登録できますが、自動許可には再照合と再設定が必要です。

登録識別子の導入時は仲介サーバーと両端を同時に更新してください。旧版の署名は受け付けません。最初の台帳利用時に失効済みの行を削除し、旧形式の部屋に残った所有者情報を順次削除します。旧版の台帳形式に依存する Worker へはそのまま戻せません。
