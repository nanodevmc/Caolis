$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue) -and (Test-Path 'C:\msys64\ucrt64\bin\gcc.exe')) {
        $env:Path = "C:\msys64\ucrt64\bin;$env:Path"
    }
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
        throw 'GCC is required for CGO.'
    }
    go test -mod=mod -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw 'Tests failed.' }
    go vet -mod=mod ./...
    if ($LASTEXITCODE -ne 0) { throw 'Go vet failed.' }
} finally {
    Pop-Location
}
