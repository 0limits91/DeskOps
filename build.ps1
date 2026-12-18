# Compila deskops.exe senza finestra console. La versione è l'ultimo tag git (es. v1.0.0),
# usata dall'aggiornamento automatico per capire se una release è più recente.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$version = (git describe --tags --abbrev=0 2>$null)
if (-not $version) { $version = '1.0.0' }
go build -ldflags "-H=windowsgui -s -w -X main.version=$($version.TrimStart('v'))" -o deskops.exe .
# impronta da allegare alla release insieme all'exe: l'aggiornamento la controlla prima di installare
$hash = (Get-FileHash deskops.exe -Algorithm SHA256).Hash.ToLower()
Set-Content deskops.exe.sha256 "$hash  deskops.exe" -Encoding ascii
Write-Host "Compilato deskops.exe versione $version (impronta in deskops.exe.sha256)"
