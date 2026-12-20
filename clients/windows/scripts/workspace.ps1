function New-CaolisBuildWorkspace {
    $client = Split-Path -Parent $PSScriptRoot
    $repo = [IO.Path]::GetFullPath((Join-Path $client '..\..'))
    $tempRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\', '/')
    $stage = [IO.Path]::GetFullPath((Join-Path $tempRoot ('caolis-build-' + [Guid]::NewGuid().ToString('N'))))
    if ([IO.Path]::GetDirectoryName($stage) -ne $tempRoot) { throw 'Invalid build directory.' }
    New-Item -ItemType Directory -Path $stage | Out-Null
    try {
        foreach ($name in @('go.mod', 'go.sum', 'main_windows.go', 'internal')) {
            Copy-Item -LiteralPath (Join-Path $client $name) -Destination $stage -Recurse
        }
        Push-Location $stage
        try {
            & go mod edit "-replace=github.com/nanodevmc/caolis=$repo"
            if ($LASTEXITCODE -ne 0) { throw 'Module setup failed.' }
        } finally { Pop-Location }
        $resource = Join-Path $stage 'internal\app\ui\resource_windows_amd64.syso'
        & (Join-Path $PSScriptRoot 'prepare-resources.ps1') -OutputPath $resource -WorkDirectory (Join-Path $stage 'resources')
        return $stage
    } catch {
        Remove-CaolisBuildWorkspace $stage
        throw
    }
}
function Remove-CaolisBuildWorkspace([string]$Path) {
    $tempRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\', '/')
    $resolved = [IO.Path]::GetFullPath($Path)
    if ([IO.Path]::GetDirectoryName($resolved) -ne $tempRoot -or [IO.Path]::GetFileName($resolved) -notmatch '^caolis-build-[0-9a-f]{32}$') {
        throw 'Invalid build directory.'
    }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}
function Use-CaolisCompiler {
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue) -and (Test-Path 'C:\msys64\ucrt64\bin\gcc.exe')) {
        $env:Path = "C:\msys64\ucrt64\bin;$env:Path"
    }
    if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) { throw 'GCC is required for CGO.' }
}
