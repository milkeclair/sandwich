# sandwich

Sandwich は [MIT ライセンス](LICENSE) のソフトウェアです。各 OS のアプリと画面（`app/`）、シグナリングサーバー（`signaling/`）、通信仕様（`protocol/`）、テスト、ビルドスクリプトをこのリポジトリで管理します。外部ライブラリや取り込んだ第三者のコードには、それぞれのライセンスが適用されます。

Windows x64（WebView2）、Apple Silicon Mac（macOS 15.2 以降）、Linux、Android の遠隔操作用試験版です。実機検証は完了していません。端末間で同じ版を使用してください。

1. 初回の受信または接続時に開く標準ブラウザでCloudflare Accessの本人確認を行い、アプリに戻ります。有効な認証結果はアプリの再起動後も再利用します。
2. 操作される端末で「受信を開始」を押し、操作側で英字12文字の端末 ID（例 `ABCD-EFGH-JKMN`、小文字・ハイフン省略可） を入力して「接続を要求」を押します。
3. 操作される端末で相手からの要求を確認し、60秒以内に初回は「許可して登録」、登録済みの場合は「接続を許可」を押します。相手がすべてのモニターを切り替えてPC全体を操作できるため、事前に各画面の表示を確認してください。

操作側の「フレームレート」で、接続中に30 fpsと60 fpsを切り替えられます。接続時は30 fpsです。滑らかさを重視する場合は60 fpsを選びます。設定は送信の目標値で、実際の描画頻度は端末と回線の負荷によって変わります。
4. 操作側では接続直後から英数字、矢印、Shift、Control、Enter、左右クリック、ドラッグ、ホイールなどが使えます。日本語の直接入力、OS予約キー、管理者権限の画面は対象外です。
5. 操作側の「モニター」で表示先を選びます。「倍率」で画面に合わせるか、75〜200%を選べます。1は主画面、残りは左から順に並び、同じ横位置では上から順です。Windowsの設定番号と異なる場合があります。切替時はキーとボタンを解放し、新しい画面が届くまで入力を止めます。WindowsとmacOSでは、切り替え先で手前にあるウィンドウへのフォーカス移動を試みます。OSが移動を拒否した場合や入力欄が選ばれていない場合は、対象の入力欄をクリックしてください。前面ウィンドウが別画面にある間はキー押下を破棄します。複数画面にまたがるウィンドウは、最も広い部分がある画面で判定します。画面の追加や配置変更後は再接続してください。
6. 「切断」またはホストの F12 長押しで終了します。次回は「登録済み端末」からIDを選べます。受信は手動で開始します。待受中の通信が途切れると1秒、2秒、4秒の間隔で最大3回再試行します。受付に戻ると回数はリセットされます。3回とも失敗したら「受信を開始」を押してください。切断すると再試行も止まります。初期設定では毎回相手を確認します。

「更新を確認」で配布元のリリース一覧を標準ブラウザで開けます。仲介先とアプリのバージョンが異なると接続時に通知します。汎用版は自動更新の通信を行わず、手動で更新します。専用版を作成するときは `EDITION=private`、`DEFAULT_SIGNALING_URL=https://desk.example.org/`、`RELEASES_URL=https://github.com/owner/repo/releases` の形式で指定します。仲介先には小文字のホスト名を使い、末尾に `/` を付けてください。デスクトップ版と Android 版はビルド開始時にこれらの設定を検査します。

## 再生音の共有

接続を許可すると、共有モニター以外のアプリや通知も含め、端末の再生音を操作側へ送ります。自動許可の相手も同様です。マイク入力は取得しません。操作側の「消音」は手元の再生を止めます。再開するときや自動再生が制限された場合は「音声を再生」を押します。共有を止めるには切断してください。

- Windows は既定の再生機器、Mac は画面収録を許可したシステムの再生音を使います。
- Omarchy は PipeWire の PulseAudio 互換サービスと `parec`（`libpulse`）が必要です。既定の出力モニターを使用します。
- Android は画面共有時に録音権限が必要です。許可した場合も再生元のアプリが共有を認めたメディアやゲームの音だけが対象です。

音声を取得できない場合も画面操作は続けられます。音声は端末間の専用 WebRTC DataChannel で 10 ms ごとに 48 kHz・16 bit・モノラルの PCM を送り、再送しません。音声データの通信量は毎秒約 768 kbit です。

