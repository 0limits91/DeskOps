# Compila claude-scalatori.exe senza finestra console. La versione è l'ultimo tag git (es. v1.0.0),
# usata dall'aggiornamento automatico per capire se una release è più recente.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$version = (git describe --tags --abbrev=0 2>$null)
if (-not $version) { $version = '1.0.0' }
go build -ldflags "-H=windowsgui -s -w -X main.version=$($version.TrimStart('v'))" -o claude-scalatori.exe .
Write-Host "Compilato claude-scalatori.exe versione $version"
