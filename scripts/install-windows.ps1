# RecoverPH Windows Installation Script (Go Version)
# Run as Administrator

$AppName = "SiteBlockerServiceGo"
$InstallDir = "$env:ProgramData\$AppName"
$BinPath = "$InstallDir\siteblocker.exe"

echo "🔨 Building Go binary for Windows..."
go build -o siteblocker.exe ../main.go

if (!(Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir
}

echo "🚀 Installing binary to $BinPath"
Copy-Item "siteblocker.exe" -Destination $BinPath

echo "📝 Registering Windows Service..."
# Check if service exists, if so remove it
if (Get-Service $AppName -ErrorAction SilentlyContinue) {
    sc.exe stop $AppName
    sc.exe delete $AppName
}

sc.exe create $AppName binPath= $BinPath start= auto
sc.exe start $AppName

echo "✅ Installation complete!"
echo "Service '$AppName' is now running."
