# sandwich

Windows x64（WebView2）と Apple Silicon Mac（macOS 15.2 以降）に受信・操作の両方を実装した試験版です。Mac ホストは実機検証中です。両端末に最新版が必要です。

1. 両端末のアプリでCloudflare Accessにサインインします。
2. 操作される端末で「受信を開始」を押し、操作側で9桁の端末 ID を入力して「接続を要求」を押します。
3. 操作される端末で相手からの要求を確認し、60秒以内に初回は「許可して登録」、登録済みの場合は「接続を許可」を押します。相手がすべてのモニターを切り替えてPC全体を操作できるため、事前に各画面の表示を確認してください。
4. 操作側では接続直後から英数字、矢印、Shift、Control、Enter、左右クリック、ドラッグ、ホイールなどが使えます。日本語の直接入力、OS予約キー、管理者権限の画面は対象外です。
5. 操作側の「モニター」で表示先を選びます。1は主画面、残りは左から順に並び、同じ横位置では上から順です。Windowsの設定番号と異なる場合があります。切替時はキーとボタンを解放し、新しい画面が届くまで入力を止めます。切り替え後は対象の入力欄をクリックしてください。前面ウィンドウが別画面にある間はキー押下を破棄します。複数画面にまたがるウィンドウは、最も広い部分がある画面で判定します。画面の追加や配置変更後は再接続してください。
6. 「切断」またはホストの F12 長押しで終了します。次回は「登録済み端末」からIDを選べます。受信は手動で開始します。初期設定では毎回相手を確認します。

## 端末登録

同じ配備先とOSユーザーで端末鍵を保持します。Macはキーチェーン、WindowsはDPAPIを使用します。SQLiteには承認後の端末IDと公開鍵を保存します。ホームの「登録済み端末」から削除でき、接続中は「切断して登録解除」を選べます。相手側に残る記録は別途削除してください。「登録済み端末」で相手ごとに「毎回確認」「受信中は自動許可」を選べます。自動許可した端末は受信中に確認なしで全画面を閲覧・操作できます。登録解除後の再接続には再承認が必要です。

端末IDは公開鍵のハッシュから生成した9桁です。仲介側が端末鍵の署名を検証し、ホストIDと公開鍵の対応を保持します。IDが衝突した場合は接続を拒否します。Cloudflare Accessの認証期限が切れると再ログインが必要です。以前の試験版との相互接続はできません。

## 最小化と診断

- 右上の「最小化」でウィンドウをしまいます。遠隔操作を終了するには「切断」を使ってください。通信が途切れると、操作側からの応答を約4秒待ってホストで押下中のキーとボタンを解放します。
- Macで受信するには、システム設定の「プライバシーとセキュリティ」で画面収録とアクセシビリティの許可が必要です。自動付与はしません。配布版は開発用のアドホック署名です。
- 「性能」で受信画像の描画頻度・復号時間と通信統計を表示します。静止画面は同じ画像の再送を抑えるため低いFPSになります。
- 「診断ログ」は初期状態でオフです。有効時は状態の変化だけを直近200件までメモリに保持します。絞り込み後の内容をコピー・保存できます。自動送信はありません。

## 接続方式

操作画面はアプリに同梱します。認証後のルートは識別用のテキストだけを返します。Worker と Durable Objects は接続要求とWebRTC接続情報を仲介します。この試験版はWindows GDI または macOS ScreenCaptureKit で選択中の画面だけを取得し、WindowsはWIC、macOSはImage I/OでJPEGに圧縮します。映像と入力をWebRTC DataChannelで直接送受信します。最大毎秒10枚で、動画や高速操作には向きません。Cloudflare STUN を使い、TURN は使わないためネットワークによっては接続できません。

## 検証とビルド

signaling で Node 24 を使い npm ci、npm run check、npm run build を順番に実行します。local.json はテスト用の架空の本人情報を使うため外部公開しないでください。

Windows向けはMinGW互換のCコンパイラが必要です。app で信頼する HTTPS 配備先のルート URL（末尾の / を含む）を指定します。

```sh
(cd frontend && npm ci && npm run build)
go test -p 1 ./...
go build -tags production -ldflags "-X main.endpoint=$ENDPOINT" -o sandwich .
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -tags production -ldflags "-H windowsgui -X main.endpoint=$ENDPOINT" -o sandwich.exe .
```

## Linux（X11 試験実装）

GTK 4、WebKitGTK 6.0、libsecret、X11、XRandR 1.5、XTest、GdkPixbuf と各開発用パッケージが必要です。端末鍵は Secret Service に保存します。受信には X11 セッションと systemd-logind の Active、LockedHint を確認できる環境が必要です。デスクトップ側がロックを通知することも確認してください。Wayland での受信は未対応です。

仮想画面の検証は隔離した Xvfb とテスト専用キーリングで行います。普段使うキーリングにテスト鍵を作らないよう、通常の go test から分離しています。

```sh
XDG_SESSION_TYPE=x11 xvfb-run -a go test -p 1 -tags integration ./internal/device/capture/platform ./internal/device/input
go test -p 1 -tags integration ./internal/security/keystore
```
