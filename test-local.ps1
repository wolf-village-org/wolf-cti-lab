$ErrorActionPreference = 'Stop'
$dir = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ("wolf-test-" + [guid]::NewGuid()))
$db = Join-Path $dir 'check.db'
$backup = Join-Path $dir 'backup.db'
$server = $null
try {
    $server = & "$PSScriptRoot\start.ps1" -Database $db
    & node "$PSScriptRoot\docs\mock-src\test-intel.cjs"
    if ($LASTEXITCODE) { throw 'Intelligence browser test failed' }
    & node "$PSScriptRoot\docs\mock-src\test-live.cjs"
    if ($LASTEXITCODE) { throw 'Browser smoke test failed' }
    & "$PSScriptRoot\bin\wolf-lab.exe" backup $db $backup
    if ($LASTEXITCODE) { throw 'Backup failed' }
    $server.Kill()
    $server.WaitForExit()
    $server = & "$PSScriptRoot\start.ps1" -Database $backup
    $rows = & "$PSScriptRoot\bin\wolf.exe" list | ConvertFrom-Json
    if ($rows.Count -ne 2) { throw 'Unexpected cases after restore' }
    $comments = & "$PSScriptRoot\bin\wolf.exe" comments training | ConvertFrom-Json
    if ($comments[0].Text -ne 'Local comment') { throw 'Missing restored comment' }
    $server.Kill()
    $server.WaitForExit()
    $emptyDir = New-Item -ItemType Directory -Path (Join-Path $dir ("wolf-test-" + [guid]::NewGuid()))
    $server = & "$PSScriptRoot\start.ps1" -Database (Join-Path $emptyDir 'check.db') -Empty
    & node "$PSScriptRoot\docs\mock-src\test-live.cjs" --empty
    if ($LASTEXITCODE) { throw 'Empty database test failed' }
    Write-Host 'Restore + empty workspace passed'
} finally {
    if ($server -and !$server.HasExited) { $server.Kill(); $server.WaitForExit() }
    Write-Host "Test data in $dir"
}
