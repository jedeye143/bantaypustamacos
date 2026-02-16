# RecoverPH Desktop - Cross-Platform Installation Guide

## 🚀 Quick Start

### **Windows**
```powershell
# Run with Administrator privileges
.\Run-AsAdmin.ps1
```

### **macOS**
```bash
# Make the script executable
chmod +x run-macos.sh

# Run (will prompt for sudo password)
./run-macos.sh
```

### **Linux/Ubuntu**
```bash
# Make the script executable
chmod +x run-linux.sh

# Run (will prompt for sudo password)
./run-linux.sh
```

---

## 📋 Prerequisites

### **All Platforms**
- **Go 1.21+** installed ([Download](https://go.dev/dl/))

### **Windows**
- **TDM-GCC** for GUI compilation ([Download](https://jmeubank.github.io/tdm-gcc/))
- Run as **Administrator**

### **macOS**
- Xcode Command Line Tools: `xcode-select --install`
- Run with **sudo**

### **Linux/Ubuntu**
- GUI dependencies (auto-installed by script):
  ```bash
  sudo apt-get install libgl1-mesa-dev xorg-dev
  ```
- Run with **sudo**

---

## 🔧 Manual Build Instructions

### **Windows**
```powershell
# Build GUI version (no console window)
go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o RecoverPH-Desktop.exe .

# Build Console version (with debug logs)
go build -ldflags "-s -w -extldflags '-static'" -o RecoverPH-Console.exe .
```

### **macOS**
```bash
# Build
go build -o RecoverPH-Desktop .

# Run with sudo
sudo ./RecoverPH-Desktop
```

### **Linux/Ubuntu**
```bash
# Build
go build -o RecoverPH-Desktop .

# Run with sudo
sudo ./RecoverPH-Desktop
```

---

## 📦 Creating Installers

Install the Fyne packaging tool:
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
```

### **macOS (.app bundle)**
```bash
fyne package -os darwin -icon icon.png
# Creates: RecoverPH Desktop.app
```

### **Linux (.tar.gz)**
```bash
fyne package -os linux -icon icon.png
# Creates: RecoverPH-Desktop.tar.gz
```

### **Windows (.exe with manifest)**
```bash
fyne package -os windows -icon icon.png
# Creates: RecoverPH-Desktop.exe
```

---

## ⚠️ Important Notes

### **Administrator/Sudo Required**
RecoverPH Desktop needs elevated privileges to:
- Modify the system hosts file
- Block websites system-wide
- Flush DNS cache

### **Hosts File Locations**
- **Windows**: `C:\Windows\System32\drivers\etc\hosts`
- **macOS**: `/etc/hosts`
- **Linux**: `/etc/hosts`

### **First Run**
1. Login with your RecoverPH account
2. Device will be registered automatically
3. Subscription status will be checked
4. Blocking starts immediately after login

---

## 🐛 Troubleshooting

### **"Permission Denied" Error**
- **Windows**: Right-click → "Run as Administrator"
- **macOS/Linux**: Use `sudo ./RecoverPH-Desktop`

### **"Go not found"**
Install Go from https://go.dev/dl/

### **GUI doesn't appear (Linux)**
Install required dependencies:
```bash
sudo apt-get install libgl1-mesa-dev xorg-dev
```

### **Build fails on Windows**
Install TDM-GCC: https://jmeubank.github.io/tdm-gcc/

---

## 📞 Support

For issues or questions, contact RecoverPH support.
