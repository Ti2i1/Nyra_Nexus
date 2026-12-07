[CmdletBinding()]
param([string]$Go = 'go', [string]$SigningThumbprint = $env:NYRA_SIGNING_THUMBPRINT, [string]$SignTool = $env:NYRA_SIGNTOOL, [string]$TimestampUrl = $env:NYRA_TIMESTAMP_URL)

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
        npm.cmd run test:settings
        if ($LASTEXITCODE) { throw 'Settings tests failed.' }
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
    # Load PE resources as data, never execute the candidate for this check.
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class NyraIconResource {
    [DllImport("kernel32.dll", CharSet=CharSet.Unicode, ExactSpelling=true, SetLastError=true)]
    static extern IntPtr LoadLibraryExW(string file, IntPtr reserved, uint flags);
    [DllImport("kernel32.dll", CharSet=CharSet.Unicode, ExactSpelling=true, SetLastError=true)]
    static extern IntPtr FindResourceW(IntPtr module, IntPtr name, IntPtr type);
    [DllImport("kernel32.dll")] static extern bool FreeLibrary(IntPtr module);
    public static bool HasIcon(string file) {
        IntPtr h=LoadLibraryExW(file,IntPtr.Zero,2|32);
        if(h==IntPtr.Zero) return false;
        try { return FindResourceW(h,new IntPtr(3),new IntPtr(14))!=IntPtr.Zero && FindResourceW(h,new IntPtr(1),new IntPtr(3))!=IntPtr.Zero; }
        finally { FreeLibrary(h); }
    }
}
'@
    if (-not [NyraIconResource]::HasIcon($candidate)) { throw 'Nyra icon group or image resource is missing.' }
    if ($SigningThumbprint) {
        $thumb = $SigningThumbprint -replace '\s',''
        if ($thumb -notmatch '^[0-9A-Fa-f]{40}$') { throw 'Invalid certificate thumbprint.' }
        if (-not $SignTool) { $SignTool = 'signtool.exe' }
        if (-not (Get-Command $SignTool -ErrorAction SilentlyContinue)) { throw 'Signing requested, but Windows SDK SignTool was not found. Set NYRA_SIGNTOOL to its absolute path.' }
        if (-not $TimestampUrl -or $TimestampUrl -notmatch '^https://') { throw 'Signing requires an explicitly configured HTTPS RFC 3161 timestamp URL (NYRA_TIMESTAMP_URL).' }
        & $SignTool sign /sha1 $thumb /fd SHA256 /tr $TimestampUrl /td SHA256 $candidate
        if ($LASTEXITCODE -ne 0) { throw 'Authenticode signing failed.' }
        & $SignTool verify /pa /v $candidate
        if ($LASTEXITCODE -ne 0) { throw 'Authenticode verification failed.' }
    }
    $signature = Get-AuthenticodeSignature -LiteralPath $candidate
    if ($SigningThumbprint -and $signature.Status -ne 'Valid') { throw 'Requested signature is not trusted on this machine.' }
    if (-not $SigningThumbprint) { Write-Warning 'Unsigned development build. To sign, configure a trusted code-signing certificate and the NYRA_SIGNING_* options.' }
    & (Join-Path $PSScriptRoot 'test-windows-launch.ps1') -Executable $candidate
    if ((git rev-parse HEAD) -ne $revision -or (git status --porcelain)) { throw 'Candidate changed during build.' }
    $hash = (Get-FileHash $candidate).Hash.ToLowerInvariant()
    $binary = Join-Path $destination 'Nyra_Nexus.exe'
    [IO.File]::Move($candidate, $binary, $true)
    [ordered]@{
        version = "1.0.0-dev.$($revision.Substring(0,7))"
        commit = $revision
        sha256 = $hash
        signatureStatus = [string]$signature.Status
        signerThumbprint = if ($signature.SignerCertificate) { $signature.SignerCertificate.Thumbprint } else { $null }
        icon = 'Embedded Windows amd64 multi-resolution resource'
        platform = 'Windows amd64 with WebView2'
        capabilities = @('Project creation and registry', 'Authenticated local and approved remote provider profiles', 'Optional DPAPI-protected Windows credentials', 'Streaming local chat and request diagnostics', 'Folder projects without Git', 'Bounded local retries and configurable inference options', 'Experimental Codex CLI mentor adapter', 'One to eight configurable agents, multiple leads and adaptive scheduling', 'Optional persistent dependency task engine, direct peer messages and runtime worker lifecycle', 'Local Auto/Custom settings and Arctic Bloom appearance', 'Source-grounded candidate changes, static checks and checkpoint resume', 'Agent consoles and actual handoff graph', 'Opt-in snapshot list_files/read_file/search_files/read_lines tools', 'Optional continuation after retryable worker failure', 'Request-correlated metadata-only Debug center and export', 'Run history and unverified source proposal ZIP export', 'Host CPU/RAM and optional NVIDIA telemetry', 'SQLite migration and backup')
        tests = @('settings preference tests', 'svelte-check', 'vite build', 'embedded icon resource validation', 'window launch and duplicate-instance smoke', 'go test -count=1 -tags production ./...')
        limitations = @('Native shell/candidate execution and independent runtime verification unavailable; tools operate on operator-approved text snapshots and separate candidates', 'Live provider and UI workflow pending operator test', 'Local team streaming only when endpoint supports SSE', 'No persistent direct chat history or full cost accounting', 'Codex CLI and DPAPI require live Windows verification; CLI quota not governed by HTTP token cap', 'Linux credentials session-only; external API cost ledger incomplete', 'Linux release packages pending')
    } | ConvertTo-Json | Set-Content -Encoding utf8 -LiteralPath (Join-Path $destination 'build.json')
    Write-Output "$binary  $hash"
} finally { Pop-Location }
