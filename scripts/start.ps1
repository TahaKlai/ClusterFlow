$ErrorActionPreference = 'Stop'
Push-Location "$PSScriptRoot/.."
$oldPath = $env:PATH
try {
    if (Test-Path .tools/go/bin/go.exe) { $env:PATH = "$PWD\.tools\go\bin;$env:PATH" }
    New-Item -ItemType Directory -Force bin | Out-Null
    if (!(Test-Path frontend/node_modules/.bin/vite.cmd)) {
        npm --prefix frontend ci --no-audit --no-fund
        if ($LASTEXITCODE) { throw 'Frontend installation failed' }
    }
    npm --prefix frontend run build
    if ($LASTEXITCODE) { throw 'Dashboard build failed' }
    go build -o bin/ ./cmd/...
    if ($LASTEXITCODE) { throw 'Go build failed' }
    node scripts/cluster.mjs
    if ($LASTEXITCODE) { throw 'Cluster stopped unexpectedly' }
} finally {
    $env:PATH = $oldPath
    Pop-Location
}
