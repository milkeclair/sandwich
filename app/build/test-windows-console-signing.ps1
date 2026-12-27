#Requires -Version 7.2

param(
    [Parameter(Mandatory)] [string] $Archive,
    [Parameter(Mandatory)] [ValidatePattern('^[a-fA-F0-9]{64}$')] [string] $ExpectedSha256
)

$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    $env:GITHUB_REF_NAME -ne 'test/windows-console-current-probe' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'Run this probe only in its isolated GitHub-hosted Windows job.'
}

$identity = [System.Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [System.Security.Principal.WindowsPrincipal]::new($identity)
if (!$principal.IsInRole([System.Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'The Windows probe needs a hosted administrator session.'
}

if ((Get-FileHash -LiteralPath $Archive -Algorithm SHA256).Hash -ne $ExpectedSha256) {
    throw 'The previously verified unsigned Windows bundle does not match.'
}

$destination = Join-Path $env:ProgramFiles 'Sandwich'
$serviceName = 'SandwichSignIn'
if ((Test-Path -LiteralPath $destination) -or (Get-Service -Name $serviceName -ErrorAction SilentlyContinue)) {
    throw 'An existing Sandwich installation was found on the temporary runner.'
}

$temp = Join-Path $env:RUNNER_TEMP ('sandwich-console-probe-' + [guid]::NewGuid().ToString('N'))
$kit = Join-Path $temp 'kit'
$cert = $null
$installer = Join-Path $kit 'install-windows-console-input.ps1'
$installAttempted = $false

try {
    New-Item -ItemType Directory -Path $temp | Out-Null
    Expand-Archive -LiteralPath $Archive -DestinationPath $kit
    $installArguments = @{
        HostExecutable = Join-Path $kit 'Sandwich.exe'
        InputExecutable = Join-Path $kit 'SandwichConsoleInput.exe'
        SignInServiceExecutable = Join-Path $kit 'SandwichSignInService.exe'
        SignInCaptureExecutable = Join-Path $kit 'SandwichSignInCapture.exe'
    }
    $installAttempted = $true
    $rejected = $false
    try {
        & $installer @installArguments -PublisherCertificateSha256 ('0' * 64)
    } catch {
        if ($_.Exception.Message -ne 'Windows did not validate the embedded Authenticode signature on Sandwich.exe.') {
            throw
        }
        $rejected = $true
    }
    if (!$rejected -or (Test-Path -LiteralPath $destination) -or
        (Get-ChildItem -LiteralPath $env:ProgramFiles -Filter '.Sandwich-console-*')) {
        throw 'The unsigned bundle was not rejected and rolled back.'
    }
    Write-Output 'Unsigned bundle rejected and staging directory removed.'

    $cert = New-SelfSignedCertificate -Type CodeSigningCert -Subject "CN=Sandwich CI probe $env:GITHUB_RUN_ID" `
        -CertStoreLocation 'Cert:\CurrentUser\My' -KeyExportPolicy NonExportable -NotAfter (Get-Date).AddHours(4)
    $public = Join-Path $temp 'probe.cer'
    Export-Certificate -Cert $cert -FilePath $public | Out-Null
    Import-Certificate -FilePath $public -CertStoreLocation 'Cert:\LocalMachine\Root' | Out-Null

    $publisher = $cert.GetCertHashString([System.Security.Cryptography.HashAlgorithmName]::SHA256)
    $images = 'Sandwich.exe', 'SandwichConsoleInput.exe', 'SandwichSignInService.exe', 'SandwichSignInCapture.exe'
    foreach ($image in $images) {
        $path = Join-Path $kit $image
        $signature = Set-AuthenticodeSignature -LiteralPath $path -Certificate $cert -HashAlgorithm SHA256
        if ($signature.Status -ne 'Valid' -or $signature.SignatureType -ne 'Authenticode' -or
            $signature.SignerCertificate.Thumbprint -ne $cert.Thumbprint) {
            throw ("Embedded signature verification failed for {0}: {1}" -f $image, $signature.Status)
        }
        Write-Output ("Authenticode verified: {0}" -f $image)
    }

    & $installer @installArguments -PublisherCertificateSha256 $publisher
    & $installer -RegisterPhysicalSignInService -ReceiverAccount $identity.Name -PublisherCertificateSha256 $publisher
    Start-Service -Name $serviceName

    $deadline = (Get-Date).AddSeconds(10)
    do {
        $pipes = [System.IO.Directory]::GetFiles('\\.\pipe\')
        $available = $pipes -contains '\\.\pipe\sandwich-signin-receiver' -and
            $pipes -contains '\\.\pipe\sandwich-consent-receiver'
        if (!$available) {
            Start-Sleep -Milliseconds 200
        }
    } until ($available -or (Get-Date) -ge $deadline)

    if (!$available -or (Get-Service -Name $serviceName).Status -ne 'Running') {
        throw 'The supervisor did not keep both protected listeners available.'
    }
    Write-Output 'Windows accepted the signed bundle and both supervisor listeners started.'
} finally {
    try {
        if ($installAttempted) {
            & $installer -UnregisterPhysicalSignInService -ReceiverAccount $identity.Name
            if (Test-Path -LiteralPath $destination) {
                Remove-Item -LiteralPath $destination -Recurse -Force
            }
        }
    } finally {
        if ($null -ne $cert) {
            $thumb = $cert.Thumbprint
            if (Test-Path -LiteralPath "Cert:\LocalMachine\Root\$thumb") {
                Remove-Item -LiteralPath "Cert:\LocalMachine\Root\$thumb"
            }
            Remove-Item -LiteralPath "Cert:\CurrentUser\My\$thumb" -DeleteKey
        }
        if (Test-Path -LiteralPath $temp) {
            Remove-Item -LiteralPath $temp -Recurse -Force
        }
    }
}

if ((Test-Path -LiteralPath $destination) -or (Get-Service -Name $serviceName -ErrorAction SilentlyContinue) -or
    (Test-Path -LiteralPath "Cert:\LocalMachine\Root\$($cert.Thumbprint)") -or
    (Test-Path -LiteralPath "Cert:\CurrentUser\My\$($cert.Thumbprint)")) {
    throw 'The Windows probe left temporary configuration behind.'
}
Write-Output 'Temporary service, installation, and certificate removed.'