## 端末登録

承認待ちで操作側がキャンセルした場合や承認期限が切れた場合、ホストは受付を再開します。次の接続には新しい要求が必要です。通信断からの再接続中に取り消した場合は、引き続き直前の登録端末だけを待ちます。

操作開始後に仲介サーバーとの通信だけが切れた場合は、端末間の接続を維持します。端末間の通信断を検出すると、直前の登録端末に限り1秒、2秒、4秒の間隔で最大3回再接続を試みます。ホストは受付再開から15秒間、同じ端末の要求を待ちます。「毎回確認」の場合は再接続にも許可が必要です。手動で切断した場合や待機時間を過ぎた場合は、ホストで「受信を開始」を押してから、操作側の「登録済み端末」で相手を選んでください。

同じ配備先とOSユーザーで端末鍵を保持します。Macはキーチェーン、WindowsはDPAPIを使用します。SQLiteには承認後の端末IDと公開鍵を保存します。ホームの「登録済み端末」から削除できます。登録済みの相手からの要求に対しては「拒否」で今回だけ断るか、「要求を終了して登録解除」で受信を停止して登録も削除できます。接続中は「切断して登録解除」を選べます。相手側に残る記録は別途削除してください。「登録済み端末」で相手ごとに「毎回確認」「受信中は自動許可」を選べます。自動許可した端末は受信中に確認なしで全画面を閲覧・操作できます。登録解除後の再接続には再承認が必要です。

初回の本人確認後、OSで保護した端末鍵から保存専用の鍵を導出し、Cloudflare Accessの認証結果をAES-GCMで暗号化して接続先ごとに保存します。再起動後も保存分を使い、認証の有効性はCloudflare Accessが判定します。Accessがログイン画面への転送を求めた場合に標準ブラウザで再認証し、成功時に保存分を更新します。通信断やアクセス拒否、本人確認の中断では削除しません。PINは保存しません。「この端末でログアウト」は現在の接続先のアプリ内認証だけを削除します。端末登録、ブラウザのセッション、他の端末の認証は維持されます。保存先の破損時にはログアウトで保存分を削除できます。OSの画面共有許可は別途必要です。

端末IDは公開鍵の SHA-256 の先頭48ビットを英字4文字ずつに区切ったものです。旧版の数字9桁のIDは、更新後の初回起動時に保存済みの公開鍵から変換します。登録と自動許可設定は維持されます。両端のアプリと仲介サーバーを合わせて更新してください。操作側と受信側は初回から相手の公開鍵で端末IDを再計算し、不一致なら拒否します。端末IDには衝突の可能性があり、初回は仲介先を信頼する必要があります。登録後は公開鍵全体を照合します。仲介側が端末鍵の署名を検証し、ホストIDと公開鍵の対応を保持します。IDが衝突した場合は接続を拒否します。接続ごとに双方が生成する乱数と相手の公開鍵を含め、WebRTC の接続情報に署名します。申告された端末名は本人確認には使用しません。仲介先では認証済みメールごとに拠点単位で毎分60回を目安に接続要求を制限します。Cloudflare Accessの認証期限が切れると再ログインが必要です。以前の試験版との相互接続はできません。

## 最小化と診断

- デスクトップの接続画面はタイトルバーの最小化や「閉じる」で非表示になり、受付や接続を維持します。Windows はタスクトレイ、macOS はメニューバー、Linux は Waybar などのトレイから「ウィンドウを表示」で戻せます。トレイの「切断」で受付や接続を止め、「終了」でアプリを終了します。Linux でトレイが使えない場合は OS の通常の最小化・終了動作になります。遠隔操作を終了するには「切断」を使ってください。最小化中にタイマーが遅れても、操作側はVP9映像の情報を受け取るたびに応答します。応答が約4秒途切れるとホストは押下中のキーとボタンを解放します。操作中に通信経路が予期せず閉じた場合は、登録済みの相手に限り最大3回再接続します。
- Macで受信するには、システム設定の「プライバシーとセキュリティ」で画面収録とアクセシビリティの許可が必要です。自動付与はしません。配布版は開発用のアドホック署名です。
- 「性能」で受信画像の描画頻度・復号時間と通信統計を表示します。静止画面は同じ画像の再送を抑えるため低いFPSになります。
- 「診断ログ」は初期状態でオフです。有効時は状態の変化だけを直近200件までメモリに保持します。絞り込み後の内容をコピー・保存できます。自動送信はありません。

