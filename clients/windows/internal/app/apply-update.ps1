param(
    [Parameter(Mandatory = $true)][string]$Installer,
    [Parameter(Mandatory = $true)][string]$ExpectedHash,
    [Parameter(Mandatory = $true)][string]$RunningExe
)

$ErrorActionPreference = 'Stop'
$updateDirectory = Split-Path -Parent $Installer
$log = Join-Path $updateDirectory 'update.log'

function Get-CaolisProcesses {
    foreach ($process in @(Get-Process -Name Caolis -ErrorAction SilentlyContinue)) {
        try {
            $path = $process.Path
            if ($path -and ($path -eq $RunningExe -or
                [System.Diagnostics.FileVersionInfo]::GetVersionInfo($path).ProductName -eq 'Caolis')) {
                $process
            }
        } catch { }
    }
}

try {
    if ($ExpectedHash -notmatch '^[a-f0-9]{64}$' -or
        (Get-FileHash -LiteralPath $Installer -Algorithm SHA256).Hash.ToLowerInvariant() -ne $ExpectedHash) {
        throw 'Installer SHA-256 verification failed.'
    }
    $processes = @(Get-CaolisProcesses)
    foreach ($process in $processes) {
        try { [void]$process.CloseMainWindow() } catch { }
    }
    $deadline = (Get-Date).AddSeconds(15)
    while (@(Get-CaolisProcesses).Count -gt 0 -and (Get-Date) -lt $deadline) {
        Start-Sleep -Milliseconds 250
    }
    foreach ($process in @(Get-CaolisProcesses)) {
        Stop-Process -Id $process.Id -Force -ErrorAction Stop
    }
    $setup = Start-Process -FilePath $Installer -ArgumentList '/S' -Wait -PassThru
    if ($setup.ExitCode -ne 0) { throw "Installer exited with code $($setup.ExitCode)." }
    $location = (Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Caolis' -ErrorAction Stop).InstallLocation
    $installedExe = Join-Path $location 'Caolis.exe'
    if (-not (Test-Path -LiteralPath $installedExe -PathType Leaf)) { throw 'Installed executable was not found.' }
    Start-Process -FilePath $installedExe
    Remove-Item -LiteralPath $Installer -Force -ErrorAction SilentlyContinue
} catch {
    $_ | Out-String | Set-Content -LiteralPath $log -Encoding UTF8
    Add-Type -AssemblyName System.Windows.Forms
    [void][System.Windows.Forms.MessageBox]::Show("Caolis update failed. See $log", 'Caolis')
    exit 1
}
