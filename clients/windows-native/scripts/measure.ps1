param(
    [ValidateRange(3, 300)][int]$Seconds = 15,
    [string]$ProcessName = 'Caolis-Native',
    [string]$OutputPath = ''
)
$ErrorActionPreference = 'Stop'
$matches = @(Get-Process -Name $ProcessName -ErrorAction SilentlyContinue)
if ($matches.Count -ne 1) { throw "Expected one running $ProcessName process, found $($matches.Count)." }
$process = $matches[0]
$logical = [Environment]::ProcessorCount
$watch = [Diagnostics.Stopwatch]::StartNew()
$previousTime = 0.0
$previousCpu = $process.TotalProcessorTime.TotalSeconds
$samples = @()
for ($i = 0; $i -lt $Seconds; $i++) {
    Start-Sleep -Seconds 1
    $process.Refresh()
    if ($process.HasExited) { throw 'Process exited during measurement.' }
    $time = $watch.Elapsed.TotalSeconds
    $cpu = $process.TotalProcessorTime.TotalSeconds
    $samples += [pscustomobject]@{
        CpuCorePercent = 100 * ($cpu - $previousCpu) / ($time - $previousTime)
        WorkingMiB = $process.WorkingSet64 / 1MB
        PrivateMiB = $process.PrivateMemorySize64 / 1MB
        Threads = $process.Threads.Count
        Handles = $process.HandleCount
    }
    $previousCpu = $cpu
    $previousTime = $time
}
$average = ($samples | Measure-Object CpuCorePercent -Average).Average
$peak = ($samples | Measure-Object CpuCorePercent -Maximum).Maximum
$working = ($samples | Measure-Object WorkingMiB -Average).Average
$private = ($samples | Measure-Object PrivateMiB -Average).Average
$report = @"
# Caolis process performance

- Measured at $([DateTimeOffset]::Now.ToString('yyyy-MM-dd HH:mm:ss zzz'))
- Process: $ProcessName (PID $($process.Id))
- Duration: $([math]::Round($watch.Elapsed.TotalSeconds, 1)) s, $($samples.Count) samples
- Logical processors: $logical
- CPU, average: $([math]::Round($average, 2))% of one logical core ($([math]::Round($average / $logical, 2))% of machine)
- CPU, peak one-second sample: $([math]::Round($peak, 2))% of one logical core
- Working set, average: $([math]::Round($working, 1)) MiB
- Private memory, average: $([math]::Round($private, 1)) MiB
- Threads, peak: $(($samples | Measure-Object Threads -Maximum).Maximum)
- Handles, peak: $(($samples | Measure-Object Handles -Maximum).Maximum)

This is a process-level observation of the running client. It does not measure
audio underruns, frame times, or WebView subprocesses.
"@
$report
if ($OutputPath) {
    $full = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputPath)
    [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($full)) | Out-Null
    [IO.File]::WriteAllText($full, $report, (New-Object Text.UTF8Encoding($false)))
}
