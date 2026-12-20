$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'workspace.ps1')
Use-CaolisCompiler
$stage = New-CaolisBuildWorkspace
try {
    Push-Location $stage
    try {
        & go test -mod=mod -count=1 ./...
        if ($LASTEXITCODE -ne 0) { throw 'Tests failed.' }
        & go vet -mod=mod ./...
        if ($LASTEXITCODE -ne 0) { throw 'Go vet failed.' }
    } finally { Pop-Location }
} finally { Remove-CaolisBuildWorkspace $stage }
