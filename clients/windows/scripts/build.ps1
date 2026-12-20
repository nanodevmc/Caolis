param([string]$OutputPath = 'build/Caolis.exe')
$ErrorActionPreference = 'Stop'
& (Join-Path $PSScriptRoot 'test.ps1')
& (Join-Path $PSScriptRoot 'build-client.ps1') -OutputPath $OutputPath
