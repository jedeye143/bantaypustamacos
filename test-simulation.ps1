# RecoverPH Go Service Simulation Test
# This script prepares a local environment to test the Go service's logic on Windows.

$SimDir = "simulation_data"
$UserFile = "$SimDir\user.json"

Write-Host "📂 Creating simulation data directory..."
if (!(Test-Path $SimDir)) {
    New-Item -ItemType Directory -Path $SimDir
}

Write-Host "📝 Creating a mock user.json..."
$UserData = @{
    userId = "sim-user-999"
    email = "simulated-user@recoverph.com"
    displayName = "Simulated User"
} | ConvertTo-Json
$UserData | Out-File -FilePath $UserFile -Encoding utf8

Write-Host "--------------------------------------------------------"
Write-Host "🚀 SIMULATION READY (WINDOWS)"
Write-Host "--------------------------------------------------------"
Write-Host "To test without Admin rights:"
Write-Host "1. Set the test directory environment variable:"
Write-Host "   `$env:RECOVERPH_BASE_DIR = 'simulation_data'"
Write-Host "2. Run the app:"
Write-Host "   go run main.go"
Write-Host ""
Write-Host "EXPERIMENTAL: Trying to run it now..."

if (Get-Command go -ErrorAction SilentlyContinue) {
    $env:RECOVERPH_BASE_DIR = "simulation_data"
    go run main.go
} else {
    Write-Host "❌ Go is not installed. Please install it from https://go.dev/dl/"
    Write-Host ""
    Write-Host "Once installed, navigate to this folder and run:"
    Write-Host "go run main.go"
}
Write-Host "--------------------------------------------------------"
