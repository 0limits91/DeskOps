# Installa Claude Scalatori per l'utente corrente (senza diritti di amministratore):
# copia l'eseguibile in %LOCALAPPDATA%\Programs\ClaudeScalatori, crea il collegamento nel menu Start e lo avvia.
#   .\install.ps1              installa o aggiorna
#   .\install.ps1 -Autostart   installa e lo avvia insieme a Windows
#   .\install.ps1 -Uninstall   disinstalla (impostazioni e statistiche comprese)
param([switch]$Autostart, [switch]$Uninstall)
$ErrorActionPreference = 'Stop'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\ClaudeScalatori'
$exe = Join-Path $dest 'claude-scalatori.exe'
$lnk = Join-Path ([Environment]::GetFolderPath('Programs')) 'Claude Scalatori.lnk'
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'

# ferma solo la copia installata, non altre copie avviate da altre cartelle
function Stop-Installed { Get-Process claude-scalatori -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } | Stop-Process -Force }

if ($Uninstall) {
    Stop-Installed
    Remove-Item $lnk -ErrorAction SilentlyContinue
    Remove-ItemProperty $run -Name ClaudeScalatori -ErrorAction SilentlyContinue
    Remove-Item $dest -Recurse -Force -ErrorAction SilentlyContinue
    Write-Host 'Claude Scalatori disinstallato.'
    return
}

$src = Join-Path $PSScriptRoot 'claude-scalatori.exe'
if (-not (Test-Path $src)) { & (Join-Path $PSScriptRoot 'build.ps1') }
New-Item -ItemType Directory -Force $dest | Out-Null
Stop-Installed
Start-Sleep -Milliseconds 500
Copy-Item $src $exe -Force

$sh = (New-Object -ComObject WScript.Shell).CreateShortcut($lnk)
$sh.TargetPath = $exe
$sh.WorkingDirectory = $dest
$sh.Description = 'Il DevOps che vive sulle finestre'
$sh.Save()

if ($Autostart) { Set-ItemProperty $run -Name ClaudeScalatori -Value "`"$exe`"" }
Start-Process $exe
Write-Host "Installato in $dest"