## 接続方式

操作画面はアプリに同梱します。認証後のルートは識別用のテキストだけを返します。Worker と Durable Objects は接続要求とWebRTC接続情報を仲介します。Windows は GDI、macOS は ScreenCaptureKit、Linux は Wayland の ScreenCast と PipeWire、Android は MediaProjection と ImageReader で画面を取得します。接続先の応答を検証してから、共有する画面を libyuv で色変換し libvpx で VP9 Profile 0 に圧縮します。操作側には VP9 を受信できる WebRTC 環境が必要です。選択したモニターの映像トラックだけを表示します。WebView の画面側で MediaStreamTrackProcessor を使用できる場合は、動画要素の再生待ちを省き、最新のフレームを直接描画します。画面側にこの API がない WebView は動画要素で再生し、Linux では WebCodecs を使います。旧方式の端末と接続する場合は両端の更新が必要です。いずれも入力はDataChannelで直接送受信します。Cloudflare STUN を使い、TURN は使わないためネットワークによっては接続できません。

## 検証とビルド

signaling で Node 24 を使い npm ci、npm run check、npm run build を順番に実行します。local.json はテスト用の架空の本人情報を使うため外部公開しないでください。

Windows x64 は MinGW の GCC・G++ と NASM、macOS は Command Line Tools が必要です。Intel Mac では NASM も使用します。Git、Bash と make を用意してください。初回に build/vp9.sh が libvpx v1.17.0 のコミットを照合して、同梱の libyuv と一緒にビルドします。成果物は Go のビルドキャッシュ配下で再利用します。app で信頼する HTTPS 配備先のルート URL（末尾の / を含む）を指定します。

```sh
(cd frontend && npm ci && npm run build)
bash build/vp9.sh
go test -p 1 ./...
go build -tags production -ldflags "-X main.endpoint=$ENDPOINT" -o sandwich .
# Windows x64 では次のコマンドを使用
CGO_ENABLED=1 go build -tags production -ldflags "-H windowsgui -X main.endpoint=$ENDPOINT" -o sandwich.exe .
```

## Linux（Omarchy・Hyprland）

Linux の操作側は Go の Pion で WebRTC を処理し、WebKitGTK の WebCodecs で映像を復号します。VideoDecoder に加え、OS 側に GStreamer の VP9 パーサーとデコーダーが必要です。Omarchy では `gst-plugins-bad-libs`（`vp9parse`）と `gst-plugins-good`（`vp9dec`）をインストールしてください。各部品は `gst-inspect-1.0 vp9parse` と `gst-inspect-1.0 vp9dec` で確認できます。

ビルドには libvpx と libyuv の静的ライブラリ、PipeWire、GTK 4、WebKitGTK 6.0、libsecret、Wayland、xkbcommon、libX11（Wails が使用）、GdkPixbuf と各開発用パッケージが必要です。端末鍵は Secret Service に保存します。受信には systemd-logind の Active、LockedHint を確認できる環境が必要です。デスクトップ側がロックを通知することも確認してください。Wayland の受信には XDG Desktop Portal の ScreenCast、PipeWire が必要です。Hyprland 以外では RemoteDesktop も必要です。許可画面で選択したモニター間を操作側から切り替えられます。複数画面を許可できるかはポータルに依存します。Hyprlandでは切り替え時に hyprctl で選択した画面にフォーカスを移します。移動できない場合や他のWayland環境では入力欄をクリックしてください。キーボードはデスクトップ全体のフォーカスに従うため、共有画面以外での作業は避けてください。遠隔入力を提供しない環境では操作側のみ利用できます。Wayland ではポータルの共有停止またはアプリの切断を使用してください。

Hyprland では、受信側で共有するモニター全体を選びます。Sandwich は最初のフレームを受け取ってから、仮想キーボード v1 と仮想ポインター v2 を使います。キー入力はフォーカス中のアプリに届きます。共有の停止、ログインセッションのロック通知、切断で入力を終了します。画面が複数ある場合は共有元の出力名が必要です。仮想キーボードの配列は US です。ビルドには wayland-client と xkbcommon の開発パッケージも必要です。

