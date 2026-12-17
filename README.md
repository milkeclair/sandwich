# sandwich

Windows x64（WebView2）のPCを、Apple Silicon Mac または Windows のアプリから操作する試験版です。両端末に最新版が必要です。

1. 両端末のアプリでCloudflare Accessにサインインします。
2. Windowsで「受信を開始」を押し、操作側で9桁の端末 ID を入力して「接続を要求」を押します。
3. Windowsで相手からの要求を確認し、60秒以内に「接続を許可」を押して画面全体を選びます。相手はWindows全体を操作できます。モニターは1台にしてください。
4. 操作側では接続直後から英数字、矢印、Shift、Control、Enter、左右クリック、ドラッグ、ホイールなどが使えます。日本語の直接入力、OS予約キー、管理者権限の画面は対象外です。
5. 「切断」またはホストの F12 長押しで終了します。再接続時は ID を再発行します。

## 接続方式

操作画面はアプリに同梱します。認証後のルートは識別用のテキストだけを返します。Worker と Durable Objects は接続要求とWebRTC接続情報を仲介します。映像と入力は端末間で直接送受信します。Cloudflare STUN を使い、TURN は使わないためネットワークによっては接続できません。

## 検証とビルド

signaling で Node 24 を使い npm ci、npm run check、npm run build を順番に実行します。local.json はテスト用の架空の本人情報を使うため外部公開しないでください。

app で信頼する HTTPS 配備先のルート URL（末尾の / を含む）を指定します。

```sh
go test ./...
go build -tags production -ldflags "-X main.endpoint=$ENDPOINT" -o sandwich .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -ldflags "-H windowsgui -X main.endpoint=$ENDPOINT" -o sandwich.exe .
```
