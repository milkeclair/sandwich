#Requires -Version 5.1
#Requires -RunAsAdministrator

[CmdletBinding(DefaultParameterSetName = 'Install', SupportsShouldProcess)]
param(
    [Parameter(Mandatory, ParameterSetName = 'Install')]
    [Parameter(Mandatory, ParameterSetName = 'InstallPhysicalSignIn')]
    [string] $HostExecutable,

    [Parameter(Mandatory, ParameterSetName = 'Install')]
    [Parameter(Mandatory, ParameterSetName = 'InstallPhysicalSignIn')]
    [string] $InputExecutable,

    [Parameter(Mandatory, ParameterSetName = 'InstallPhysicalSignIn')]
    [string] $SignInServiceExecutable,

    [Parameter(Mandatory, ParameterSetName = 'InstallPhysicalSignIn')]
    [string] $SignInCaptureExecutable,

    [Parameter(Mandatory, ParameterSetName = 'RegisterAdministrative')]
    [switch] $RegisterAdministrativeHelper,

    [Parameter(Mandatory, ParameterSetName = 'UnregisterAdministrative')]
    [switch] $UnregisterAdministrativeHelper,

    [Parameter(Mandatory, ParameterSetName = 'RegisterPhysicalSignIn')]
    [switch] $RegisterPhysicalSignInService,

    [Parameter(Mandatory, ParameterSetName = 'UnregisterPhysicalSignIn')]
    [switch] $UnregisterPhysicalSignInService,

    [Parameter(Mandatory, ParameterSetName = 'RegisterPhysicalSignIn')]
    [Parameter(Mandatory, ParameterSetName = 'UnregisterPhysicalSignIn')]
    [Parameter(Mandatory, ParameterSetName = 'RegisterAdministrative')]
    [Parameter(Mandatory, ParameterSetName = 'UnregisterAdministrative')]
    [string] $ReceiverAccount,

    [Parameter(Mandatory, ParameterSetName = 'Install')]
    [Parameter(Mandatory, ParameterSetName = 'InstallPhysicalSignIn')]
    [Parameter(Mandatory, ParameterSetName = 'RegisterPhysicalSignIn')]
    [Parameter(Mandatory, ParameterSetName = 'RegisterAdministrative')]
    [ValidatePattern('^[a-fA-F0-9]{64}$')]
    [string] $PublisherCertificateSha256
)

$ErrorActionPreference = 'Stop'

function Get-ConsoleSource([string] $Path, [string] $ExpectedName) {
    $item = Get-Item -LiteralPath $Path
    if ($item -isnot [System.IO.FileInfo] -or $item.Name -ne $ExpectedName -or
        ($item.Attributes -band [System.IO.FileAttributes]::ReparsePoint) -ne 0 -or
        [System.IO.DriveInfo]::new($item.Directory.Root.FullName).DriveType -ne 'Fixed') {
        throw "Select the signed $ExpectedName file on a local fixed drive."
    }

    return $item
}

function Set-ConsoleImage([System.IO.FileInfo] $Source, [string] $Path) {
    $security = [System.Security.AccessControl.FileSecurity]::new()
    $security.SetSecurityDescriptorSddlForm('O:BAG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;0x1200a9;;;BU)')
    $write = [System.Security.AccessControl.FileSystemRights]::WriteData -bor
        [System.Security.AccessControl.FileSystemRights]::Synchronize

    $inputStream = [System.IO.File]::Open($Source.FullName, 'Open', 'Read', 'Read')
    try {
        if ($PSVersionTable.PSEdition -eq 'Desktop') {
            $outputStream = [System.IO.FileStream]::new($Path, 'CreateNew', $write, 'None', 4096, 'None', $security)
        } else {
            $file = [System.IO.FileInfo]::new($Path)
            $outputStream = [System.IO.FileSystemAclExtensions]::Create($file, 'CreateNew', $write, 'None', 4096, 'None', $security)
        }
        try {
            $inputStream.CopyTo($outputStream)
        } finally {
            $outputStream.Dispose()
        }
    } finally {
        $inputStream.Dispose()
    }
}

