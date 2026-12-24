# Supplemental sample for the Windows study binary. Run with an idle cluster.
$ErrorActionPreference = 'Stop'
Push-Location "$PSScriptRoot/.."
try {
    $exe = (Resolve-Path bin/study.exe).Path
    $worker = (Resolve-Path bin/worker.exe).Path
    $study = Start-Process -FilePath $exe -ArgumentList '-workers 4 -profiles varied -cases large -reps 8' -WindowStyle Hidden -PassThru -RedirectStandardOutput bin/resource-study.json -RedirectStandardError bin/resource-study.log
    do {
        Start-Sleep -Milliseconds 100
        $pool = @(Get-CimInstance Win32_Process -Filter "ParentProcessId=$($study.Id)" | Where-Object ExecutablePath -EQ $worker)
    } until ($pool.Count -eq 4 -or $study.HasExited)
    if ($pool.Count -ne 4) { throw 'Worker pool unavailable' }
    $group = @(Get-Process -Id $pool.ProcessId) + @($study)
    $cpu = ($group | Measure-Object CPU -Sum).Sum
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $sample = @()
    for ($i=0; $i -lt 10; $i++) {
        Start-Sleep -Milliseconds 100
        foreach ($p in $group) {
            $p.Refresh()
            if ($p.HasExited) { throw 'Sample ended after worker exit' }
        }
        $sample += ($group | Measure-Object WorkingSet64 -Sum).Sum
    }
    $seconds = $clock.Elapsed.TotalSeconds
    $delta = ($group | Measure-Object CPU -Sum).Sum - $cpu
    $study.WaitForExit()
    if ($study.ExitCode) { throw 'Study failed' }
    [pscustomobject]@{Seconds=$seconds; CPUSeconds=$delta; LogicalCores=$delta/$seconds; MaxSampledWorkingSetMiB=($sample | Measure-Object -Maximum).Maximum / 1MB}
} finally { Pop-Location }
