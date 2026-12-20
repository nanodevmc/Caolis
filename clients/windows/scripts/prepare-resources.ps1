param(
    [Parameter(Mandatory)][string]$OutputPath,
    [Parameter(Mandatory)][string]$WorkDirectory
)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'version.ps1')
$version = Get-CaolisReleaseVersion
$quad = "$version.0"
$commas = $quad.Replace('.', ',')
$client = Split-Path -Parent $PSScriptRoot
$work = [IO.Path]::GetFullPath($WorkDirectory)
New-Item -ItemType Directory -Force -Path $work | Out-Null
$utf8 = New-Object System.Text.UTF8Encoding($false)
foreach ($name in @('app.manifest', 'app.rc')) {
    $content = [IO.File]::ReadAllText((Join-Path (Join-Path $client 'resources') $name))
    $content = $content.Replace('@APP_VERSION_QUAD@', $quad).Replace('@APP_VERSION_COMMAS@', $commas).Replace('@APP_VERSION@', $version)
    [IO.File]::WriteAllText((Join-Path $work $name), $content, $utf8)
}
Copy-Item -LiteralPath (Join-Path $client 'internal\app\ui\assets\caolis.ico') -Destination (Join-Path $work 'caolis.ico') -Force
$windres = Get-Command windres.exe -ErrorAction Stop
Push-Location $work
try {
    & $windres.Source -i app.rc -o resource.syso -O coff
    if ($LASTEXITCODE -ne 0) { throw 'Resource compilation failed.' }
    Copy-Item -LiteralPath 'resource.syso' -Destination $OutputPath -Force
} finally { Pop-Location }