仮想入力のヘッダーと定義は [Hyprland の protocols](https://github.com/hyprwm/Hyprland/tree/main/protocols) の virtual-keyboard-unstable-v1.xml と wlr-virtual-pointer-unstable-v1.xml から wayland-scanner 1.23.1 の client-header と private-code で生成しています。

Linux の受信は Wayland 専用です。XWayland で動くウィンドウも共有モニターの一部として扱います。画面取得の検査には隔離した PipeWire と GStreamer のテスト映像を使います。鍵の検証にはテスト専用キーリングを使います。普段使うキーリングにテスト鍵を作らないよう、通常の go test から分離しています。

```sh
bash build/pipewire.sh
go test -p 1 -tags integration ./internal/media/vp9
go test -p 1 -tags integration ./internal/security/keystore
```

## 仲介先

デスクトップ版と Android 版は、初回だけ仲介先の初期値を保存します。専用版の初期値は配布ファイルから読み取れるため、配布範囲に注意してください。アプリを更新しても保存済みの設定を優先します。

受信や接続を終了し、ホームの「仲介先の設定」で信頼する HTTPS の URL を保存すると、すぐに切り替わります。端末鍵、登録済み端末、自動許可、ログイン情報は仲介先ごとに分かれます。元の URL に戻すと以前の登録を再利用できます。

[自分の Cloudflare に仲介サーバーを配備する手順](signaling/README.md)では、GitHub のフォークに3項目を登録して手動で配備できます。

汎用デスクトップ版は接続先のビルド指定を省略できます。初回設定で信頼する HTTPS または WSS のホスト名を指定します。手動指定は OS のユーザー設定フォルダ内の sandwich/endpoint に保存し、ビルド時の指定に優先します。認証情報やパスを含む URL は指定できません。

## Android（arm64、Android 10以降、試験実装）

非公開 Actions の Android ジョブ、または macOS・Linux x64 のローカル環境で試験用 APK を生成できます。ローカルでは Go、Node.js、Git、make、JDK 21 と Android SDK（API 36、Build-Tools 36.0.0、NDK Side by side）を用意します。Mac では Command Line Tools も必要です。`JAVA_HOME` を JDK のホーム、`ANDROID_HOME` を SDK のルート（Mac の例は `$HOME/Library/Android/sdk`）に設定し、リポジトリのルートで実行します。

```sh
cd app
(cd frontend && npm ci && npm run build)
bash android/build.sh
```

出力先は `app/android/out/app/build/outputs/apk/debug/app-debug.apk` です。自動更新を有効にすると、`app/android/out/app/build/outputs/apk/release/app-release-unsigned.apk` も生成し、両方の APK で更新権限とインストール結果の受信設定を検査します。配布用 APK は署名してから使用します。汎用版は初回に HTTPS の仲介先を入力します。専用版は初回にビルドで指定された URL を保存します。操作側でバックグラウンドに移動すると切断します。受信側は、Android のユーザー補助で sandwich を本人が有効にし、接続のたびに OS から要求される全画面共有を許可する必要があります。自動許可した相手でもこの OS の確認は残ります。

遠隔からのタップとスワイプは端末全体に影響します。信頼できる相手だけを許可し、使用後は共有を停止してください。Android 13 以降で初めて共有するときに通知を許可すると、通知欄から「共有停止」を選べます。通知を許可しない場合もアプリに戻って「切断」で停止できます。ロック、画面回転、ユーザー補助の無効化で共有を終了する設計です。Android 13 以降では、フォーカス中の入力欄に英数字、矢印、編集キー、Shift・Ctrl を送信できます。キーを受け付けないアプリや、入力欄のない画面、Android 12 以前は対象外です。Android の共有は端末の主画面のみです。実機での動作は未確認です。

## GitHub Actions と配布

通常の push と PR ではローカルの pre-push で検査します。積み上げた変更をまとめて確認するときは、全変更を含む先端のブランチを選びます。

| 目的 | 手動で実行するワークフロー |
| --- | --- |
| デスクトップ1環境の検査とビルド | desktop の target で Linux（既定）、Windows、macOS から選択 |
| Android のビルド | Android |
| Windows の映像処理の統合テスト | Windows codec |
| 仲介処理とデスクトップ3環境、Android の一括検査 | desktop の all |

手動実行には対象のワークフローが既定ブランチに必要です。手動実行ではリリースを作成しません。main に取り込んだコミットに `v` で始まるタグを付けて push すると、desktop が一括検査とビルドを行い、配布物を照合してリリースの下書きを作成します。

## push 前の検査

初回はリポジトリのルートで `git config --local core.hooksPath .githooks` を実行します。Go 1.27.5、CGO 用コンパイラと OS の開発ライブラリ、golangci-lint 2.16.0、Node.js 26 LTS、npm、actionlint、Bash が必要です。新規クローンにはフックの有効化設定は引き継がれません。

画面の操作テストは `app/frontend` で `npm ci` の後に `npm test` で実行できます。Vitest と Testing Library で入力エラー、承認ボタンの表示、診断ログの初期状態を確認します。`npm run build` でも同じテストを実行します。

送信する各コミットの先端を一時領域に展開し、Actions とシェル、Biome、TypeScript、Go の整形と静的解析、テスト、ローカル Worker を順番に検査します。SQL は整形しません。作業中のファイルは変更しません。依存関係の初回取得には通信が必要です。失敗時は送信を中止します。手動で実行する場合は `bash .githooks/pre-push <<< "HEAD $(git rev-parse HEAD) HEAD 0"` を使います。

### ライブラリの選定

アプリ本体、画面、仲介サーバー、Android、OS 固有の実装、ビルドとテストのツールに共通の方針です。標準機能で十分な場合は依存を増やさず、必要な機能、保守状況、安全性、性能が同等なら MIT を優先し、BSD-2-Clause、BSD-3-Clause、ISC も採用します。

- Apache-2.0 は原文、変更箇所の表示、上流の NOTICE の有無を確認します。Cloudflare Access の認証処理には cloudflared、Android の WebView でメッセージ送信元を限定するために AndroidX WebKit を使います。
- LGPL はリンク方法、再配布の有無、差し替えやソース提供の条件を確認します。Linux では GStreamer などを OS から動的に読み込みます。GPL・AGPL の新規採用は原則避けます。
- 直接依存と間接依存を確認し、アプリに組み込むもの、Worker に配備するもの、OS から読み込むもの、開発時にだけ使うものを区別します。ツールが生成物に加えるコードとアセットも確認します。
- 映像方式の特許条件は、実装ライブラリの利用条件とは別に確認します。

### 配布時のライセンス通知

初回設定と接続画面の「ライセンス」から、オフラインで全文を読めます。配布時に別ファイルのダウンロードは不要です。アプリに組み込む各 OS 共通の `THIRD_PARTY_NOTICES.txt` の冒頭に Sandwich の MIT ライセンスを収録し、続けて外部ライブラリの通知を掲載します。Linux 版が動的に読み込む共有ライブラリと LGPL 2.1 の原文も収録します。Linux のパッケージ作成時に `readelf` で実行ファイルの直接の依存先を調べ、`app/build/licenses/linux.txt` と照合します。差分がある場合は依存先の変更理由と利用条件を確認してください。実行時に選択される GStreamer プラグインは、この照合の対象外です。

AppImage は単体で配布できます。起動部の再ビルド用に type2-runtime、libfuse、squashfuse のソースを AppImage 内の `sources/` に収録します。取り出し方はアプリ内の「ライセンス」にあります。起動部の更新時は `app/build/runtime.sh` のバイナリとソースの SHA-256、上流の変更パッチ、`app/build/licenses/appimage.txt` の原文と手順を一緒に確認します。

pre-push と配布時に、Go・フロントエンド・AndroidX WebKit の依存名とバージョン、各通知原文の SHA-256 を `app/build/licenses/hashes.json` と照合します。追加、削除、原文の変更があれば停止します。`app` で `node build/notices.mjs --list` を実行すると現在の一覧を確認できます。差分のある依存元の LICENSE と NOTICE を読み、配布条件と必要な原文が揃っていることを確認してから一覧を更新してください。

### Mac 版を同じ署名で更新する場合

ビルド環境に同じコード署名証明書と秘密鍵を用意し、`MAC_SIGN_ID` に証明書の SHA-1 フィンガープリント（40 桁の16進数）を指定します。専用キーチェーンを使う場合は `MAC_SIGN_KEYCHAIN` にそのファイルのパスを指定します。秘密鍵は配布物に含めません。証明書を指定して署名に失敗した場合、ビルドは停止します。

両変数を省略した試験版はアドホック署名です。この署名はビルドごとに macOS の識別条件が変わります。固定署名への初回移行時も、キーチェーンや画面収録などの許可が再度必要になる場合があります。OS の権限と Cloudflare Access のセッションは独立しています。

### 自動更新用の配布ファイル（試験中）

対象のOSとCPUごとに、`/updates/windows-amd64.bin` のような本体と `/updates/windows-amd64.txt` のような署名済み更新情報を1組だけ用意します。次の版は同じ名前で本体、更新情報の順に上書きします。切り替え途中で両者が一致しなければアプリは更新を見送ります。配布ファイルのハッシュは署名済み更新情報に含めます。キャッシュに古い版が残らないように、配布側では両方に `Cache-Control: no-store` を指定してください。

既存の `/v2/host/<端末ID>` は受信側、`/v2/viewer/<端末ID>` は操作側が使うシグナリングの入口です。端末署名のある通信方式を区別するための `v2` は、アプリの版番号とは独立しています。

独自ビルド（`EDITION=private`）で自動更新を有効にする場合だけ、次の3項目をまとめて設定します。Mac では固定のコード署名証明書も必要です。

| 変数 | 設定内容 |
| --- | --- |
| `UPDATE_URL` | 更新ファイルを置くディレクトリ。例は `https://downloads.example.org/updates/`。パスの各部分には英数字、ハイフン、アンダースコアを使用でき、末尾の `/` は必須です。 |
| `UPDATE_PUBLIC_KEY` | 更新署名を検証する Ed25519 公開鍵の32バイトを小文字16進数で指定します。 |
| `UPDATE_BUILD` | 版ごとに増やす正の整数（最大 2100000000）です。 |

アプリは指定したディレクトリにファイル名を連結します。仲介先を変更しても更新先と検証鍵は変わりません。通常はログイン情報を送信しません。更新時はリダイレクトを追いません。

独自ビルドで既存の Cloudflare Access 認証を使う場合は、初期の仲介先と同じ HTTPS ホストの `/updates/` を `UPDATE_URL` に指定し、`UPDATE_ACCESS=1` を設定します。配布側でもこのパスを同じ Access アプリで保護してください。アプリは設定中の仲介先が初期値と一致する間だけ、対象 OS と CPU の更新情報と本体の取得に保存済み認証を使います。端末鍵が開いていない場合や、Access が再ログインを求めた場合は更新を見送ります。更新処理からログイン画面を開いたり、保存済み認証を削除したりすることはありません。

配布物の署名はビルドと分け、署名環境で同じ `UPDATE_PUBLIC_KEY`、`UPDATE_BUILD` と `UPDATE_SIGNING_FILE`（秘密鍵のPEMファイルの場所）を指定します。次のコマンドはローカルで配布用のファイルを生成します。

```sh
node app/build/publish.mjs windows-amd64 dist/sandwich.exe dist/updates
node app/build/publish.mjs darwin-arm64 dist/sandwich.zip dist/updates
node app/build/publish.mjs linux-amd64 dist/sandwich.AppImage dist/updates
node app/build/publish.mjs android-arm64 dist/sandwich.apk dist/updates
```

Androidは同じ署名鍵で署名済みのAPKを使用します。Android 12以降でインストールが許可されている場合に限り、待受停止中に更新を試みます。OSが操作を求めた場合は見送ります。更新用の3項目をすべて省略すると手動更新になります。

## GitHub Actions の依存を更新する

初回に GitHub CLI で `gh extension install github/gh-actions-lock` を実行します。
外部 Action を変更したら、リポジトリのルートで `gh actions-lock` を実行し、
`.github/workflows/actions.lock` の提供元とコミットの変更を確認します。
`gh actions-lock --verify --fail-on-warning` で参照先と照合し、ワークフローとロックファイルを一緒にコミットしてください。
push 前の検査では `--verify-local` を使い、ネットワークに接続せずに登録漏れを検出します。
