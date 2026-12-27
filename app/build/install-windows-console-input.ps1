#Requires -Version 5.1
#Requires -RunAsAdministrator

[CmdletBinding(SupportsShouldProcess)]
param(
    [Parameter(Mandatory)]
    [string] $HostExecutable,

    [Parameter(Mandatory)]
    [string] $InputExecutable,

    [Parameter(Mandatory)]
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

if (![Environment]::Is64BitProcess) {
    throw 'Use a 64-bit PowerShell process.'
}

$hostSource = Get-ConsoleSource $HostExecutable 'Sandwich.exe'
$helperSource = Get-ConsoleSource $InputExecutable 'SandwichConsoleInput.exe'
$root = [Environment]::GetFolderPath([Environment+SpecialFolder]::ProgramFiles)
if ([string]::IsNullOrEmpty($root) -or ![System.IO.Directory]::Exists($root) -or
    [System.IO.DriveInfo]::new([System.IO.Path]::GetPathRoot($root)).DriveType -ne 'Fixed' -or
    ([System.IO.File]::GetAttributes($root) -band [System.IO.FileAttributes]::ReparsePoint) -ne 0) {
    throw 'Program Files must be a local, non-reparse directory.'
}

$destination = Join-Path $root 'Sandwich'
if (Test-Path -LiteralPath $destination) {
    throw 'The Sandwich installation directory already exists. No existing installation was modified.'
}
if (!$PSCmdlet.ShouldProcess($destination, 'Install the signed Sandwich application and console input helper')) {
    return
}

$stage = Join-Path $root ('.Sandwich-console-' + [Guid]::NewGuid().ToString('N'))
if (Test-Path -LiteralPath $stage) {
    throw 'The temporary installation path already exists.'
}

New-ConsoleStage $stage
$published = $false
try {
    $hostPath = Join-Path $stage 'Sandwich.exe'
    $helperPath = Join-Path $stage 'SandwichConsoleInput.exe'
    Set-ConsoleImage $hostSource $hostPath
    Set-ConsoleImage $helperSource $helperPath
    Assert-ConsoleAccess $stage
    Assert-ConsoleAccess $hostPath
    Assert-ConsoleAccess $helperPath
    Assert-ConsolePublisher $hostPath $PublisherCertificateSha256
    Assert-ConsolePublisher $helperPath $PublisherCertificateSha256

    [System.IO.Directory]::Move($stage, $destination)
    $published = $true
} finally {
    if (!$published) {
        try {
            [System.IO.File]::Delete((Join-Path $stage 'Sandwich.exe'))
            [System.IO.File]::Delete((Join-Path $stage 'SandwichConsoleInput.exe'))
            [System.IO.Directory]::Delete($stage)
        } catch {
            Write-Warning "Could not clean the temporary installation directory: $stage"
        }
    }
}

Write-Output (Join-Path $destination 'Sandwich.exe')
