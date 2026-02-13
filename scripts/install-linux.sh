#!/bin/bash

# RecoverPH Linux Installation Script
# This script sets up the SiteBlockerService as a systemd service.

if [[ $EUID -ne 0 ]]; then
   echo "This script must be run as root (sudo)" 
   exit 1
fi

APP_NAME="siteblockerservice"
INSTALL_DIR="/var/lib/$APP_NAME"
BIN_PATH="/usr/local/bin/siteblocker"
SERVICE_PATH="/etc/systemd/system/siteblocker.service"

echo "🔨 Building $APP_NAME binary..."
go build -o siteblocker ../main.go

echo "📂 Creating installation directory: $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"
chmod 755 "$INSTALL_DIR"

echo "🚀 Installing binary to $BIN_PATH"
cp siteblocker "$BIN_PATH"
chmod 755 "$BIN_PATH"

echo "📝 Creating systemd service unit..."
cat <<EOF > "$SERVICE_PATH"
[Unit]
Description=RecoverPH Site Blocker Service (VPN-Style Tuning)
After=network.target

[Service]
ExecStart=$BIN_PATH
Restart=always
RestartSec=5
User=root
WorkingDirectory=$INSTALL_DIR

[Install]
WantedBy=multi-user.target
EOF

echo "🚀 Starting service..."
systemctl daemon-reload
systemctl enable siteblocker
systemctl start siteblocker

echo "✅ Installation complete!"
echo "Service is now running via systemd."
echo "Check status: systemctl status siteblocker"
