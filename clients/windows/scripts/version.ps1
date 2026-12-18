function Get-CaolisReleaseVersion {
    $root = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
    $version = (Get-Content -LiteralPath (Join-Path $root 'version.txt') -Raw -Encoding UTF8).Trim()
    if ($version -notmatch '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$') {
        throw 'version.txt must contain a three-part numeric version.'
    }
    $parts = $version.Split('.') | ForEach-Object { [long]$_ }
    if ($parts[0] -gt 2099 -or $parts[1] -gt 999 -or $parts[2] -gt 999) { throw 'Version is out of range.' }
    return $version
}
