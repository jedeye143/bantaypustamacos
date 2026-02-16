# RecoverPH Desktop - Manual Cleanup Script
# Run this as Administrator to remove all RecoverPH blocking entries

Write-Host "🧹 RecoverPH Desktop - Manual Cleanup" -ForegroundColor Cyan
Write-Host ""

$hostsPath = "$env:SystemRoot\System32\drivers\etc\hosts"

if (-not (Test-Path $hostsPath)) {
    Write-Host "❌ Hosts file not found at: $hostsPath" -ForegroundColor Red
    pause
    exit 1
}

Write-Host "📄 Reading hosts file..." -ForegroundColor Gray
$lines = Get-Content $hostsPath

Write-Host "🔍 Searching for RecoverPH entries..." -ForegroundColor Gray
$recoverphLines = $lines | Where-Object { $_ -match "# RecoverPH Desktop" }

if ($recoverphLines.Count -eq 0) {
    Write-Host "✅ No RecoverPH entries found. Hosts file is already clean!" -ForegroundColor Green
    pause
    exit 0
}

Write-Host "Found $($recoverphLines.Count) RecoverPH entries to remove." -ForegroundColor Yellow
Write-Host ""

# Remove RecoverPH entries
$cleanedLines = $lines | Where-Object { $_ -notmatch "# RecoverPH Desktop" }

Write-Host "💾 Writing cleaned hosts file..." -ForegroundColor Gray
try {
    $cleanedLines | Set-Content $hostsPath -Force
    Write-Host "✅ Successfully removed all RecoverPH entries!" -ForegroundColor Green
} catch {
    Write-Host "❌ Failed to write hosts file: $_" -ForegroundColor Red
    Write-Host "Make sure you're running as Administrator!" -ForegroundColor Yellow
    pause
    exit 1
}

# Flush DNS cache
Write-Host "🔄 Flushing DNS cache..." -ForegroundColor Gray
try {
    ipconfig /flushdns | Out-Null
    Write-Host "✅ DNS cache flushed!" -ForegroundColor Green
} catch {
    Write-Host "⚠️  Warning: Failed to flush DNS cache" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "🎉 Cleanup complete! All blocking has been removed." -ForegroundColor Green
Write-Host ""
pause
