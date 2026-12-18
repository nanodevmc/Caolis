param(
    [string]$BinaryPath = 'build/Caolis.exe',
    [string]$OutputPath = 'build/Caolis-Setup.exe'
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'version.ps1')
$version = Get-CaolisReleaseVersion
$clientRoot = Split-Path -Parent $PSScriptRoot

function Get-ClientPath([string]$Path) {
    if ([System.IO.Path]::IsPathRooted($Path)) { return [System.IO.Path]::GetFullPath($Path) }
    return [System.IO.Path]::GetFullPath((Join-Path $clientRoot $Path))
}

$binary = Get-ClientPath $BinaryPath
$output = Get-ClientPath $OutputPath
if (-not (Test-Path -LiteralPath $binary -PathType Leaf)) { throw "Executable not found: $binary" }
$compiler = Get-Command makensis.exe -ErrorAction SilentlyContinue | Select-Object -First 1 -ExpandProperty Source
if (-not $compiler) {
    $programFiles = [System.Environment]::GetEnvironmentVariable('ProgramFiles(x86)')
    $compiler = Join-Path $programFiles 'NSIS\makensis.exe'
}
if (-not (Test-Path -LiteralPath $compiler -PathType Leaf)) { throw 'NSIS 3 is required to build the installer.' }
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $output) | Out-Null
$script = Join-Path $clientRoot 'installer\Caolis.nsi'
& $compiler "/DBINARY=$binary" "/DOUTPUT=$output" "/DAPP_VERSION=$version" "/DAPP_VERSION_QUAD=$version.0" $script
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Output "Installer built: $output"
