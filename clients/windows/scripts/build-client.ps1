param([string]$OutputPath = 'build/Caolis.exe')
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'workspace.ps1')
Use-CaolisCompiler
$client = Split-Path -Parent $PSScriptRoot
if ([IO.Path]::IsPathRooted($OutputPath)) {
    $output = [IO.Path]::GetFullPath($OutputPath)
} else {
    $output = [IO.Path]::GetFullPath((Join-Path $client $OutputPath))
}
$stage = New-CaolisBuildWorkspace
try {
    Push-Location $stage
    try {
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $output) | Out-Null
        & go build -mod=mod -trimpath -ldflags '-H=windowsgui' -o $output .
        if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
    } finally { Pop-Location }
} finally { Remove-CaolisBuildWorkspace $stage }
