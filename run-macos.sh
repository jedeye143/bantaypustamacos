#!/bin/bash
# RecoverPH Desktop - macOS Launcher (Wails Edition)
# This script builds and runs the Wails version of the app

set -e

# CRITICAL FIX: Bypass corrupted module verification globally
export GOSUMDB=off

echo "🛡️  Bantay Pusta Desktop - Wails"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed!"
    echo "Please install Go from: https://go.dev/dl/"
    exit 1
fi

# 1. Build the Wails Application
echo "📦 Building Wails Application..."
if [ -f "./bin/wails" ]; then
    ./bin/wails build -skipbindings -platform darwin/amd64
else
    # Try global wails
    wails build -skipbindings -platform darwin/amd64
fi

if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi

APP_BUNDLE="build/bin/BantayPusta.app"
APP_EXE="$APP_BUNDLE/Contents/MacOS/BantayPusta"

if [ ! -f "$APP_EXE" ]; then
    echo "❌ Error: App bundle not found at $APP_EXE"
    exit 1
fi

echo "✅ Build successful!"
echo ""
echo "🚀 Launching Application..."
echo ""

# Launch the app bundle binary directly with VM stability flags
GODEBUG=asyncpreemptoff=1 "$APP_EXE"

echo ""
echo "👋 Bantay Pusta closed."
