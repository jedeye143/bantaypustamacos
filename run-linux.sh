#!/bin/bash
# RecoverPH Desktop - Linux/Ubuntu Launcher
# This script builds and runs the app with sudo privileges

set -e

echo "🛡️  RecoverPH Desktop - Linux"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed!"
    echo ""
    echo "Install Go on Ubuntu/Debian:"
    echo "  sudo apt update"
    echo "  sudo apt install golang-go"
    echo ""
    echo "Or download from: https://go.dev/dl/"
    exit 1
fi

# Check for required dependencies (for Fyne GUI)
echo "📋 Checking dependencies..."

# Check for X11 development libraries (required for Fyne on Linux)
if ! dpkg -l | grep -q libgl1-mesa-dev; then
    echo "⚠️  Missing GUI dependencies. Installing..."
    echo "This requires sudo access."
    sudo apt-get update
    sudo apt-get install -y libgl1-mesa-dev xorg-dev
fi

# Build the application
echo "📦 Building RecoverPH Desktop..."
go build -o RecoverPH-Desktop .

if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi

echo "✅ Build successful!"
echo ""
echo "⚠️  Administrator access is required to:"
echo "   • Modify /etc/hosts file"
echo "   • Block harmful websites system-wide"
echo ""
echo "🚀 Launching with sudo..."
echo ""

# Run with sudo
sudo ./RecoverPH-Desktop

# Clean up on exit
echo ""
echo "👋 RecoverPH Desktop closed."
