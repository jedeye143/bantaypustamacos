# RecoverPH Desktop - Quick Reference

## 🚀 Running the App

| Platform | Command |
|----------|---------|
| **Windows** | `.\Run-AsAdmin.ps1` |
| **macOS** | `chmod +x run-macos.sh && ./run-macos.sh` |
| **Linux** | `chmod +x run-linux.sh && ./run-linux.sh` |

## 📁 File Locations

### Windows
- **Config**: `%APPDATA%\SiteBlockerService\config.json`
- **User Data**: `%APPDATA%\SiteBlockerService\user.json`
- **Hosts File**: `C:\Windows\System32\drivers\etc\hosts`

### macOS
- **Config**: `~/Library/Application Support/SiteBlockerService/config.json`
- **User Data**: `~/Library/Application Support/SiteBlockerService/user.json`
- **Hosts File**: `/etc/hosts`

### Linux
- **Config**: `~/.config/siteblockerservice/config.json`
- **User Data**: `~/.config/siteblockerservice/user.json`
- **Hosts File**: `/etc/hosts`

## 🔧 Common Tasks

### First Time Setup
1. Run the launcher script for your platform
2. Enter your RecoverPH email and password
3. Wait for device registration
4. Blocking starts automatically!

### Check if Blocking is Working
1. Look at the status in the GUI
2. Try visiting a blocked site (should fail to load)
3. Check the hosts file manually

### Update Blocklist
Click "Check Subscription / Sync" button in the GUI

### Logout
Click "Logout" button (blocking continues based on your plan)

## ⚠️ Troubleshooting

| Problem | Solution |
|---------|----------|
| "Permission Denied" | Run with Admin/sudo |
| "404 Not Found" login error | Check API endpoint in `api/config.go` |
| Only 1 site blocking | Check API response in console logs |
| Build fails | Install Go and GCC (see INSTALL.md) |

## 🔍 Debug Mode

### Windows
```powershell
.\Run-Debug.ps1
```

### macOS/Linux
```bash
# Build console version
go build -o RecoverPH-Desktop .

# Run with sudo to see logs
sudo ./RecoverPH-Desktop
```

## 📞 Need Help?

1. Check [INSTALL.md](INSTALL.md) for detailed instructions
2. Check [README.md](README.md) for architecture info
3. Contact RecoverPH support
