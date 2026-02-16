# RecoverPH Desktop - Build & Test Script
# This script helps verify requirements and launch the app.

$ProjectRoot = $PSScriptRoot

Write-Host "🔍 Checking environment..."

# Check for Go
if (Get-Command go -ErrorAction SilentlyContinue) {
    Write-Host "[OK] Go is installed."
} else {
    Write-Host "[ERROR] Go is MISSING."
    Write-Host "   Please restart your computer or terminal if you just installed it."
    exit 1
}

# Check for GCC (Required for Fyne on Windows)
if (Get-Command gcc -ErrorAction SilentlyContinue) {
    Write-Host "[OK] GCC is installed."
} else {
    Write-Host "[ERROR] GCC (C Compiler) is MISSING."
    Write-Host "   Please restart your computer or terminal if you just installed it."
    exit 1
}

Write-Host "`n🚀 Initializing Module..."
go mod tidy

Write-Host "`n🔨 Building Application..."
go build -o RecoverPH-Desktop.exe .

if ($LASTEXITCODE -eq 0) {
    Write-Host "`n✅ Build Successful! 'RecoverPH-Desktop.exe' created."
    Write-Host "   Launching simulation..."
    
    # Set environment for local testing (no admin needed for file paths)
    $env:RECOVERPH_BASE_DIR = "simulation_data"
    
    # Create mock data if needed
    if (!(Test-Path "simulation_data")) {
        New-Item -ItemType Directory -Path "simulation_data" | Out-Null
        $UserData = @{ userId = "test-user"; email = "test@example.com" } | ConvertTo-Json
        $UserData | Out-File -FilePath "simulation_data\user.json" -Encoding utf8
    }

    .\RecoverPH-Desktop.exe
} else {
    Write-Host "`n❌ Build Failed. Check the errors above."
}
