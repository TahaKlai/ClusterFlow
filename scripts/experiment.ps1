$baseline = (Invoke-RestMethod "$api/jobs").Rejected
$id = (Invoke-RestMethod -Method Post "$api/jobs?n=2000000&parts=1").ID
function Read-Experiment {
    (Invoke-RestMethod "$api/jobs").Jobs | Where-Object ID -EQ $id
}
$until = (Get-Date).AddSeconds(45)
do {
    $job = Read-Experiment
    if ((Get-Date) -gt $until -or $job.Verified) { throw "Missed execution window" }
    Start-Sleep -Milliseconds 10
} until ($job.Parts[0].Started)
$victim = $children[1..3] | Where-Object Id -EQ $job.Parts[0].PID
if (!$victim -or $victim.HasExited) { throw "No matching child process" }
Write-Host "Stopping active worker $($victim.Id) after first computation pass"
$timer = [Diagnostics.Stopwatch]::StartNew()
$victim.Kill()
$victim.WaitForExit()
do {
    Start-Sleep -Milliseconds 20
    $job = Read-Experiment
    if ((Get-Date) -gt $until) { throw "Recovery timed out" }
} until ($job.Verified)
$timer.Stop()
$job.History | Format-Table Event,Worker,Attempt,At
if ($job.History.Event -notcontains 'heartbeat_expired' -or $job.Parts[0].PID -eq $victim.Id -or $job.Parts[0].Attempt -ne 2) { throw "Missing heartbeat recovery" }
if ((Invoke-RestMethod "$api/jobs").Rejected -le $baseline -or @($job.History | Where-Object Event -EQ 'accepted').Count -ne 1) { throw "Duplicate check failed" }
[long]$reference = 0
for ([long]$i=1; $i -le 2000000; $i++) { $reference += $i * $i }
if ($reference -ne $job.Sum) { throw "Sequential mismatch" }
Write-Host "Verified $reference on PID $($job.Parts[0].PID). Duplicate rejected. Kill to observed completion $($timer.ElapsedMilliseconds) ms."
