param([switch] $Empty, [string] $Database = (Join-Path $PSScriptRoot 'wolf.db'))
$ErrorActionPreference = 'Stop'
$bin = Join-Path $PSScriptRoot 'bin'
if ($env:WOLF_ORIGIN -or $env:GITHUB_CLIENT_ID) { throw 'This launcher is for local use only. Start wolf-lab directly for OAuth.' }
$env:WOLF_DB = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Database)
$firstRun = !(Test-Path -LiteralPath $env:WOLF_DB)
if (Get-NetTCPConnection -LocalPort 8787 -State Listen -ErrorAction SilentlyContinue) { throw 'Port 8787 is in use' }
$bytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
$env:WOLF_TOKEN = [Convert]::ToBase64String($bytes)
$previousMode = $env:WOLF_DESKTOP
try {
    $env:WOLF_DESKTOP = '1'
    $server = Start-Process -FilePath "$bin\wolf-lab.exe" -WindowStyle Hidden -PassThru
} finally { $env:WOLF_DESKTOP = $previousMode }
for ($i = 0; $i -lt 40; $i++) {
    Start-Sleep -Milliseconds 150
    if ($server.HasExited) { throw "WOLF exited ($($server.ExitCode))" }
    try {
        $null = Invoke-RestMethod 'http://127.0.0.1:8787/health' -TimeoutSec 1
    } catch { continue }
    if ($firstRun -and !$Empty) {
        try {
            $headers = @{ Authorization = "Bearer $env:WOLF_TOKEN"; 'X-Wolf' = '1'; 'If-Match' = '"0"' }
            $tutorial = Join-Path $PSScriptRoot 'examples\tutorial.json'
            $null = Invoke-RestMethod 'http://127.0.0.1:8787/api/v1/cases/training' -Method Put -Headers $headers -InFile $tutorial -ContentType 'application/json'
        } catch {
            if (!$server.HasExited) { $server.Kill() }
            throw
        }
    }
    Write-Host "WOLF CTI Lab ready at http://127.0.0.1:8787/ (PID $($server.Id))"
    $server
    return
}
if (!$server.HasExited) { $server.Kill() }
throw 'WOLF failed to start'
