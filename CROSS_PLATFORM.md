# RecoverPH Cross-Platform Guide 🌍

This application is designed to run on **Windows, macOS, and Linux (Ubuntu)**. Follow the instructions below for your specific system.

---

## 🪟 Windows
1. Open the project folder.
2. Run `RecoverPH-Desktop.exe`.
3. **Important**: Right-click and **Run as Administrator** to ensure website blocking works.

---

## 🐧 Linux / Ubuntu
1. Open your terminal in the project folder.
2. Make the build script executable:
   ```bash
   chmod +x build.sh
   ```
3. Run the build script:
   ```bash
   ./build.sh
   ```
4. Run the app with sudo (to allow hosts file modification):
   ```bash
   sudo ./RecoverPH-App
   ```

---

## 🍎 macOS
1. Open your terminal in the project folder.
2. Run the build script:
   ```bash
   ./build.sh
   ```
3. Run the app with sudo:
   ```bash
   sudo ./RecoverPH-App
   ```

---

## 🛠️ How it works on other systems
- **Settings**: Stored in `~/.config/siteblockerservice`.
- **Hosts File**: Modifies `/etc/hosts` to block domains.
- **Auto-Start**: 
  - **Linux**: Creates a `.desktop` entry in `~/.config/autostart`.
  - **macOS**: Creates a `LaunchAgent` in `~/Library/LaunchAgents`.
- **System Tray**: The app will appear in your top bar (Mac) or system tray (Ubuntu/Linux).
