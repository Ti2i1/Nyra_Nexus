[CmdletBinding()]
param([Parameter(Mandatory)][string]$Executable)

$ErrorActionPreference = 'Stop'
$fixture = Join-Path ([IO.Path]::GetTempPath()) ('nyra-launch-' + [guid]::NewGuid())
$state = Join-Path $fixture 'state'
$start = [Diagnostics.ProcessStartInfo]::new((Resolve-Path $Executable).Path)
$start.UseShellExecute = $false
$start.ArgumentList.Add('--data-dir')
$start.ArgumentList.Add($state)
$start.Environment['PATH'] = Join-Path $env:SystemRoot 'System32'
$start.Environment['WEBVIEW2_USER_DATA_FOLDER'] = Join-Path $fixture 'webview'
$first = [Diagnostics.Process]::Start($start)
try {
    $timer = [Diagnostics.Stopwatch]::StartNew()
    do {
        Start-Sleep -Milliseconds 200
        $first.Refresh()
        if ($first.HasExited) { throw 'Application exited during startup.' }
        $ready = $first.MainWindowTitle -eq 'Nyra_Nexus' -and (Test-Path (Join-Path $state 'registry.sqlite3'))
    } until ($ready -or $timer.Elapsed.TotalSeconds -ge 30)
    if (!$ready) { throw 'Window and registry failed to initialize.' }
    $second = [Diagnostics.Process]::Start($start)
    try {
        if (!$second.WaitForExit(10000) -or $second.ExitCode -ne 0) { throw 'Duplicate launch did not return to the existing window.' }
    } finally { if (!$second.HasExited) { $second.Kill($true) }; $second.Dispose() }
    if (!$first.CloseMainWindow() -or !$first.WaitForExit(10000) -or $first.ExitCode -ne 0) { throw 'Window failed to close cleanly.' }
    Write-Output 'PASS: Window opened, registry initialized, duplicate launch exited and primary window closed.'
} finally {
    if (!$first.HasExited) { $first.Kill($true) }
    $first.Dispose()
}
