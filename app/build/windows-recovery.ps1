#Requires -Version 5.1
#Requires -RunAsAdministrator

[CmdletBinding(DefaultParameterSetName = 'Enable', SupportsShouldProcess)]
param(
    [Parameter(Mandatory, ParameterSetName = 'Enable')]
    [string] $Executable,

    [Parameter(Mandatory, ParameterSetName = 'Disable')]
    [switch] $Disable,

    [string] $Account = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
)

$ErrorActionPreference = 'Stop'
$identity = [System.Security.Principal.NTAccount]::new($Account)
$sid = $identity.Translate([System.Security.Principal.SecurityIdentifier])
$accountName = $sid.Translate([System.Security.Principal.NTAccount]).Value
$taskName = "Sandwich Recovery $($sid.Value)"

if ($Disable) {
    if (Get-ScheduledTask -TaskName $taskName -TaskPath '\' -ErrorAction SilentlyContinue) {
        if ($PSCmdlet.ShouldProcess($taskName, 'Stop and remove the startup task')) {
            Stop-ScheduledTask -TaskName $taskName -TaskPath '\'
            Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false
        }
    }
    return
}

$app = Get-Item -LiteralPath $Executable
if ($app -isnot [System.IO.FileInfo] -or $app.Extension -ne '.exe' -or
    [System.IO.DriveInfo]::new($app.PSDrive.Root).DriveType -ne 'Fixed') {
    throw 'Select the installed Sandwich executable on a local fixed drive.'
}

if (!$PSCmdlet.ShouldProcess($taskName, 'Register the startup task')) {
    return
}

$credential = Get-Credential -UserName $accountName -Message 'Enter the Windows password for the account registered in Sandwich.'
if ($null -eq $credential) {
    return
}

$enteredAccount = [System.Security.Principal.NTAccount]::new($credential.UserName)
if ($enteredAccount.Translate([System.Security.Principal.SecurityIdentifier]) -ne $sid) {
    throw 'The credentials must belong to the selected account.'
}

$action = New-ScheduledTaskAction -Execute $app.FullName -Argument '--standby' -WorkingDirectory $app.DirectoryName
$trigger = New-ScheduledTaskTrigger -AtStartup
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
    -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew `
    -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

# Password ログオンでサインイン前からユーザーの DPAPI とネットワークを使う。
# 資格情報の保存とバッチログオンは Windows タスク スケジューラが扱う。
Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Action $action -Trigger $trigger -Settings $settings `
    -RunLevel Limited -User $accountName -Password ($credential.GetNetworkCredential().Password) -Force |
    Out-Null