function Assert-ConsolePublisher([string] $Path, [string] $ExpectedSha256) {
    $signature = Get-AuthenticodeSignature -LiteralPath $Path
    if ($signature.Status -ne 'Valid' -or $signature.SignatureType -ne 'Authenticode' -or
        $null -eq $signature.SignerCertificate) {
        throw "Windows did not validate the embedded Authenticode signature on $([System.IO.Path]::GetFileName($Path))."
    }

    $hasher = [System.Security.Cryptography.SHA256]::Create()
    try {
        $fingerprint = [BitConverter]::ToString($hasher.ComputeHash($signature.SignerCertificate.RawData)).Replace('-', '')
    } finally {
        $hasher.Dispose()
    }

    if ($fingerprint -ne $ExpectedSha256) {
        throw "The publisher certificate does not match for $([System.IO.Path]::GetFileName($Path))."
    }
}

function New-ConsoleStage([string] $Stage) {
    $security = [System.Security.AccessControl.DirectorySecurity]::new()
    $security.SetSecurityDescriptorSddlForm('O:BAG:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)')
    if ($PSVersionTable.PSEdition -eq 'Desktop') {
        [System.IO.Directory]::CreateDirectory($Stage, $security) | Out-Null
    } else {
        [System.IO.FileSystemAclExtensions]::CreateDirectory($security, $Stage) | Out-Null
    }
}

function Assert-ConsoleAccess([string] $Path) {
    $acl = Get-Acl -LiteralPath $Path
    $administrators = 'S-1-5-32-544'
    $system = 'S-1-5-18'
    $users = 'S-1-5-32-545'
    $owner = $acl.GetOwner([System.Security.Principal.SecurityIdentifier]).Value
    $rules = $acl.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier])

    if (!$acl.AreAccessRulesProtected -or $owner -ne $administrators -or $rules.Count -ne 3) {
        throw "Unexpected access control on $Path."
    }

    $permissions = @{}
    $permissions[$administrators] = [System.Security.AccessControl.FileSystemRights]::FullControl
    $permissions[$system] = [System.Security.AccessControl.FileSystemRights]::FullControl
    $permissions[$users] = [System.Security.AccessControl.FileSystemRights]::ReadAndExecute -bor
        [System.Security.AccessControl.FileSystemRights]::Synchronize
    foreach ($rule in $rules) {
        $sid = $rule.IdentityReference.Value
        if (!$permissions.ContainsKey($sid) -or $rule.AccessControlType -ne 'Allow' -or $rule.FileSystemRights -ne $permissions[$sid]) {
            throw "Unexpected access rule on $Path."
        }
        $permissions.Remove($sid)
    }
}

