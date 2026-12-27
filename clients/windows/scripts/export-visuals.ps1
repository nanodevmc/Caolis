param([Parameter(Mandatory = $true)][string]$OutputDirectory)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'workspace.ps1')
Use-CaolisCompiler
$output = [IO.Path]::GetFullPath($OutputDirectory)
$stage = New-CaolisBuildWorkspace
try {
    $env:CAOLIS_VISUAL_QA = $output
    Push-Location $stage
    try {
        & go test -mod=mod -count=1 ./internal/app/ui -run '^TestRenderScenesOffscreen$'
        if ($LASTEXITCODE -ne 0) { throw 'Visual review export failed.' }
    } finally { Pop-Location }
} finally {
    Remove-Item Env:CAOLIS_VISUAL_QA -ErrorAction SilentlyContinue
    Remove-CaolisBuildWorkspace $stage
}
