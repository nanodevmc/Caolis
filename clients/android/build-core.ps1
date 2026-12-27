$ErrorActionPreference = "Stop"

$androidRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Split-Path -Parent (Split-Path -Parent $androidRoot)
$propertiesPath = Join-Path $androidRoot "local.properties"
$sdkLine = Get-Content -LiteralPath $propertiesPath | Where-Object { $_ -match '^sdk\.dir=' } | Select-Object -First 1
if (-not $sdkLine) { throw "sdk.dir is missing from clients/android/local.properties" }
$sdkPath = ($sdkLine -replace '^sdk\.dir=', '').Replace('\:', ':').Replace('/', '\')
$env:ANDROID_HOME = $sdkPath
$env:ANDROID_SDK_ROOT = $sdkPath
$env:ANDROID_NDK_HOME = Join-Path $sdkPath "ndk\27.2.12479018"
if (-not (Test-Path -LiteralPath $env:ANDROID_NDK_HOME)) {
    throw "Android NDK 27.2.12479018 is required. Install it with sdkmanager --install 'ndk;27.2.12479018'."
}

$outputDirectory = Join-Path $androidRoot "app\libs"
New-Item -ItemType Directory -Force -Path $outputDirectory | Out-Null
$outputPath = Join-Path $outputDirectory "caolis-core.aar"
Push-Location $repoRoot
try {
    # Android devices can use 16 KiB memory pages.
    go tool gomobile bind -target android -androidapi 26 -javapkg com.caolis -ldflags "-s -w -extldflags=-Wl,-z,max-page-size=16384" -o $outputPath ./bindings/android
    if ($LASTEXITCODE -ne 0) { throw "gomobile failed with exit code $LASTEXITCODE" }
    $previousAar = $env:CAOLIS_ANDROID_AAR
    try {
        $env:CAOLIS_ANDROID_AAR = $outputPath
        go test ./bindings/android -run '^TestAndroidAARPageAlignment$' -count=1
        if ($LASTEXITCODE -ne 0) { throw "Android AAR alignment validation failed" }
    } finally {
        $env:CAOLIS_ANDROID_AAR = $previousAar
    }
} finally {
    Pop-Location
}
Write-Host "Built shared Android core: $outputPath"
