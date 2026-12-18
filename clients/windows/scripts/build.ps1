param([string]$OutputPath = 'build/Caolis.exe')
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue) -and (Test-Path 'C:\msys64\ucrt64\bin\gcc.exe')) {
        $env:Path = "C:\msys64\ucrt64\bin;$env:Path"
    }
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
        throw 'GCC is required for CGO.'
    }
    & (Join-Path $PSScriptRoot 'prepare-resources.ps1')
    & (Join-Path $PSScriptRoot 'test.ps1')
    New-Item -ItemType Directory -Force -Path build | Out-Null
    go build -mod=mod -trimpath -ldflags '-H=windowsgui' -o $OutputPath .
    if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
} finally {
    Pop-Location
}
