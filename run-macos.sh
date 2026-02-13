#!/bin/bash
# RecoverPH Desktop - macOS Launcher
# This script builds and runs the app with sudo privileges

set -e

echo "🛡️  RecoverPH Desktop - macOS"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed!"
    echo "Please install Go from: https://go.dev/dl/"
    exit 1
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
