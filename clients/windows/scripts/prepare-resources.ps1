$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'version.ps1')
$version = Get-CaolisReleaseVersion
$quad = "$version.0"
$commas = $quad.Replace('.', ',')
$client = Split-Path -Parent $PSScriptRoot
$work = Join-Path $client 'build\resources'
New-Item -ItemType Directory -Force -Path $work | Out-Null
$utf8 = New-Object System.Text.UTF8Encoding($false)
foreach ($name in @('app.manifest', 'app.rc')) {
    $content = [IO.File]::ReadAllText((Join-Path (Join-Path $client 'resources') $name))
    $content = $content.Replace('@APP_VERSION_QUAD@', $quad).Replace('@APP_VERSION_COMMAS@', $commas).Replace('@APP_VERSION@', $version)
    [IO.File]::WriteAllText((Join-Path $work $name), $content, $utf8)
}
Copy-Item -LiteralPath (Join-Path $client 'internal\app\assets\caolis.ico') -Destination (Join-Path $work 'caolis.ico') -Force
$windres = Get-Command windres.exe -ErrorAction Stop
Push-Location $work
try {
    & $windres.Source -i app.rc -o resource.syso -O coff
    if ($LASTEXITCODE -ne 0) { throw 'Resource compilation failed.' }
    Copy-Item -LiteralPath 'resource.syso' -Destination (Join-Path $client 'internal\app\resource_windows_amd64.syso') -Force
} finally { Pop-Location }
