#!/bin/bash

# RecoverPH macOS Installation Script
# This script sets up the SiteBlockerService as a system-wide LaunchDaemon.

if [[ $EUID -ne 0 ]]; then
   echo "This script must be run as root (sudo)" 
   exit 1
fi

APP_NAME="SiteBlockerService"
INSTALL_DIR="/Library/Application Support/$APP_NAME"
BIN_PATH="/usr/local/bin/siteblocker"
PLIST_PATH="/Library/LaunchDaemons/com.recoverph.siteblocker.plist"

echo "🔨 Building $APP_NAME binary..."
go build -o siteblocker ../main.go

echo "📂 Creating installation directory: $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"
chmod 755 "$INSTALL_DIR"

echo "🚀 Installing binary to $BIN_PATH"
cp siteblocker "$BIN_PATH"
chmod 755 "$BIN_PATH"

echo "📝 Creating LaunchDaemon configuration..."
cat <<EOF > "$PLIST_PATH"
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.recoverph.siteblocker</string>
    <key>ProgramArguments</key>
    <array>
        <string>$BIN_PATH</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/var/log/siteblocker.log</string>
    <key>StandardErrorPath</key>
    <string>/var/log/siteblocker.err</string>
</dict>
</plist>
EOF

echo "🔒 Setting permissions for LaunchDaemon..."
chown root:wheel "$PLIST_PATH"
chmod 644 "$PLIST_PATH"

echo "🚀 Starting service..."
launchctl load -w "$PLIST_PATH"

echo "✅ Installation complete!"
echo "Service is now running in the background."
echo "Config logs: /var/log/siteblocker.log"
