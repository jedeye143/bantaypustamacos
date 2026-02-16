# RecoverPH Desktop - Debug Console Version
# Run as Admin to see detailed logs

$exePath = Join-Path $PSScriptRoot "RecoverPH-Console.exe"

Write-Host "🛡️ Launching RecoverPH Desktop (Console Mode) with Admin..." -ForegroundColor Cyan
Write-Host "This version shows debug logs to help diagnose issues." -ForegroundColor Gray
Write-Host ""

# Launch with admin privileges
Start-Process -FilePath $exePath -Verb RunAs
