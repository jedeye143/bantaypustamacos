# 🍎 macOS Dev Setup Guide

Follow this step-by-step guide to get the **RecoverPH Desktop** app running on your macOS environment (VMware or Native).

## 🛠️ Prerequisites

You must install these tools before running the application for the first time.

### 1. Install Homebrew
Homebrew is the package manager for macOS. Open your **Terminal** and run:
```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

### 2. Install Go Compiler
The app is written in Go. Install the latest version:
```bash
brew install go
```

### 3. Install Xcode Command Line Tools
Fyne (the UI toolkit) requires a C compiler to build the graphics:
```bash
xcode-select --install
```
*Note: A popup will appear. Click **Install** and wait for it to finish.*

### 4. Install Graphics Headers
Necessary for Go to communicate with macOS windowing system:
```bash
brew install pkg-config
```

---

## 🚀 How to Run

1. **Clone/Copy the project folder** to your macOS machine.
2. Open **Terminal** and navigate to the folder.
3. **Grant permission** to the runner script:
   ```bash
   chmod +x run-macos.sh
   ```
4. **Run with Administrator privileges**:
   ```bash
   sudo ./run-macos.sh
   ```
   *Note: `sudo` is required to modify `/etc/hosts` and to listen on ports 80/443 for block notifications.*

---

## 🖥️ VMware User Note (Important)
If you are running macOS inside **VMware**, the UI may appear black or laggy. 
1. Shut down the VM.
2. Go to **Settings > Display**.
3. Enable **"Accelerate 3D Graphics"**.

---

## ✅ Verification
1. Login to the app.
2. Open **Safari** or **Chrome**.
3. Visit a blocked gambling site (e.g., `bet365.com`).
4. The **"Access Blocked"** popup should jump to the front of your screen immediately.
