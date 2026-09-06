$ErrorActionPreference = "Stop"
$BinaryPath = Join-Path $HOME ".local\bin\crwl.exe"

if (Test-Path $BinaryPath) {
    Remove-Item -Force $BinaryPath
    Write-Host "removed crwl.exe from $BinaryPath"
} else {
    Write-Host "crwl.exe was not found at $BinaryPath"
}
