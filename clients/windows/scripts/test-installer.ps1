param([string]$BinaryPath = 'build/Caolis.exe')

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'version.ps1')
$version = Get-CaolisReleaseVersion
$clientRoot = Split-Path -Parent $PSScriptRoot
$binary = if ([System.IO.Path]::IsPathRooted($BinaryPath)) { $BinaryPath } else { Join-Path $clientRoot $BinaryPath }
$binary = [System.IO.Path]::GetFullPath($binary)
if (-not (Test-Path -LiteralPath $binary -PathType Leaf)) { throw "Executable not found: $binary" }
$compiler = Get-Command makensis.exe -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty Source
if (-not $compiler) {
    $compiler = Join-Path ([System.Environment]::GetEnvironmentVariable('ProgramFiles(x86)')) 'NSIS\makensis.exe'
}
if (-not (Test-Path -LiteralPath $compiler -PathType Leaf)) { throw 'NSIS 3 is required.' }

$temp = [System.IO.Path]::GetFullPath([System.IO.Path]::GetTempPath()).TrimEnd('\')
$id = [Guid]::NewGuid().ToString('N')
$qa = [System.IO.Path]::GetFullPath((Join-Path $temp "caolis-installer-qa-$id"))
$key = "Software\CaolisInstallerQA_$id"
function Assert-TestDirectory {
    if ([System.IO.Path]::GetDirectoryName($qa) -ne $temp -or
        [System.IO.Path]::GetFileName($qa) -notmatch '^caolis-installer-qa-[a-f0-9]{32}$') {
        throw 'Unexpected installer test directory.'
    }
}
function Invoke-TestProgram([string]$Path, [string]$Arguments) {
    $process = Start-Process -FilePath $Path -ArgumentList $Arguments -WindowStyle Hidden -PassThru
    try {
        if (-not $process.WaitForExit(120000)) {
            $process.Kill()
            throw "Installer test timed out: $Path"
        }
        if ($process.ExitCode -ne 0) { throw "Installer test failed with exit code $($process.ExitCode)." }
    } finally { $process.Dispose() }
}

Assert-TestDirectory
New-Item -ItemType Directory -Path $qa | Out-Null
try {
    $setup = Join-Path $qa 'Caolis-QA.exe'
    $script = Join-Path $clientRoot 'installer\Caolis.nsi'
    & $compiler "/DBINARY=$binary" "/DOUTPUT=$setup" "/DAPP_VERSION=$version" "/DAPP_VERSION_QUAD=$version.0" "/DQA_ROOT=$qa" "/DQA_KEY=$key" $script
    if ($LASTEXITCODE -ne 0) { throw 'Test installer compilation failed.' }

    Invoke-TestProgram $setup '/S'
    $app = Join-Path $qa 'app'
    $installed = Join-Path $app 'Caolis.exe'
    $desktopLink = Join-Path $qa 'desktop\Caolis.lnk'
    $menuLink = Join-Path $qa 'start-menu\Caolis.lnk'
    $uninstaller = Join-Path $app 'Uninstall.exe'
    foreach ($path in @($installed, $desktopLink, $menuLink, $uninstaller)) {
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "Missing installed file: $path" }
    }
    if ((Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash -ne
        (Get-FileHash -LiteralPath $installed -Algorithm SHA256).Hash) { throw 'Installed executable hash differs.' }
    $shell = New-Object -ComObject WScript.Shell
    try {
        foreach ($link in @($desktopLink, $menuLink)) {
            $shortcut = $shell.CreateShortcut($link)
            try {
                if ($shortcut.TargetPath -ne $installed) { throw "Incorrect shortcut target: $link" }
            } finally { [void][System.Runtime.InteropServices.Marshal]::ReleaseComObject($shortcut) }
        }
    } finally { [void][System.Runtime.InteropServices.Marshal]::ReleaseComObject($shell) }
    $registry = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($key)
    if (-not $registry) { throw 'Uninstall registration is missing.' }
    try {
        if ($registry.GetValue('InstallLocation') -ne $app) { throw 'Incorrect install location.' }
    } finally { $registry.Dispose() }

    $sentinel = Join-Path $app 'preserve.txt'
    [System.IO.File]::WriteAllText($sentinel, 'preserve')
    Invoke-TestProgram $setup '/S'
    if (-not (Test-Path -LiteralPath $sentinel -PathType Leaf)) { throw 'Upgrade removed unrelated data.' }
    Invoke-TestProgram $uninstaller "/S _?=$app"
    foreach ($path in @($installed, $desktopLink, $menuLink)) {
        if (Test-Path -LiteralPath $path) { throw "Uninstall left a file: $path" }
    }
    if (-not (Test-Path -LiteralPath $sentinel -PathType Leaf)) { throw 'Uninstall removed unrelated data.' }
    $registry = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($key)
    if ($registry) { $registry.Dispose(); throw 'Uninstall registration was not removed.' }
    Write-Output 'Installer install, shortcuts, registry and uninstall tests passed.'
} finally {
    [Microsoft.Win32.Registry]::CurrentUser.DeleteSubKeyTree($key, $false)
    Assert-TestDirectory
    if ([System.IO.Directory]::Exists($qa)) { [System.IO.Directory]::Delete($qa, $true) }
}
