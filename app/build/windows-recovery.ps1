#Requires -Version 5.1
#Requires -RunAsAdministrator

[CmdletBinding(DefaultParameterSetName = 'Enable', SupportsShouldProcess)]
param(
    [Parameter(Mandatory, ParameterSetName = 'Enable')]
    [string] $Executable,

    [Parameter(ParameterSetName = 'Enable')]
    [switch] $PhysicalSignIn,

    [Parameter(Mandatory, ParameterSetName = 'Disable')]
    [switch] $Disable,

    [string] $Account = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
)

$ErrorActionPreference = 'Stop'
$identity = [System.Security.Principal.NTAccount]::new($Account)
$sid = $identity.Translate([System.Security.Principal.SecurityIdentifier])
$accountName = $sid.Translate([System.Security.Principal.NTAccount]).Value
$taskName = "Sandwich Recovery $($sid.Value)"
$desktopTask = "Sandwich Desktop $($sid.Value)"

if ($Disable) {
    foreach ($name in $desktopTask, $taskName) {
        if (Get-ScheduledTask -TaskName $name -TaskPath '\' -ErrorAction SilentlyContinue) {
            if ($PSCmdlet.ShouldProcess($name, 'Stop and remove the task')) {
                Stop-ScheduledTask -TaskName $name -TaskPath '\'
                Unregister-ScheduledTask -TaskName $name -TaskPath '\' -Confirm:$false
            }
        }
    }
    return
}

$app = Get-Item -LiteralPath $Executable
if ($app -isnot [System.IO.FileInfo] -or $app.Extension -ne '.exe' -or
    [System.IO.DriveInfo]::new($app.PSDrive.Root).DriveType -ne 'Fixed') {
    throw 'Select the installed Sandwich executable on a local fixed drive.'
}

$standbyArgument = '--standby'
if ($PhysicalSignIn) {
    $installed = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'Sandwich\Sandwich.exe'
    if (![string]::Equals($app.FullName, $installed, [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Physical sign-in requires Sandwich.exe installed in Program Files\Sandwich.'
    }
    $servicePath = Join-Path $app.DirectoryName 'SandwichSignInService.exe'
    $command = '"{0}" {1}' -f $servicePath, $sid.Value
    $service = Get-CimInstance -ClassName Win32_Service -Filter "Name = 'SandwichSignIn'"
    if (!$service -or $service.PathName -ne $command -or $service.StartName -ne 'LocalSystem' -or $service.StartMode -ne 'Auto') {
        throw 'Register the SandwichSignIn supervisor service for the selected recovery account first.'
    }
    $standbyArgument = '--standby-physical-signin'
}

if (!$PSCmdlet.ShouldProcess($accountName, 'Register the Sandwich startup and sign-in tasks')) {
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

$action = New-ScheduledTaskAction -Execute $app.FullName -Argument $standbyArgument -WorkingDirectory $app.DirectoryName
$trigger = New-ScheduledTaskTrigger -AtStartup
$settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
    -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew `
    -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

$desktopAction = New-ScheduledTaskAction -Execute $app.FullName -Argument '--on-login' -WorkingDirectory $app.DirectoryName
$desktopTrigger = New-ScheduledTaskTrigger -AtLogOn -User $accountName
$desktopPrincipal = New-ScheduledTaskPrincipal -UserId $accountName -LogonType Interactive -RunLevel Limited
$desktopSettings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
    -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew
$previousDesktop = $null
if (Get-ScheduledTask -TaskName $desktopTask -TaskPath '\' -ErrorAction SilentlyContinue) {
    $previousDesktop = Export-ScheduledTask -TaskName $desktopTask -TaskPath '\'
}

Register-ScheduledTask -TaskName $desktopTask -TaskPath '\' -Action $desktopAction -Trigger $desktopTrigger `
    -Principal $desktopPrincipal -Settings $desktopSettings -Force | Out-Null

try {
    # 起動時のバッチログオンだけに Windows の資格情報を使う。
    Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Action $action -Trigger $trigger -Settings $settings `
        -RunLevel Limited -User $accountName -Password ($credential.GetNetworkCredential().Password) -Force |
        Out-Null
} catch {
    if ($null -eq $previousDesktop) {
        Unregister-ScheduledTask -TaskName $desktopTask -TaskPath '\' -Confirm:$false
    } else {
        Register-ScheduledTask -TaskName $desktopTask -TaskPath '\' -Xml $previousDesktop -Force | Out-Null
    }
    throw
}
