param([switch]$KeepRunning,[switch]$Recover,[switch]$RestartCoordinator)
$ErrorActionPreference = "Stop"
Push-Location "$PSScriptRoot/.."
$children = @()
$oldPath = $env:PATH
$oldApi = $env:CF_API_TOKEN
$oldWorker = $env:CF_WORKER_TOKEN
$oldDb = $env:CF_DB
if (!$env:CF_API_TOKEN) { $env:CF_API_TOKEN = [guid]::NewGuid().ToString("N") }
if (!$env:CF_WORKER_TOKEN) { $env:CF_WORKER_TOKEN = [guid]::NewGuid().ToString("N") }
$headers = @{ Authorization = "Bearer $env:CF_API_TOKEN" }
if (!$env:CF_DB) { $env:CF_DB = "bin/demo.db" }
try {
    if (Test-Path ".tools/go/bin/go.exe") { $env:PATH = "$PWD\.tools\go\bin;$env:PATH" }
    $options = @{}
    $suffix = ""
    if ($env:OS -eq "Windows_NT") {
        $options.WindowStyle = "Hidden"
        $suffix = ".exe"
    }
    New-Item -ItemType Directory -Force bin | Out-Null
    go build -o bin/ ./cmd/...
    if ($LASTEXITCODE) { throw "Build failed" }
    $api = "http://127.0.0.1:50880"
    foreach ($name in "coordinator","worker","worker","worker") {
        $children += Start-Process "$PWD/bin/$name$suffix" @options -PassThru
    }
    $until = (Get-Date).AddSeconds(15)
    do {
        Start-Sleep -Milliseconds 200
        foreach ($child in $children) { if ($child.HasExited) { throw "Process exited. Check ports 50551 and 50880." } }
        try { $nodes = Invoke-RestMethod -Headers $headers "$api/workers" -TimeoutSec 2 } catch { $nodes = @() }
    } until ($nodes.Count -eq 3 -or (Get-Date) -gt $until)
    $expected = $children[1..3].Id
    if ($nodes.Count -ne 3 -or (Compare-Object $expected $nodes.PID)) { throw "Worker registration mismatch" }
    if ($Recover) { . "$PSScriptRoot/experiment.ps1"; return }
    $result = Invoke-RestMethod -Headers $headers -Method Post "$api/squares?n=2000000&parts=3"
    if (!$result.Verified -or $result.Sum -ne 2666668666667000000L -or (Compare-Object $expected $result.Parts.PID)) { throw "Verification failed" }
    $result | ConvertTo-Json -Depth 4
    if ($KeepRunning) { Read-Host "Press Enter to stop the cluster" }
} finally {
    foreach ($child in $children) { if (!$child.HasExited) { $child.Kill(); $child.WaitForExit() } }
    $env:CF_API_TOKEN = $oldApi
    $env:CF_WORKER_TOKEN = $oldWorker
    $env:CF_DB = $oldDb
    $env:PATH = $oldPath
    Pop-Location
}
