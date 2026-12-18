# Installa DeskOps per l'utente corrente (senza diritti di amministratore):
# copia l'eseguibile in %LOCALAPPDATA%\Programs\DeskOps, crea il collegamento nel menu Start e lo avvia.
# Se trova la vecchia installazione (Claude Scalatori) ne porta con sé impostazioni e statistiche e la rimuove.
#   .\install.ps1              installa o aggiorna
#   .\install.ps1 -Autostart   installa e lo avvia insieme a Windows
#   .\install.ps1 -Uninstall   disinstalla (impostazioni e statistiche comprese)
param([switch]$Autostart, [switch]$Uninstall)
$ErrorActionPreference = 'Stop'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\DeskOps'
$exe = Join-Path $dest 'deskops.exe'
$lnk = Join-Path ([Environment]::GetFolderPath('Programs')) 'DeskOps.lnk'
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$oldDest = Join-Path $env:LOCALAPPDATA 'Programs\ClaudeScalatori'
$oldExe = Join-Path $oldDest 'claude-scalatori.exe'
$oldLnk = Join-Path ([Environment]::GetFolderPath('Programs')) 'Claude Scalatori.lnk'

# ferma solo la copia installata, non altre copie avviate da altre cartelle
function Stop-Installed {
    Get-Process deskops, claude-scalatori -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe -or $_.Path -eq $oldExe } | Stop-Process -Force
}

if ($Uninstall) {
    Stop-Installed
    Remove-Item $lnk, $oldLnk -ErrorAction SilentlyContinue
    Remove-ItemProperty $run -Name DeskOps, ClaudeScalatori -ErrorAction SilentlyContinue
    Remove-Item $dest, $oldDest -Recurse -Force -ErrorAction SilentlyContinue
    Write-Host 'DeskOps disinstallato.'
    return
}

$src = Join-Path $PSScriptRoot 'deskops.exe'
if (-not (Test-Path $src)) { & (Join-Path $PSScriptRoot 'build.ps1') }
New-Item -ItemType Directory -Force $dest | Out-Null
Stop-Installed
Start-Sleep -Milliseconds 500
Copy-Item $src $exe -Force

# vecchia installazione: impostazioni e statistiche passano alla nuova, il resto si toglie
if (Test-Path $oldDest) {
    foreach ($n in 'claude-scalatori.json', 'claude-scalatori-stats.json') {
        $from = Join-Path $oldDest $n
        $to = Join-Path $dest ($n -replace '^claude-scalatori', 'deskops')
        if ((Test-Path $from) -and -not (Test-Path $to)) { Copy-Item $from $to }
    }
    Remove-Item $oldDest -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item $oldLnk -ErrorAction SilentlyContinue
}
if (Get-ItemProperty $run -Name ClaudeScalatori -ErrorAction SilentlyContinue) {
    Remove-ItemProperty $run -Name ClaudeScalatori
    $Autostart = $true # era già impostato l'avvio con Windows
}

$sh = (New-Object -ComObject WScript.Shell).CreateShortcut($lnk)
$sh.TargetPath = $exe
$sh.WorkingDirectory = $dest
$sh.Description = 'Il DevOps che vive sulle finestre'
$sh.Save()

if ($Autostart) { Set-ItemProperty $run -Name DeskOps -Value "`"$exe`"" }
Start-Process $exe
Write-Host "Installato in $dest"
