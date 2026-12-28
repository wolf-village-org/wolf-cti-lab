$ErrorActionPreference = 'Stop'
$expected = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot 'bin\wolf-lab.exe')).Path
$listener = Get-NetTCPConnection -LocalAddress 127.0.0.1 -LocalPort 8787 -State Listen -ErrorAction SilentlyContinue
if (!$listener) { Write-Host 'WOLF CTI Lab is not running.'; return }
$server = Get-Process -Id $listener.OwningProcess
if ($server.Path -ne $expected) { throw 'A different application owns port 8787.' }
$server.Kill()
$server.WaitForExit()
Remove-Item Env:WOLF_TOKEN -ErrorAction SilentlyContinue
Write-Host 'WOLF CTI Lab stopped.'
