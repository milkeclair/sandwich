#Requires -Version 7.2

param([Parameter(Mandatory)] [string] $Archive)

$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    $env:GITHUB_REF_NAME -ne 'test/windows-console-pipe-denials' -or $env:RUNNER_OS -ne 'Windows') {
    throw 'Run this probe only in its isolated GitHub-hosted Windows job.'
}

$identity = [System.Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [System.Security.Principal.WindowsPrincipal]::new($identity)
if (!$principal.IsInRole([System.Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw 'The Windows probe needs a hosted administrator session.'
}

$expected = '006b56138a4cb64eaf5dba8e8387947ad22a51f9ecefaaa38645010618ab3f9b'
if ((Get-FileHash -LiteralPath $Archive -Algorithm SHA256).Hash -ne $expected) {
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

$publisherPolicyPath = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System'
$uacBefore = (Get-ItemProperty -LiteralPath $publisherPolicyPath | Select-Object EnableLUA, PromptOnSecureDesktop, ConsentPromptBehaviorAdmin) | ConvertTo-Json -Compress

try {
    New-Item -ItemType Directory -Path $temp | Out-Null
    Expand-Archive -LiteralPath $Archive -DestinationPath $kit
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
        if ($_.Exception.Message -ne 'The publisher certificate does not match for Sandwich.exe.') {
            throw
        }
        $rejected = $true
    }
    if (!$rejected -or (Test-Path -LiteralPath $destination) -or
        (Get-ChildItem -LiteralPath $env:ProgramFiles -Filter '.Sandwich-console-*')) {
        throw 'An incorrect publisher was not rejected and rolled back.'
    }
    Write-Output 'Valid signatures with an incorrect publisher pin were rejected and staging was removed.'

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
    Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.IO;
using System.Runtime.InteropServices;
using System.Threading;
using Microsoft.Win32.SafeHandles;

public static class ConsolePipeProbe
{
    [DllImport("sfc.dll", CharSet = CharSet.Unicode)]
    [return: MarshalAs(UnmanagedType.Bool)]
    public static extern bool SfcIsFileProtected(IntPtr reserved, string name);

    [DllImport("kernel32.dll")]
    public static extern uint WTSGetActiveConsoleSessionId();

    [DllImport("wtsapi32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    [return: MarshalAs(UnmanagedType.Bool)]
    private static extern bool WTSQuerySessionInformationW(IntPtr server, uint session,
        int infoClass, out IntPtr buffer, out uint bytes);

    [DllImport("wtsapi32.dll")]
    private static extern void WTSFreeMemory(IntPtr buffer);

    public static string CheckAttachedLogon(uint session)
    {
        const int sessionInfoEx = 25;
        const int dataOffset = 8;
        const int logonTime = dataOffset + 160;
        IntPtr buffer;
        uint bytes;
        if (!WTSQuerySessionInformationW(IntPtr.Zero, session, sessionInfoEx, out buffer, out bytes))
            throw new Win32Exception(Marshal.GetLastWin32Error());

        try
        {
            if (bytes < logonTime + 8 || Marshal.ReadInt32(buffer) != 1 ||
                unchecked((uint)Marshal.ReadInt32(buffer, dataOffset)) != session ||
                Marshal.ReadInt32(buffer, dataOffset + 4) != 0 ||
                Marshal.ReadInt64(buffer, logonTime) <= 0)
                throw new InvalidOperationException("Unexpected attached-console logon information.");

            int flags = Marshal.ReadInt32(buffer, dataOffset + 8);
            if (flags != 0 && flags != 1)
                throw new InvalidOperationException("Windows did not report a known console lock state.");

            return flags == 1 ? "unlocked" : "locked";
        }
        finally
        {
            WTSFreeMemory(buffer);
        }
    }

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    private static extern SafeFileHandle CreateFileW(string name, uint access, uint share,
        IntPtr attributes, uint disposition, uint flags, IntPtr template);

    public static string ReadUnapproved(string name)
    {
        const uint readDataAndSynchronize = 0x00100001;
        const uint openExisting = 3;
        const uint overlappedAndIdentification = 0x40110000;
        using (SafeFileHandle handle = CreateFileW(name, readDataAndSynchronize, 0,
            IntPtr.Zero, openExisting, overlappedAndIdentification, IntPtr.Zero))
        {
            if (handle.IsInvalid)
            {
                int error = Marshal.GetLastWin32Error();
                if (error == 5)
                    return "access denied before opening";

                throw new Win32Exception(error);
            }

            using (var stream = new FileStream(handle, FileAccess.Read, 1, true))
            using (var limit = new CancellationTokenSource(TimeSpan.FromSeconds(3)))
            {
                int received;
                try
                {
                    received = stream.ReadAsync(new byte[1], 0, 1, limit.Token).GetAwaiter().GetResult();
                }
                catch (IOException error) when (
                    (error.HResult & 0xffff) == 109 ||
                    (error.HResult & 0xffff) == 232 ||
                    (error.HResult & 0xffff) == 233)
                {
                    return "connection closed without receiving data";
                }

                if (received != 0)
                    throw new InvalidOperationException("Recovery data was exposed to an unapproved process.");

                return "end of stream without receiving data";
            }
        }
    }
}
'@

    $consentImage = Join-Path ([Environment]::SystemDirectory) 'consent.exe'
    if (!(Test-Path -LiteralPath $consentImage -PathType Leaf) -or
        ![ConsolePipeProbe]::SfcIsFileProtected([IntPtr]::Zero, $consentImage)) {
        throw 'Windows did not report the UAC executable as a protected system file.'
    }
    Write-Output 'System32 consent.exe is protected by Windows.'
    $consoleSession = [ConsolePipeProbe]::WTSGetActiveConsoleSessionId()
    $probeSession = (Get-Process -Id $PID).SessionId
    Write-Output ("Console session: {0}; probe process session: {1}" -f $consoleSession, $probeSession)
    if ($consoleSession -ne [uint32]::MaxValue -and $consoleSession -eq $probeSession) {
        $consoleLock = [ConsolePipeProbe]::CheckAttachedLogon($consoleSession)
        Write-Output "WTSInfoEx confirmed the same active console logon; state: $consoleLock"
    } else {
        Write-Output 'The runner has no matching attached console for this WTSInfoEx probe.'
    }

    foreach ($pipe in 'sandwich-signin-receiver', 'sandwich-consent-receiver') {
        $result = [ConsolePipeProbe]::ReadUnapproved("\\.\pipe\$pipe")
        Write-Output ("Unapproved process on {0}: {1}" -f $pipe, $result)
    }
    if ((Get-Service -Name $serviceName).Status -ne 'Running') {
        throw 'Supervisor stopped after rejecting the test process.'
    }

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

$uacAfter = (Get-ItemProperty -LiteralPath $publisherPolicyPath | Select-Object EnableLUA, PromptOnSecureDesktop, ConsentPromptBehaviorAdmin) | ConvertTo-Json -Compress
if ($uacBefore -cne $uacAfter) {
    throw 'UAC settings changed during installation or cleanup.'
}
Write-Output "UAC settings unchanged: $uacAfter"
