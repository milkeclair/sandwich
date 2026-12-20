# 仲介サーバーを自分の Cloudflare で動かす

GitHub のフォークから手動で配備できます。利用者の端末には同じ版の汎用アプリを入れます。Cloudflare のトークンは配備時だけ使います。

## 1. Cloudflare を準備する

- Cloudflare で管理している有効なゾーンに、例として `desk.example.org` のような未使用のサブドメインを決めます。DNS レコードは空けておきます。
- 同じアカウントで Zero Trust の初期設定を済ませ、[メールのワンタイム PIN](https://developers.cloudflare.com/cloudflare-one/integrations/identity-providers/one-time-pin/)など、使うログイン方法を有効にします。
- [API トークンを作成](https://developers.cloudflare.com/fundamentals/api/get-started/create-token/)します。対象アカウントで Workers Scripts の編集と Access: Apps and Policies の編集、対象ゾーンで Zone と DNS の読み取りを許可します。対象を配備先に限定してください。

## 2. GitHub に3項目を登録する

フォークの Settings → Secrets and variables → Actions を開きます。変数やシークレットの値をコードにコミットする必要はありません。

| 登録先 | 名前 | 値の例 |
| --- | --- | --- |
| Variables | `SANDWICH_DOMAIN` | `desk.example.org`（ホスト名のみ） |
| Secrets | `SANDWICH_EMAILS` | `alice@example.org,bob@example.org`（1件でも可） |
| Secrets | `CLOUDFLARE_API_TOKEN` | 作成した API トークン |

許可メールは Access と Worker の両方に登録されます。GitHub 上では Secret ですが、Cloudflare の管理権限がある人は確認できます。ドメインは実行ログに表示されます。

## 3. 確認して配備する

1. フォークの Actions を有効にし、「セルフホスト」→ Run workflow で既定ブランチと `check` を選びます。設定と既存の DNS・Worker・Access を読み取り、競合があれば停止します。Access の個別パスや `de*.example.org` のような部分一致も確認します。[ワイルドカード](https://developers.cloudflare.com/cloudflare-one/access-controls/policies/app-paths/) の `*` が一致するのは同じ階層内だけです。書き込み権限の有無は実際の配備時に判明します。
2. 結果を確認したら同じ画面で `deploy` を選びます。初回はホスト名専用の Access アプリ（セッション24時間）、Worker、Durable Object の設定、カスタムドメインを作成します。通常の push での自動配備はありません。
3. DNS と証明書の反映後、標準ブラウザで `https://desk.example.org/` を開きます。許可したメールでログインし、`sandwich` とだけ表示されれば仲介先の入口に到達しています。
4. 両方のアプリで同じ HTTPS の仲介先を設定します。ホストで「受信を開始」を押し、操作側でホストの端末IDを入力します。初回は両端の9桁の確認コードを見比べ、一致した場合に操作側とホストで確認します。コード照合に対応していない旧アプリとは接続できません。導入時には両端のアプリと仲介先の更新を同じ時間帯に行ってください。

[Cloudflare Access の仕様](https://developers.cloudflare.com/workers/configuration/cloudflare-access/)により、Worker 単位の保護は WebSocket 接続を拒否します。この手順ではホスト名単位で保護します。ローカル試験用の `local.json` は架空の本人情報を含むため配備しないでください。

## 既存の構成を引き継ぐ場合

以前の配備で Worker 名が自動生成名と異なる場合、独自のワークフローで `node deploy/run.mjs` を実行するステップに `SANDWICH_WORKER`（既存の Worker と Access アプリの共通名）と `SANDWICH_POLICY`（許可ポリシー名）を両方設定します。既存のカスタムドメイン、Worker、Access アプリ、許可条件が一致した場合のみその Worker を更新します。この指定では新規作成できません。通常のセルフホストには追加設定は不要です。

## 更新・停止

- 更新はフォークの変更を確認後、同じホスト名で `check` と `deploy` を実行します。Worker 名はホスト名から決まり、同じ配備先で再利用します。
- 許可メールを変更するときは、Zero Trust の対象アプリの Allow ポリシーと GitHub の `SANDWICH_EMAILS` を同じ内容にして再配備します。既存ポリシーの自動上書きは行いません。進行中の端末間接続はホストで終了してください。
- 競合や複数ページの警告が出たら、対象アカウント・ホスト名・既存設定を確認します。配備が途中で失敗すると、作成済みのリソースが残る場合があります。Worker だけ作成されてドメインが未設定の場合は、作成された Worker と Access を照合してから Cloudflare で同じカスタムドメインを関連付け、再度 `check` します。
- 運用を終了するときは端末の受信を止め、対象のカスタムドメイン、Worker、不要になった Durable Object と Access アプリを確認して削除し、配備用トークンを失効させます。

## 独自ビルド向けの更新配信（任意）

既定では更新用のバインディングがないため、認証後も `/updates/` は404を返します。配信を有効にする場合は、公開経路のない静的アセット専用 Worker を別に用意し、仲介側の Worker に `UPDATES` という名前の Service binding を設定します。仲介先の認証とメールの許可条件を通過した GET だけが対象です。

- 配信側は `workers_dev` と `preview_urls` を無効にし、カスタムドメインやルートを設定しません。アセットの直下には署名済みの更新情報と対応する配布物だけを配置します。
- 仲介側が `/updates/linux-amd64.txt` を受けた場合、内部サービスには `/linux-amd64.txt` を新しいリクエストで取りに行きます。利用者の Cookie、メール、クエリ文字列を引き渡しません。
- アプリ側では独自ビルドに限り `UPDATE_ACCESS=1` と同じホストの更新用パスを設定します。配信側でファイルが入れ替わっても、アプリ側は署名済み情報と内容の一致を検証してから適用します。

配布用 Worker の設定例です。空の新しい作業ディレクトリを使い、`assets` には署名後の `.txt` と `.bin` だけを入れてください。署名鍵は別の環境で扱います。

```json
{
  "name": "desk-files",
  "compatibility_date": "2026-12-01",
  "workers_dev": false,
  "preview_urls": false,
  "assets": { "directory": "./assets" }
}
```

配布用 Worker の名前が他の用途で使われていないことを確認し、この設定を `wrangler.json` として `wrangler deploy --config wrangler.json` で配備します。既存の HTTP ルートやカスタムドメインは使用しません。静的アセットの上限は[ファイルごとに25 MiB](https://developers.cloudflare.com/workers/platform/limits/)です。OSごとのファイル一式を同時に配備してください。

仲介用の配備環境には `SANDWICH_UPDATES=desk-files` を設定し、以後の配備でも維持します。`node deploy/run.mjs check` で別の Worker として存在すること、カスタムドメインがないことを確認してから `node deploy/run.mjs deploy` で有効にします。設定を省略して仲介を再配備するとバインディングは外れます。配布用 Worker の公開ルート、workers.dev、プレビューの無効化は管理画面でも確認してください。
