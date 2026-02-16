# RecoverPH Desktop - Run as Administrator
# This script launches the app with elevated privileges so it can modify the hosts file

$exePath = Join-Path $PSScriptRoot "RecoverPH-Desktop.exe"

if (-not (Test-Path $exePath)) {
    Write-Host "Error: RecoverPH-Desktop.exe not found!" -ForegroundColor Red
    Write-Host "Please build the application first using: go build -o RecoverPH-Desktop.exe ." -ForegroundColor Yellow
    pause
    exit 1
}

Write-Host "🛡️ Launching RecoverPH Desktop with Administrator privileges..." -ForegroundColor Cyan
Write-Host ""
Write-Host "⚠️  Administrator access is required to:" -ForegroundColor Yellow
Write-Host "   • Modify the Windows hosts file" -ForegroundColor Gray
Write-Host "   • Block harmful websites system-wide" -ForegroundColor Gray
Write-Host ""

# Launch with admin privileges
Start-Process -FilePath $exePath -Verb RunAs
