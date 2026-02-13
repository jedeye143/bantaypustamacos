#!/bin/bash

# RecoverPH Cross-Platform Build Script
# This script handles dependencies and builds the app for Linux/macOS

OS=$(uname -s)

echo "Detected OS: $OS"

# 1. Install Dependencies
if [ "$OS" == "Linux" ]; then
    echo "Installing Linux dependencies (sudo required)..."
    sudo apt-get update
    sudo apt-get install -y libgl1-mesa-dev xorg-dev gcc pkg-config
elif [ "$OS" == "Darwin" ]; then
    echo "Installing macOS dependencies..."
    # macOS usually comes with everything needed for Fyne if Xcode Command Line Tools are installed
    xcode-select --install 2>/dev/null
fi

# 2. Build the app
echo "Building RecoverPH Desktop..."
go build -o RecoverPH-App .

if [ $? -eq 0 ]; then
    echo "------------------------------------------------"
    echo "SUCCESS! App created as: ./RecoverPH-App"
    if [ "$OS" == "Linux" ] || [ "$OS" == "Darwin" ]; then
        echo "Note: To unblock websites, you must run the app as root/admin:"
        echo "      sudo ./RecoverPH-App"
    fi
    echo "------------------------------------------------"
else
    echo "Build failed. Please ensure Go is installed (https://go.dev/dl/)"
fi