function Register-ConsoleHelper([string] $TaskName, [string] $OwnerSid, [string] $Directory) {
    $scheduler = New-Object -ComObject 'Schedule.Service'
    $scheduler.Connect()
    $folder = $scheduler.GetFolder('\')
    $definition = $scheduler.NewTask(0)

    $interactiveToken = 3
    $definition.Principal.UserId = $OwnerSid
    $definition.Principal.LogonType = $interactiveToken
    $definition.Principal.RunLevel = 1 # TASK_RUNLEVEL_HIGHEST

    $trigger = $definition.Triggers.Create(9) # TASK_TRIGGER_LOGON
    $trigger.UserId = $OwnerSid
    $action = $definition.Actions.Create(0) # TASK_ACTION_EXEC
    $action.Path = Join-Path $Directory 'SandwichConsoleInput.exe'
    $action.Arguments = '--administrative-broker'
    $action.WorkingDirectory = $Directory

    $definition.Settings.ExecutionTimeLimit = 'PT0S'
    $definition.Settings.MultipleInstances = 2 # TASK_INSTANCES_IGNORE_NEW
    $definition.Settings.DisallowStartIfOnBatteries = $false
    $definition.Settings.StopIfGoingOnBatteries = $false

    # TASK_CREATE | TASK_DONT_ADD_PRINCIPAL_ACE: 管理者と SYSTEM だけがタスクの定義を変更する。
    $security = 'O:BAG:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)'
    $task = $folder.RegisterTaskDefinition($TaskName, $definition, 18, $OwnerSid, $null, $interactiveToken, $security)
    try {
        $task.Run($null) | Out-Null
    } catch {
        $folder.DeleteTask($TaskName, 0)
        throw
    }
}

if (![Environment]::Is64BitProcess) {
    throw 'Use a 64-bit PowerShell process.'
}

$root = [Environment]::GetFolderPath([Environment+SpecialFolder]::ProgramFiles)
if ([string]::IsNullOrEmpty($root) -or ![System.IO.Directory]::Exists($root) -or
    [System.IO.DriveInfo]::new([System.IO.Path]::GetPathRoot($root)).DriveType -ne 'Fixed' -or
    ([System.IO.File]::GetAttributes($root) -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
    throw 'Program Files must be a local, non-reparse directory.'
}

$destination = Join-Path $root 'Sandwich'

if ($RegisterPhysicalSignInService -or $UnregisterPhysicalSignInService -or $RegisterAdministrativeHelper -or $UnregisterAdministrativeHelper) {
    $account = [System.Security.Principal.NTAccount]::new($ReceiverAccount)
    $sid = $account.Translate([System.Security.Principal.SecurityIdentifier]).Value
    if ($sid -in 'S-1-5-18', 'S-1-5-19', 'S-1-5-20') {
        throw 'Select the Windows user account that runs the limited Sandwich recovery task.'
    }

    $command = '"{0}" {1}' -f (Join-Path $destination 'SandwichSignInService.exe'), $sid
    $existing = Get-CimInstance -ClassName Win32_Service -Filter "Name = 'SandwichSignIn'"
    if ($existing -and ($existing.PathName -ne $command -or $existing.StartName -ne 'LocalSystem')) {
        throw 'An incompatible SandwichSignIn service is already registered.'
    }
}

if ($RegisterAdministrativeHelper -or $UnregisterAdministrativeHelper) {
    if ([System.Security.Principal.WindowsIdentity]::GetCurrent().User.Value -ne $sid) {
        throw 'Run the command as the administrator account that will receive Sandwich connections.'
    }

    $taskName = "Sandwich-Administration-$sid"
    $existingTask = Get-ScheduledTask -TaskPath '\' -TaskName $taskName -ErrorAction SilentlyContinue
    if ($UnregisterAdministrativeHelper) {
        $helper = Join-Path $destination 'SandwichConsoleInput.exe'
        if ($existingTask -and ($existingTask.Actions.Count -ne 1 -or $existingTask.Actions[0].Execute -ne $helper -or
            $existingTask.Actions[0].Arguments -ne '--administrative-broker')) {
            throw 'An incompatible administrative helper task is already registered.'
        }

        if ($existingTask -and $PSCmdlet.ShouldProcess($taskName, 'Stop and unregister the administrative helper')) {
            Stop-ScheduledTask -InputObject $existingTask
            Unregister-ScheduledTask -InputObject $existingTask -Confirm:$false
        }
        return
    }

    if ($existingTask) {
        throw 'The administrative helper task already exists.'
    }

    if (!$existing -or $existing.State -ne 'Running') {
        throw 'Start the signed SandwichSignIn supervisor service for the same account first.'
    }

    Assert-ConsoleAccess $destination
    foreach ($name in 'Sandwich.exe', 'SandwichConsoleInput.exe', 'SandwichSignInService.exe', 'SandwichSignInCapture.exe') {
        $image = Get-ConsoleSource (Join-Path $destination $name) $name
        Assert-ConsoleAccess $image.FullName
        Assert-ConsolePublisher $image.FullName $PublisherCertificateSha256
    }

    if ($PSCmdlet.ShouldProcess($ReceiverAccount, 'Start the signed administrative helper at the interactive logon for the account')) {
        Register-ConsoleHelper $taskName $sid $destination
    }
    return
}

if ($UnregisterPhysicalSignInService) {
    if ($existing -and $PSCmdlet.ShouldProcess($ReceiverAccount, 'Stop and unregister the physical sign-in supervisor')) {
        if ($existing.State -ne 'Stopped') {
            Stop-Service -Name 'SandwichSignIn'
        }
        $result = Invoke-CimMethod -InputObject $existing -MethodName Delete
        if ($result.ReturnValue -ne 0) {
            throw "Could not unregister the physical sign-in supervisor. Windows returned $($result.ReturnValue)."
        }
    }
    return
}

if ($RegisterPhysicalSignInService) {
    if (![System.IO.Directory]::Exists($destination) -or
        ([System.IO.File]::GetAttributes($destination) -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw 'Install the signed physical sign-in bundle first.'
    }
    Assert-ConsoleAccess $destination
    foreach ($name in 'Sandwich.exe', 'SandwichSignInService.exe', 'SandwichSignInCapture.exe') {
        $image = Get-ConsoleSource (Join-Path $destination $name) $name
        Assert-ConsoleAccess $image.FullName
        Assert-ConsolePublisher $image.FullName $PublisherCertificateSha256
    }

    if ($existing) {
        if ($existing.StartMode -ne 'Auto') {
            throw 'An incompatible SandwichSignIn service is already registered.'
        }
        return
    }

    if ($PSCmdlet.ShouldProcess($ReceiverAccount, 'Register the physical sign-in supervisor as an automatic LocalSystem service')) {
        New-Service -Name 'SandwichSignIn' -DisplayName 'Sandwich physical sign-in' `
            -BinaryPathName $command -StartupType Automatic | Out-Null
    }
    return
}

$sources = @(
    Get-ConsoleSource $HostExecutable 'Sandwich.exe'
    Get-ConsoleSource $InputExecutable 'SandwichConsoleInput.exe'
)
if ($PSCmdlet.ParameterSetName -eq 'InstallPhysicalSignIn') {
    $sources += Get-ConsoleSource $SignInServiceExecutable 'SandwichSignInService.exe'
    $sources += Get-ConsoleSource $SignInCaptureExecutable 'SandwichSignInCapture.exe'
}

if (Test-Path -LiteralPath $destination) {
    throw 'The Sandwich installation directory already exists. No existing installation was modified.'
}
if (!$PSCmdlet.ShouldProcess($destination, 'Install the selected signed Sandwich executables')) {
    return
}

$stage = Join-Path $root ('.Sandwich-console-' + [Guid]::NewGuid().ToString('N'))
if (Test-Path -LiteralPath $stage) {
    throw 'The temporary installation path already exists.'
}

New-ConsoleStage $stage
$published = $false
try {
    Assert-ConsoleAccess $stage
    foreach ($source in $sources) {
        $path = Join-Path $stage $source.Name
        Set-ConsoleImage $source $path
        Assert-ConsoleAccess $path
        Assert-ConsolePublisher $path $PublisherCertificateSha256
    }

    [System.IO.Directory]::Move($stage, $destination)
    $published = $true
} finally {
    if (!$published) {
        try {
            foreach ($source in $sources) {
                [System.IO.File]::Delete((Join-Path $stage $source.Name))
            }
            [System.IO.Directory]::Delete($stage)
        } catch {
            Write-Warning "Could not clean the temporary installation directory: $stage"
        }
    }
}

Write-Output (Join-Path $destination 'Sandwich.exe')
