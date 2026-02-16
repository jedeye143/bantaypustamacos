# RecoverPH Desktop

**RecoverPH Desktop** is a cross-platform desktop application (Windows, macOS, Linux) that provides system-level website blocking with a user-friendly GUI for status monitoring and device management.

## 🚀 Quick Start

### **Windows**
```powershell
.\Run-AsAdmin.ps1
```

### **macOS**
```bash
chmod +x run-macos.sh
./run-macos.sh
```

### **Linux/Ubuntu**
```bash
chmod +x run-linux.sh
./run-linux.sh
```

## ✨ Features

- ✅ **Cross-Platform**: Works on Windows, macOS, and Linux
- 🔐 **Secure Login**: Authenticate with your RecoverPH account
- 📱 **Device Management**: Automatic device registration and limit checking
- 🛡️ **System-Level Blocking**: Modifies hosts file for reliable blocking
- 🎨 **Modern GUI**: Clean, intuitive interface built with Fyne
- 🔄 **Auto-Sync**: Regularly syncs blocklist from cloud API
- 📊 **Real-Time Status**: See exactly what's being blocked

## 📋 Requirements

### All Platforms
- **Go 1.21+** ([Download](https://go.dev/dl/))
- **Administrator/Sudo privileges** (to modify hosts file)

### Platform-Specific
- **Windows**: TDM-GCC ([Download](https://jmeubank.github.io/tdm-gcc/))
- **macOS**: Xcode Command Line Tools (`xcode-select --install`)
- **Linux**: `libgl1-mesa-dev xorg-dev` (auto-installed by script)

## 🔧 How It Works

1. **Login**: Authenticate with your RecoverPH account
2. **Device Check**: Automatically registers device and checks subscription
3. **Sync**: Downloads your personalized blocklist from the API
4. **Block**: Modifies system hosts file to redirect blocked domains to `127.0.0.1`
5. **Monitor**: GUI shows real-time status and blocked site count

## 📖 Full Documentation

See [INSTALL.md](INSTALL.md) for:
- Detailed installation instructions
- Manual build steps
- Creating installers
- Troubleshooting guide

## 🏗️ Architecture

```
RecoverPH Desktop
├── auth/          # Login and authentication
├── device/        # Device registration and limits
├── blocking/      # Hosts file modification
├── api/           # API endpoints configuration
└── main.go        # GUI and main loop
```

## 🔒 Security

- Requires elevated privileges (Admin/sudo)
- Modifies system hosts file at:
  - Windows: `C:\Windows\System32\drivers\etc\hosts`
  - macOS/Linux: `/etc/hosts`
- All API communication uses HTTPS
- JWT tokens for authentication

## 🐛 Troubleshooting

**Permission Denied?**
- Windows: Run `Run-AsAdmin.ps1`
- macOS/Linux: Use `sudo ./RecoverPH-Desktop`

**Build Fails?**
- Check Go is installed: `go version`
- Windows: Install TDM-GCC
- Linux: Install dependencies: `sudo apt-get install libgl1-mesa-dev xorg-dev`

**Not Blocking?**
- Ensure running with admin/sudo
- Check status message in GUI
- View console logs with debug version

## 📞 Support

For issues or questions, contact RecoverPH support.

---

**Built with ❤️ using Go and Fyne**
# bantaypusta
