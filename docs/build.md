# 開発と配布

各コマンドはリポジトリのルートから開始します。仲介サーバーの配備は[セルフホスト手順](../signaling/README.md)を参照してください。

## 開発環境

Go 1.27.5、CGO 用コンパイラ、Git、Bash、curl、tar、make、Node.js 26 LTS、npm を用意します。デスクトップ版には CMake、Perl、pkg-config、zlib の開発ファイルも必要です。Mac と Linux には shasum、Mac には Command Line Tools も用意します。

Windows x64 は MSYS2 の UCRT64 シェルでビルドします。Windows 版 CMake を PATH に追加し、以下を導入します。

```sh
pacman -S --needed make perl mingw-w64-ucrt-x86_64-{gcc,nasm,make,pkgconf,zlib}
```

PR 用 CI と配布用 CI は FreeRDP の準備後に通常・復旧の両構成を forme で検査します。手元では下記の復旧用スクリプトに `CHECK_RDP=1` を指定します。

forme 0.5.0 のみ、Go の自動 nonce 生成と Windows の svc.Handler が要求する引数の[既知の指摘2件](https://github.com/milkeclair/sandwich/issues/960)を、対象ソースと診断が一致する場合に許容します。forme の版を変えると指摘がなくても検査が停止します。更新時は `app/build/forme.mts` とそのテストを削除し、pre-push と `rdp-libs.sh` を `frontend/node_modules/.bin/forme check go` の直接実行に戻して全環境で検査してください。

クローンごとに `git config --local core.hooksPath .githooks` を実行します。Git のフック設定はクローンで引き継がれません。push 前に送信対象を一時展開し、整形・静的解析・テスト・ローカル Worker を検査します。actionlint と `gh actions-lock` が必要です。forme は初回に検査ツールを取得し、ハッシュを照合します。

[govulncheck](https://go.dev/doc/security/vuln/) は push 前に本体と仲介の Go コードを検査します。配布用の `CHECK_RDP=1` では FreeRDP 連携も対象です。Go の脆弱性データベースへの接続が必要です。該当する呼び出しが見つかった場合と検査自体に失敗した場合は処理が止まります。

## プルリクエストの検査

PR では仲介処理と共通画面を毎回検査します。README、docs の Markdown、画面ソースだけの変更では OS 別の検査を省きます。OS 固有の変更は該当環境で検査し、Linux 用のファイルは Android でも確認します。共通コードや分類できない差分は全環境が対象です。選択した検査がすべて成功すると `PR required checks` が通ります。

main の Go 依存やキャッシュキーに関わるビルド処理が変わると、`desktop` が検査専用で動き、次の PR から使えるキャッシュを作ります。配布用パッケージの作成は手動実行時のみです。リリースでは全環境が対象で、共通画面を一度ビルドした後に OS ごとに並列実行します。

## ビルド

ローカルのビルドスクリプトと push 前の検査は、Go、ネイティブビルド、Android のジョブ数を1に制限します。Go などを直接実行するときも、`bash app/build/serial.sh` をコマンドの前に付けると同じ制限が適用されます。

```bash
(
    source app/build/serial.sh
    (cd signaling && npm ci && npm run check && npm test && npm run build)
    cd app
    (cd frontend && npm ci && npm run build)
    bash build/vp9.sh
    go test ./...
    bash build/package.sh ../dist
)
```

配布物はルートの `dist/` に生成します。Windows では VP9 と Go で同じ UCRT64 のコンパイラを使います。Linux x64 版は単体の ELF 実行ファイルです。ダウンロード後に `chmod +x sandwich` で実行権限を付けてください。

GitHub Actions のデスクトップ版では Linux で共通画面を一度検査・ビルドし、各 OS のパッケージで利用します。OpenSSL・FreeRDP・WinPR、Opus、VP9・libyuv の静的ライブラリとヘッダーを Go のキャッシュとは別に保存します。OS・CPU・SDK/NDK・コンパイラ・ビルドスクリプト・オプションが一致したキャッシュだけを検証して再利用し、壊れている場合は取得元のハッシュを照合して再ビルドします。ライセンス通知とリンク・起動の検査はキャッシュの有無にかかわらず実行します。Android の Gradle Wrapper と依存ダウンロードもキャッシュします。

手元で同じ仕組みを使う場合は、信頼できる自分専用のキャッシュディレクトリを指定してからビルドします。同じディレクトリへの同時ビルドは避けてください。未指定のときは従来の手順です。

```sh
export SANDWICH_NATIVE_CACHE="$HOME/.cache/sandwich-native"
bash build/vp9.sh
bash build/package.sh ../dist
```

CI のログに `native cache built:` または `native cache hit:` が出ます。Windows の計測のみを手動実行する場合は desktop ワークフローで `Windows cache benchmark` を選びます。通常の Go テスト、リンク・ライセンス検査を実行しますが、配布物は公開せず、計測用のため forme の復旧構成検査は省略します。通常の検査と配布の条件は変わりません。キャッシュには署名鍵や配布物を保存しません。再ビルドが必要な場合は、使用中のビルドがないことを確認してから対象のキャッシュだけを削除してください。

Windows では `app/` で `go test -count=1 -run '^Test(ProcessResume|ReceiverCrash)$' ./internal/wailsapi` を実行すると、同じユーザーの別プロセスで DPAPI から端末鍵を復元し、受信再開の署名を検証できます。受信処理が異常終了した場合も検査します。

### ログイン前の復旧受付

「復旧の許可」で端末を選んだ後、受信する OS で起動時の復旧受付を設定します。

| 受信する端末 | 現在の対応状況 |
| --- | --- |
| Windows | [タスク スケジューラに登録](#windows-で起動時に復旧を受け付ける)できます。再起動からサインインまでの実機検証は未完了です。 |
| Omarchy | [greetd と systemd に復旧受付を導入](#omarchy-でログイン前に復旧を受け付ける)できます。実機での再起動と画面の引き継ぎは未確認です。 |
| macOS・Android | ログイン前の受信には対応していません。 |

Windows の `Sandwich.exe --standby` はバッチ実行専用です。現地でサインインすると復旧受付を終了します。「復旧の許可」では、RDP の有効状態、ネットワークレベル認証、既定ポート、サービスの稼働状態を確認します。操作側では初回接続時に接続先の証明書を確認します。

### Windows で起動時に復旧を受け付ける

標準 RDP とネットワークレベル認証 (NLA) を有効にし、Sandwich の「復旧の許可」で利用する端末を選びます。更新後も同じ絶対パスで実行できる場所に Sandwich を置きます。

管理者として Windows PowerShell を開き、[登録スクリプト](../app/build/windows-recovery.ps1)を実行します。`-Account` には普段 Sandwich を使う Windows アカウントを指定します。省略時は PowerShell を実行しているアカウントが対象です。

```powershell
.\app\build\windows-recovery.ps1 -Executable 'C:\Apps\Sandwich.exe' -Account 'PC\user'
```

資格情報の画面では、このアカウントの Windows パスワードを入力します。タスク スケジューラが起動時に通常権限で `--standby` を実行し、指定したユーザーがサインインしたあとに `--on-login` で Sandwich を起動します。Windows のパスワードを変更した場合や実行ファイルを移動した場合は再登録します。標準 RDP のサインインは接続時に行います。

```powershell
.\app\build\windows-recovery.ps1 -Disable -Account 'PC\user'
```

このコマンドで起動時とサインイン時のタスクを停止して、登録を解除します。

### Windows の物理コンソールでサインイン画面の取得を検証する

検証用 Windows x64 と上記の Windows ビルド環境を使い、`app/` で専用テストをコンパイルします。

```bash
bash build/nvenc.sh
bash build/serial.sh go test -p 1 -c -tags physicalsignin \
    -o ../dist/SandwichPhysicalSignIn.test.exe ./internal/device/capture/platform
```

テストの実行には、サインイン待ちの物理コンソールで Windows が `WinSta0\Winlogon` に割り当てた LocalSystem の検証プロセスが必要です。その条件を満たす環境で `SandwichPhysicalSignIn.test.exe -test.run '^TestPhysicalSignInDesktopCapture$' -test.v` を実行します。テストは RDP の受付条件とは独立に、物理コンソールの前面が Winlogon で、ユーザーがサインインしていないことをフレーム取得の前後で照合します。各画面を2回取得し、成功回数と寸法を報告します。ピクセルはメモリ内で破棄します。

これは物理コンソールの映像取得を個別に判定するテストです。Sandwich の接続受付、遠隔認証、入力とログイン後の切り替えは別途実機で検証します。

監督サービスが起動する取得専用の実行ファイルをビルドする場合は、同じ Windows x64 の UCRT64 環境の `app/` で次を実行します。配置と実行には、保護された導入先と、Windows が検証できる署名を付けた監督サービス・取得プログラムの組が必要です。

```bash
bash build/nvenc.sh
CGO_LDFLAGS="$(go env CGO_LDFLAGS) -static" bash build/serial.sh \
    go build -p 1 -trimpath -ldflags '-s -w -H windowsgui' \
    -o ../dist/SandwichSignInCapture.exe ./cmd/sandwich-signin-capture
```

監督サービスのバイナリは同じ環境の `app/` でビルドします。サービス名は `SandwichSignIn` です。サービスは、管理者が登録時に指定した受信アカウントの SID を設定に使います。接続できるのは、そのアカウントで通常権限のバッチとして動く署名済み `Sandwich.exe` です。受信側は、パイプが LocalSystem に所有され、セッション 0 で動く登録済みサービスのプロセスに接続していることを確認します。

```bash
CGO_ENABLED=0 bash build/serial.sh go build -p 1 -trimpath -ldflags '-s -w -H windowsgui' \
    -o ../dist/SandwichSignInService.exe ./cmd/sandwich-signin-service
```

Windows x64 のパッケージビルドは `sandwich.exe` に加え、同じビルドの本体・管理入力ヘルパー・監督サービス・画面取得バイナリと導入スクリプトを `sandwich-windows-console-unsigned.zip` にまとめます。Windows CI の手動実行では Windows 成果物から取得できます。署名環境で展開し、4つの実行ファイルに署名してから導入します。

初回導入では、`Sandwich.exe`、`SandwichConsoleInput.exe`、`SandwichSignInService.exe`、`SandwichSignInCapture.exe` の4つに同じ発行元証明書で埋め込み署名を付けます。管理者として 64 ビットの PowerShell を開き、保護された配置先にまとめて導入します。

```powershell
$publisher = '<配布元から照合した64桁のSHA-256>'
$account = 'PC\user'
.\app\build\install-windows-console-input.ps1 `
    -HostExecutable 'C:\Downloads\Sandwich.exe' `
    -InputExecutable 'C:\Downloads\SandwichConsoleInput.exe' `
    -SignInServiceExecutable 'C:\Downloads\SandwichSignInService.exe' `
    -SignInCaptureExecutable 'C:\Downloads\SandwichSignInCapture.exe' `
    -PublisherCertificateSha256 $publisher
.\app\build\install-windows-console-input.ps1 -RegisterPhysicalSignInService `
    -ReceiverAccount $account -PublisherCertificateSha256 $publisher
.\app\build\windows-recovery.ps1 -PhysicalSignIn -Account $account `
    -Executable (Join-Path $env:ProgramFiles 'Sandwich\Sandwich.exe')
```

監督サービスと復旧受付は Windows の次の起動時に開始し、サインイン後は `--on-login` で通常受付を開始します。復旧接続を利用する操作端末は、Sandwich の「復旧の許可」で指定します。

起動時に受け付ける復旧方式は、Windows アカウントごとに一つです。同じアカウントで `-PhysicalSignIn` を指定すると、すでに登録済みの標準 RDP の起動タスクを物理サインイン用に置き換えます。既存の受付を残す必要がある場合は、別の検証用 Windows を使います。導入と監督サービスの登録後、タスクを変更する前に `windows-recovery.ps1` に `-WhatIf` を付けて実行すると、実行ファイルの配置先とサービスの登録先を確認できます。

標準 RDP に戻す場合は、導入前に使用していた本体のパスと同じアカウントを指定し、`-PhysicalSignIn` を付けずに起動タスクを再登録してから、物理サインイン用の監督サービスを登録解除します。

```powershell
.\app\build\windows-recovery.ps1 -Account $account -Executable '<標準 RDP に使用する Sandwich.exe の絶対パス>'
.\app\build\install-windows-console-input.ps1 -UnregisterPhysicalSignInService -ReceiverAccount $account
```

起動時の復旧受付とサインイン時の通常受付を両方終了する場合は、次のコマンドで両タスクと監督サービスを登録解除できます。導入済みファイルは管理操作補助にも使えるよう残ります。

```powershell
.\app\build\windows-recovery.ps1 -Disable -Account $account
.\app\build\install-windows-console-input.ps1 -UnregisterPhysicalSignInService -ReceiverAccount $account
```

### Windows への復旧接続

OpenSSL と FreeRDP は取得時にハッシュを確認し、静的リンクします。利用者が FreeRDP を別途インストールする必要はありません。

署名や配布物の作成をせずに検査するには、画面と映像ライブラリを用意した後、`app/` で次のコマンドを実行します。実際の接続には Windows 側の復旧受付も必要です。

- Windows は `bash build/rdp-windows.sh` で復旧用ライブラリの外部 DLL が不要なことを確認します。
- Mac は `bash build/rdp-macos.sh` で Info.plist の最低対応 OS と照合します。
- Linux は `bash build/rdp-linux.sh` で実行ファイルの共有ライブラリを通知一覧と照合します。
- Android は `bash android/build.sh --check-rdp` で APK を作らず、arm64 版の共有ライブラリの依存と 16 KB ページ境界を検査します。

### Windows の UAC 確認画面の取得を検証する

同じ Windows x64 の UCRT64 環境の `app/` で、UAC 確認画面を読む専用テストをコンパイルします。

```bash
bash build/nvenc.sh
bash build/serial.sh go test -p 1 -c -tags physicalconsent \
    -o ../dist/SandwichPhysicalConsent.test.exe ./internal/device/capture/platform
```

実行には、サインイン済みでロックされていない検証機の物理コンソールと、Windows から `WinSta0\Winlogon` に割り当てられた LocalSystem の検証プロセスが必要です。本人が UAC 確認を表示している間に `SandwichPhysicalConsent.test.exe -test.run '^TestPhysicalConsentDesktopCapture$' -test.v` を実行します。テストは前面のプロセスが Windows の保護された `System32\consent.exe` であることを照合し、確認ウィンドウの表示範囲だけを切り出します。取得した2フレームの寸法を報告し、ウィンドウが移動したり前面から外れたりした場合はフレームを破棄します。入力・承認や設定変更を行うテストは別途検証します。

### Windows の管理操作補助を検証用に導入する

通常デスクトップの管理操作を検証するには、同じ発行元の Authenticode 署名付き `Sandwich.exe` と `SandwichConsoleInput.exe`、および信頼できる配布元から照合した発行元証明書の SHA-256 フィンガープリントが必要です。

本体は上の Windows x64 の手順で `dist/` にビルドします。同じチェックアウトの `app/` で、補助もビルドします。

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 bash build/serial.sh \
    go build -p 1 -trimpath -ldflags '-s -w -H windowsgui' \
    -o ../dist/SandwichConsoleInput.exe ./cmd/sandwich-console-input
```

署名担当者は、Windows SDK の [SignTool](https://learn.microsoft.com/en-us/windows/win32/seccrypto/signtool) で両方に埋め込み署名を付けます。Windows の現在のユーザーの `My` 証明書ストアを使う場合、署名環境の PowerShell で `dist/` を開き、発行元証明書と RFC 3161 のタイムスタンプ先を指定します。

```powershell
$publisherThumbprint = '<証明書ストアで署名証明書を選ぶための拇印>'
$timestampUrl = '<署名環境で承認済みのRFC 3161 URL>'
foreach ($image in @('Sandwich.exe', 'SandwichConsoleInput.exe')) {
    signtool sign /s My /sha1 $publisherThumbprint /fd SHA256 /tr $timestampUrl /td SHA256 $image
    if ($LASTEXITCODE -ne 0) { throw "Signing failed for $image" }
    signtool verify /pa /v $image
    if ($LASTEXITCODE -ne 0) { throw "Signature verification failed for $image" }
}
```

`/sha1` の値は証明書ストア内で署名証明書を特定するための拇印です。導入用の値には、発行元が別途提供する公開証明書の DER バイト列の SHA-256 を使います。

管理者として 64 ビットの PowerShell を開き、[導入スクリプト](../app/build/install-windows-console-input.ps1)を実行します。

```powershell
.\app\build\install-windows-console-input.ps1 `
    -HostExecutable 'C:\Downloads\Sandwich.exe' `
    -InputExecutable 'C:\Downloads\SandwichConsoleInput.exe' `
    -PublisherCertificateSha256 '<配布元から照合した64桁のSHA-256>'
```

2ファイルの署名、発行元とアクセス権の確認後、`Program Files\Sandwich` に配置します。既存の導入先がある場合は処理を中止します。表示された `Sandwich.exe` を通常権限で起動し、受信を停止してから、登録済み端末の「管理操作を準備」を使います。UAC の設定と標準 RDP の復旧受付の登録はこの導入では変更しません。

#### 許可済みの端末から通常接続で管理操作を使う

物理サインイン監督サービスを同じ Windows アカウント用に登録し、起動しておきます。管理操作を受けるアカウント本人が管理者 PowerShell で次を一度実行します。補助プログラムは、以降そのアカウントの対話ログオン時に起動します。

```powershell
.\app\build\install-windows-console-input.ps1 -RegisterAdministrativeHelper `
    -ReceiverAccount '端末名\ユーザー名' -PublisherCertificateSha256 '<配布元から照合した64桁のSHA-256>'
```

Windows の Sandwich で受信を停止し、対象端末の「管理操作を許可（UAC を含む）」を選びます。次回からその端末の通常接続で管理操作が有効になります。UAC が表示されたら操作端末から応答します。Windows 本来の承認は毎回必要です。補助プログラムが利用できない場合は通常共有が続きます。

端末ごとの許可は、登録済み端末の「管理操作の許可を取り消す」から解除できます。補助プログラムの自動起動を削除するには、同じアカウントの管理者 PowerShell で `-UnregisterAdministrativeHelper -ReceiverAccount '端末名\ユーザー名'` を指定します。

### Linux

- libvpx・libyuv の静的ライブラリ、PipeWire、GTK 4、WebKitGTK 6.0、libsecret、Wayland、xkbcommon、libX11、GdkPixbuf と開発用パッケージを用意します。
- 操作側は WebCodecs と `Uint8Array.fromBase64` を備えた WebKitGTK、GStreamer が必要です。Omarchy では `gst-inspect-1.0 vp9parse` と `gst-inspect-1.0 vp9dec` で確認します。AV1 の復号に対応する場合は接続時に WebCodecs で確認し、受信候補に加えます。音声共有には PipeWire の PulseAudio 互換サービスと `parec` が必要です。
- 端末鍵は Secret Service に保存します。ホストにはロック状態を通知する systemd-logind、Wayland、XDG Desktop Portal の ScreenCast と PipeWire が必要です。Hyprland は仮想キーボードとポインター、ほかの環境は RemoteDesktop を使います。ポータルで選択したモニターを共有します。

復旧受付の `--standby` は、受付プロセスと同じ所有者の WayVNC ソケットだけを使います。ログイン画面が前面を離れたら受付を終了します。`SO_PEERPIDFD` で接続相手のプロセスを監視できない場合は接続を拒否します。

通常の受付と復旧受付は、許可の撤回や受信停止を共有するために同じ登録 DB を参照します。ログイン画面のユーザーに鍵や DB を複製しないでください。

別ユーザーのログイン画面を使う場合は、`--recovery-seat` で `GetUnitByPIDFD` による登録サービスの照合と、logind による前面の greeter の照合を行います。

統合テストは `app/` で実行します。端末鍵の検査には `gnome-keyring-daemon`、`dbus-run-session`、`gdbus` が必要です。一時的な鍵保管領域を使い、別プロセスで受信登録を復元し、再開要求の署名を登録時の公開鍵で検証します。

```sh
bash build/pipewire.sh
go test -p 1 -tags integration ./internal/media/vp9
bash build/keyring.sh
```

#### Omarchy でログイン前に復旧を受け付ける

greetd のログイン画面を使う端末に、WayVNC 0.10 以降、PIDFD を照合できる Linux と systemd、Sandwich の Linux 実行ファイルを用意します。登録済みの通常ユーザーで「復旧の許可」を設定し、[ログイン後の受付](#omarchy-でログイン後に受信を再開する)も登録します。

1. root が管理する `/usr/local/bin/sandwich` に実行ファイルを配置します。次の操作は普段 Sandwich を使う通常ユーザーのログインセッションで実行します。資格情報には端末登録の署名専用の鍵を使い、平文のファイルを作らず systemd へ渡します。

   ```bash
   set -o pipefail
   app=/usr/local/bin/sandwich
   name=$("$app" --recovery-seat credential-name)
   sudo -v
   sudo install -d -m 0700 /etc/credstore.encrypted
   (
     # 暗号化が成功した場合だけ、既存の資格情報を置き換える。
     sealed=$(mktemp)
     trap 'rm -f -- "$sealed"' EXIT
     "$app" --recovery-seat credential |
       sudo systemd-creds encrypt --with-key=host --name="$name" - - > "$sealed" &&
       sudo install -m 0600 "$sealed" "/etc/credstore.encrypted/$name"
   )
   ```

   端末登録の署名鍵が旧形式の場合は、通常画面で端末を再登録して復旧を許可してから鍵を設定します。

2. [socket と service の設定](../app/build/omarchy/)を `/etc/systemd/system/` に配置します。service の `RECOVERY_USER` は登録した通常ユーザー、両方の `RECOVERY_CONFIG_HOME` はそのユーザーの設定ディレクトリの絶対パス（通常は `~/.config` の展開後）、`RECOVERY_CREDENTIAL` は上で取得した `$name`、`GREETER_UID` は `id -u greeter` の結果に置き換えます。socket のグループは greeter 専用にします。テンプレートは `greeter` グループを使います。

3. `/etc/sandwich/wayvnc.conf` を root 所有とし、greeter に読み取りだけを許可します。認証を有効にし、WayVNC 専用のユーザー名とパスワード、受信機のホスト名に対して操作側が信頼できる TLS 証明書と秘密鍵を設定します。秘密鍵も greeter だけが読み取れるようにします。[WayVNC の設定項目](https://man.archlinux.org/man/wayvnc.1#CONFIGURATION)

   ```ini
   enable_auth=true
   username=recovery
   password=<WayVNC 専用のパスワード>
   certificate_file=/etc/sandwich/wayvnc.crt
   private_key_file=/etc/sandwich/wayvnc.key
   ```

4. [画面側のスクリプト](../app/build/omarchy/greeter-recovery.sh)を root 所有で `/usr/local/libexec/sandwich-greeter-recovery` に置き、実行権限を付けます。Omarchy の greetd が使う Hyprland のログイン画面設定に起動フックを追加します。現行の Lua 設定では `/usr/share/omarchy/default/splash/greeter.lua` の末尾です。Omarchy が設定を更新した場合はフックが残っていることを確認します。

   ```lua
   hl.on("hyprland.start", function()
     hl.exec_cmd("/usr/local/libexec/sandwich-greeter-recovery")
   end)
   ```

5. `sudo systemctl enable --now sandwich-receiver.socket` で復旧受付を有効にします。次の起動で greeter が画面側のプロセスを起動します。WayVNC の認証後に表示されるログイン画面で、Omarchy の OS 認証を行います。通常画面に切り替わると、既存の端末登録を確認して通常受付へ再接続します。

無効にするには `sudo systemctl disable --now sandwich-receiver.socket` と `sudo systemctl stop sandwich-receiver.service` を実行し、greeter の起動フックと暗号化済みの資格情報を取り除きます。

#### Omarchy でログイン後に受信を再開する

受信登録を済ませたら、必要に応じて XDG のログイン項目に Sandwich を追加します。OS で本人の認証が済むと、受信が有効な場合だけ通常のウィンドウが開きます。自動許可は登録済み端末ごとの設定に従います。

Hyprland では、初回の共有時に使用するモニターをポータルで1台ずつ選びます。自動許可した端末からの再接続では、ポータルで選択の保存を許可したモニターが復元され、操作画面の番号タブで切り替えられます。共有するモニターを選び直す場合は、その端末の自動許可を解除してから設定し直します。

`~/.config/autostart/sandwich.desktop` の例です。実行ファイルは本人だけが書き換えられる場所に置き、`Exec` の引用符内に絶対パスを指定します。

```ini
[Desktop Entry]
Type=Application
Name=Sandwich
Exec="/home/user/Applications/sandwich" --on-login
```

同じパスに更新すれば設定はそのまま使えます。起動を解除するにはこのログイン項目を削除します。現在の受付も止める場合はアプリの「受信を停止」を押します。

### Android

Android の画面共有では、元の画面寸法で 60 FPS に対応する AV1 ハードウェアエンコーダーが初期化でき、相手も AV1 に対応する場合に MediaCodec を使います。それ以外は VP9 を使います。

Mac または Linux x64 で CMake、Perl、pkg-config、shasum、JDK 21、Android SDK（最低 API 34、コンパイルとターゲットは API 36、Build-Tools 36.0.0、NDK）を用意し、`JAVA_HOME` と `ANDROID_HOME` を設定します。

```sh
cd app
(cd frontend && npm ci && npm run build)
bash android/build.sh
```

出力先は `app/android/out/app/build/outputs/apk/` です。試験用は `debug/app-debug.apk`、自動更新用は `release/app-release-unsigned.apk` を署名して使います。

## マウス移動の切り分け

操作側では共有中に「性能」を開くか、診断ログを有効にします。ホスト側では「診断ログ」→「この起動中に記録」をオンにすると、相手の設定やバージョンに依存せず受信以降の件数を確認できます。「性能ログを保存」で数値を保存できます。移動の件数は計測開始からの累計で、モニター切り替えでリセットされます。座標や入力内容は記録しません。

- `moveWindow` と `moveSeen` はウィンドウ全体と共有映像での検出数です。`moveMerged` は描画待ちにまとめた回数です。
- `moveSent`、`moveReceived`、`moveGate` は送信、ホスト受信、入力処理への到着です。クリック直前にホストで追加する移動は `moveBeforeClick` にも計上します。
- `moveGenerationDrop` は切り替え前の指示、`moveMonitorDrop` は操作対象の不一致です。`moveRelay` は管理操作への中継回数です。
- Windows 通常入力の `moveSucceeded` と `moveFailed` は API の成否です。絶対移動の成功直後に位置を読み、`moveMatched`、`moveMismatch`、`moveUnreadable` で一致、不一致、取得失敗を区別します。後から位置が戻ったかは判定できません。

## GitHub Actions

PR は検査のみです。手動の `desktop`、`Android`、`Windows codec` は動作確認用です。外部 Action を変更したら `gh actions-lock` で固定先を更新し、差分を確認します。

## 署名付きリリース

配布担当者は最初に次の設定を行います。通常のビルドに署名鍵は不要です。

1. リポジトリ変数 `UPDATE_PUBLIC_KEY` に更新署名の Ed25519 公開鍵（小文字の16進数64桁）を登録します。
2. GitHub の Environment `release` は main ブランチだけに限定し、必須レビューを設定します。署名専用の 1Password Environment だけを読み取れる `OP_SERVICE_ACCOUNT_TOKEN` を Environment secret に、`OP_ENVIRONMENT_ID`、`ANDROID_CERT_SHA256`、`MAC_SIGN_ID` を Environment variables に登録します。証明書の指紋は Android が SHA-256、Mac が SHA-1 です。
3. 1Password に `ANDROID_KEYSTORE` と `MAC_KEYSTORE`（PKCS#12をBase64化）、`ANDROID_PASSWORD` と `MAC_PASSWORD`、`UPDATE_SIGNING_KEY`（PKCS#8 PEMをBase64化）を登録します。Androidの別名は `sandwich` です。署名鍵は継続して使用します。

「署名付きリリース」を main から実行し、未使用の安定版タグ（例 `v1.2.3`）を指定します。アプリ、更新情報、同梱する仲介サーバーには同じタグを使います。各項目は 0〜999 で、余分な先頭のゼロは使えません。Android の versionCode は major × 1,000,000 + minor × 1,000 + patch + 1 です。

4環境のビルドが成功したら、対象コミットと署名処理の変更を確認し、実行画面の「Review deployments」で `release` を1回承認します。macOS の同じジョブで Android、Mac、更新情報の順に署名します。署名と照合がすべて成功すると、別のジョブが GitHub Releases に下書きを作成します。

各端末での検証後に最新版として公開します。Windows は EXE、Linux は単体 ELF、Android は署名済み APK、Mac は初回用 DMG と更新用 ZIP です。更新用の4つの `.txt` と対応するファイルを同じリリースに残してください。下書きとプレリリースは自動更新の対象外です。

公開版は GitHub Releases から直接、署名済みの版番号とハッシュを確認して取得します。起動時と6時間ごとの確認に加え「更新を確認」からも実行できます。Android は OS のインストール許可が必要な場合があります。開発ビルドでは配布ページを開きます。

## 依存とライセンス

同等なら MIT を優先し、BSD・ISC も採用します。直接・間接依存と生成物の原文、Apache の NOTICE・変更表示、LGPL のリンク方法・差し替え・ソース提供、映像特許の条件を確認します。GPL・AGPL の追加は原則避けます。

配布する通知はアプリに同梱します。[通知のハッシュ一覧](../app/build/licenses/hashes.json)の差分を原文と照合してから更新します。

### Windows の映像処理

`bash build/vp9.sh` は Windows と Linux で NVENC の MIT ヘッダーも取得し、SHA-256 を照合します。ドライバーは配布物に含めません。Linux は既存の NVIDIA ドライバーの CUDA デバイス 0 を使い、ポータルで許可した映像を圧縮します。Windows は DXGI で各モニターを取得し、縮小は D3D11 で行います。接続時に全モニターで NVENC の AV1 が初期化でき、相手も AV1 を受け取れる場合に利用します。それ以外は VP9 を使います。Windows の縦回転画面は VP9 で回転を補正します。
