#Requires -Version 7.2

param(
    [Parameter(Mandatory)] [string] $Archive,
    [Parameter(Mandatory)] [ValidatePattern('^[a-fA-F0-9]{64}$')] [string] $ExpectedSha256
)

$ErrorActionPreference = 'Stop'

function Wait-SupervisorListeners([bool] $Expected) {
    $deadline = (Get-Date).AddSeconds(10)
    do {
        $pipes = [System.IO.Directory]::GetFiles('\\.\pipe\')
        $signIn = $pipes -contains '\\.\pipe\sandwich-signin-receiver'
        $consent = $pipes -contains '\\.\pipe\sandwich-consent-receiver'
        if (($signIn -eq $Expected) -and ($consent -eq $Expected)) {
            return
        }
        Start-Sleep -Milliseconds 200
    } until ((Get-Date) -ge $deadline)

    throw "The supervisor listeners did not reach the expected state: $Expected."
}

function Test-RecoveryTaskRegistration([string] $Setup, [string] $Installer, [string] $InstalledHost, [string] $Publisher) {
    $name = 'sw-ci-' + [guid]::NewGuid().ToString('N').Substring(0, 12)
    $password = ConvertTo-SecureString ('Probe!7-' + [guid]::NewGuid().ToString('N')) -AsPlainText -Force
    $user = $null
    $account = $null
    try {
        $user = New-LocalUser -Name $name -Password $password
        $account = $user.SID.Translate([System.Security.Principal.NTAccount]).Value
        $credential = [pscredential]::new($account, $password)
        $recoveryTask = "Sandwich Recovery $($user.SID.Value)"
        $desktopTask = "Sandwich Desktop $($user.SID.Value)"
        $names = $recoveryTask, $desktopTask

        function Get-Credential([string] $UserName, [string] $Message) {
            if ($UserName -ne $account) {
                throw 'Recovery setup requested credentials for a different account.'
            }
            return $credential
        }

        function Confirm-Tasks([string] $Argument) {
            $recovery = Get-ScheduledTask -TaskName $recoveryTask -TaskPath '\'
            $desktop = Get-ScheduledTask -TaskName $desktopTask -TaskPath '\'
            foreach ($task in $recovery, $desktop) {
                $principalName = $task.Principal.UserId
                if ($principalName -ne $user.SID.Value -and
                    [System.Security.Principal.NTAccount]::new($principalName).Translate([System.Security.Principal.SecurityIdentifier]).Value -ne $user.SID.Value) {
                    throw 'The recovery tasks were assigned to a different Windows account.'
                }
            }
            if ($recovery.Actions.Count -ne 1 -or $recovery.Actions[0].Execute -ne $InstalledHost -or
                $recovery.Actions[0].Arguments -ne $Argument -or $recovery.Principal.LogonType -ne 'Password' -or
                $recovery.Principal.RunLevel -ne 'Limited' -or $recovery.Triggers.Count -ne 1 -or
                $recovery.Triggers[0].CimClass.CimClassName -ne 'MSFT_TaskBootTrigger') {
                throw 'The startup task did not register the requested recovery mode with limited privileges.'
            }
            if ($desktop.Actions.Count -ne 1 -or $desktop.Actions[0].Execute -ne $InstalledHost -or
                $desktop.Actions[0].Arguments -ne '--on-login' -or $desktop.Principal.LogonType -ne 'Interactive' -or
                $desktop.Principal.RunLevel -ne 'Limited' -or $desktop.Triggers.Count -ne 1 -or
                $desktop.Triggers[0].CimClass.CimClassName -ne 'MSFT_TaskLogonTrigger') {
                throw 'The normal sign-in task did not register with limited interactive privileges.'
            }
        }

        & $Setup -Account $account -Executable $InstalledHost
        Confirm-Tasks '--standby'
        & $Installer -RegisterPhysicalSignInService -ReceiverAccount $account -PublisherCertificateSha256 $Publisher
        & $Setup -PhysicalSignIn -Account $account -Executable $InstalledHost
        Confirm-Tasks '--standby-physical-signin'
        & $Setup -Account $account -Executable $InstalledHost
        Confirm-Tasks '--standby'
        Write-Output 'Registered actual tasks for standard RDP, physical sign-in, and restored standard RDP.'
    } finally {
        try {
            if ($null -ne $user) {
                try {
                    if ($account) {
                        & $Setup -Disable -Account $account
                        if (Get-ScheduledTask -TaskName $names -TaskPath '\' -ErrorAction SilentlyContinue) {
                            throw 'The temporary recovery tasks were not removed.'
                        }
                    }
                } finally {
                    try {
                        if ($account) {
                            & $Installer -UnregisterPhysicalSignInService -ReceiverAccount $account
                        }
                    } finally {
                        Remove-LocalUser -SID $user.SID
                    }
                }
            }
        } finally {
            $password.Dispose()
        }
    }

    if ((Get-LocalUser -Name $name -ErrorAction SilentlyContinue) -or
        (Get-Service -Name 'SandwichSignIn' -ErrorAction SilentlyContinue)) {
        throw 'Temporary recovery account or supervisor remained after the task test.'
    }
    Write-Output 'Removed the temporary Windows account, tasks, and supervisor used for registration.'
}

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
$recoverySetup = Join-Path $kit 'windows-recovery.ps1'
$installedHost = Join-Path $destination 'Sandwich.exe'
$recoveryTasks = "Sandwich Recovery $($identity.User.Value)", "Sandwich Desktop $($identity.User.Value)"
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
    if (Get-ScheduledTask -TaskName $recoveryTasks -TaskPath '\' -ErrorAction SilentlyContinue) {
        throw 'Existing Sandwich recovery tasks were found on the temporary runner.'
    }

    $missingSupervisor = $false
    try {
        & $recoverySetup -PhysicalSignIn -Account $identity.Name -Executable $installedHost -WhatIf
    } catch {
        if ($_.Exception.Message -ne 'Register the SandwichSignIn supervisor service for the selected recovery account first.') {
            throw
        }
        $missingSupervisor = $true
    }
    if (!$missingSupervisor) {
        throw 'Physical sign-in setup accepted a missing supervisor service.'
    }

    & $installer -RegisterPhysicalSignInService -ReceiverAccount $identity.Name -PublisherCertificateSha256 $publisher
    $configuration = Get-CimInstance -ClassName Win32_Service -Filter "Name='$serviceName'"
    if ($configuration.StartMode -ne 'Auto' -or $configuration.StartName -ne 'LocalSystem') {
        throw 'The supervisor must be configured for automatic startup as LocalSystem.'
    }
    Write-Output 'Windows service manager reports automatic startup as LocalSystem.'

    & $recoverySetup -PhysicalSignIn -Account $identity.Name -Executable $installedHost -WhatIf
    & $recoverySetup -Account $identity.Name -Executable $installedHost -WhatIf
    if (Get-ScheduledTask -TaskName $recoveryTasks -TaskPath '\' -ErrorAction SilentlyContinue) {
        throw 'The WhatIf recovery preflight changed scheduled tasks.'
    }
    Write-Output 'Physical sign-in and standard RDP setup passed WhatIf; scheduled tasks were unchanged.'

    Start-Service -Name $serviceName
    Wait-SupervisorListeners -Expected $true
    if ((Get-Service -Name $serviceName).Status -ne 'Running') {
        throw 'The supervisor did not keep both protected listeners available.'
    }
    Write-Output 'Windows accepted the signed bundle and both supervisor listeners started.'

    Stop-Service -Name $serviceName
    Wait-SupervisorListeners -Expected $false
    if ((Get-Service -Name $serviceName).Status -ne 'Stopped') {
        throw 'The supervisor did not stop.'
    }
    Start-Service -Name $serviceName
    Wait-SupervisorListeners -Expected $true
    if ((Get-Service -Name $serviceName).Status -ne 'Running') {
        throw 'The supervisor did not restart.'
    }
    Write-Output 'Both supervisor listeners closed on stop and returned on restart.'

    & $installer -UnregisterPhysicalSignInService -ReceiverAccount $identity.Name
    Wait-SupervisorListeners -Expected $false
    Test-RecoveryTaskRegistration -Setup $recoverySetup -Installer $installer -InstalledHost $installedHost -Publisher $publisher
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
