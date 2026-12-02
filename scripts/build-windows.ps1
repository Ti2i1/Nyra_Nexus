[CmdletBinding()]
param([string]$Go = 'go')

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Push-Location $root
try {
    if ((git branch --show-current) -ne 'development') { throw 'Use the local development branch.' }
    if (git status --porcelain) { throw 'Commit the candidate before recording its build provenance.' }
    $revision = git rev-parse HEAD
    Push-Location desktop/frontend
    try {
        npm.cmd ci --no-fund --no-audit
        if ($LASTEXITCODE) { throw 'Frontend dependency installation failed.' }
        npm.cmd run check
        if ($LASTEXITCODE) { throw 'Frontend check failed.' }
        npm.cmd run build
        if ($LASTEXITCODE) { throw 'Frontend build failed.' }
    } finally { Pop-Location }

    $destination = Join-Path $root 'releases/windows'
    $candidate = Join-Path $destination ('candidate-' + [guid]::NewGuid() + '.exe')
    Push-Location desktop
    try {
        & $Go test -count=1 -tags production ./...
        if ($LASTEXITCODE) { throw 'Go tests failed.' }
        & $Go build -trimpath -tags production -ldflags '-H windowsgui' -o $candidate .
        if ($LASTEXITCODE) { throw 'Windows build failed.' }
    } finally { Pop-Location }
    & (Join-Path $PSScriptRoot 'test-windows-launch.ps1') -Executable $candidate
    if ((git rev-parse HEAD) -ne $revision -or (git status --porcelain)) { throw 'Candidate changed during build.' }
    $hash = (Get-FileHash $candidate).Hash.ToLowerInvariant()
    $binary = Join-Path $destination 'Nyra_Nexus.exe'
    [IO.File]::Move($candidate, $binary, $true)
    [ordered]@{
        version = "1.0.0-dev.$($revision.Substring(0,7))"
        commit = $revision
        sha256 = $hash
        platform = 'Windows amd64 with WebView2'
        capabilities = @('Project creation and registry', 'Authenticated local and approved remote provider profiles', 'Session-only credentials', 'Direct local chat', 'Two to eight configurable agents, sequential text collaboration', 'Agent consoles and actual handoff graph', 'Run history and unverified source proposal ZIP export', 'Host CPU/RAM and optional NVIDIA telemetry', 'SQLite migration and backup')
        tests = @('svelte-check', 'vite build', 'window launch and duplicate-instance smoke', 'go test -count=1 -tags production ./...')
        limitations = @('Native shell/candidate execution and independent verification unavailable', 'Live provider and UI workflow pending operator test', 'Local team streaming only when endpoint supports SSE', 'No persistent direct chat history or full cost accounting', 'Credentials must be re-entered after core restart', 'Linux release packages pending')
    } | ConvertTo-Json | Set-Content -Encoding utf8 -LiteralPath (Join-Path $destination 'build.json')
    Write-Output "$binary  $hash"
} finally { Pop-Location }
