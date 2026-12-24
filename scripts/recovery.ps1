param([switch]$RestartCoordinator)
$ErrorActionPreference = 'Stop'
$before = @{}
$settings = @{CF_DEMO_PASSES='1800'; CF_DEMO_REPLAY='1'; CF_EXPIRY_MS='1200'; CF_LEASE_MS='15000'; CF_HEARTBEAT_MS='200'; CF_TIMEOUT_MS='45000'; CF_RETRIES='3'; CF_BACKOFF_MS='100'}
try {
    foreach ($key in $settings.Keys) {
        $before[$key] = [Environment]::GetEnvironmentVariable($key)
        [Environment]::SetEnvironmentVariable($key,$settings[$key])
    }
    & "$PSScriptRoot/demo.ps1" -Recover -RestartCoordinator:$RestartCoordinator
} finally {
    foreach ($key in $before.Keys) { [Environment]::SetEnvironmentVariable($key,$before[$key]) }
}
