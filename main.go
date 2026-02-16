package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"siteblocker/api"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// Constants for configuration
const (
	AppName        = "Bantay Pusta Desktop"
	DefaultRefresh = 300 * time.Second
	MainLoopDelay  = 5 * time.Second
)

// Models (matching Windows API)
type BlockedSitesResponse struct {
	GlobalBlocks []string `json:"globalBlocks"`
	LocalBlocks  []string `json:"localBlocks"`
	UserId       string   `json:"userId"`
}

type UserInfo struct {
	UserId      string `json:"userId"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Token       string `json:"token"`
}

type Config struct {
	ApiBaseUrl     string `json:"apiBaseUrl"`
	RefreshSeconds int    `json:"refreshSeconds"`
	UserId         string `json:"userId"`
}

var (
	baseDir         string
	configPath      string
	userPath        string
	blockedSites    []string
	stopLoopChan    chan bool
	lastSyncFailure time.Time
)

func init() {
	// Initialize paths based on OS as per old logic
	switch runtime.GOOS {
	case "darwin":
		baseDir = filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "SiteBlockerService")
	case "linux":
		baseDir = filepath.Join(os.Getenv("HOME"), ".config", "siteblockerservice")
	case "windows":
		baseDir = filepath.Join(os.Getenv("APPDATA"), "SiteBlockerService")
	default:
		baseDir = "./data"
	}

	configPath = filepath.Join(baseDir, "config.json")
	userPath = filepath.Join(baseDir, "user.json")
}

func main() {
	// Handle startup arguments
	isTray := false
	for _, arg := range os.Args[1:] {
		if arg == "-tray" {
			isTray = true
		}
	}
	_ = isTray

	// 1. Ensure directories exist
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		log.Fatalf("Failed to create base directory: %v", err)
	}

	// 2. Setup Safe Auto-Start (Shortcut method)
	SafeSetAutoStart()

	// 3. Initialize Wails App
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  AppName,
		Width:  500,
		Height: 700,
		AssetServer: &assetserver.Options{
			Assets: os.DirFS("frontend"),
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}

func SafeSetAutoStart() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}

	switch runtime.GOOS {
	case "windows":
		// Path to Windows Startup folder
		startupDir := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
		// Create a .bat file that launches the app
		batPath := filepath.Join(startupDir, "RecoverPH.bat")
		batContent := fmt.Sprintf(`@echo off\nstart "" "%s" -tray`, exePath)
		os.WriteFile(batPath, []byte(batContent), 0644)

	case "darwin":
		// macOS: Create a LaunchAgent plist
		launchAgentsDir := filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents")
		os.MkdirAll(launchAgentsDir, 0755)

		plistPath := filepath.Join(launchAgentsDir, "com.bantaypusta.desktop.plist")
		plistContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.bantaypusta.desktop</string>
    <key>ProgramArguments</key>
    <array>
        <string>%s</string>
        <string>-tray</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
</dict>
</plist>`, exePath)
		os.WriteFile(plistPath, []byte(plistContent), 0644)

	case "linux":
		// Linux: Create an autostart .desktop file
		autostartDir := filepath.Join(os.Getenv("HOME"), ".config", "autostart")
		os.MkdirAll(autostartDir, 0755)

		desktopPath := filepath.Join(autostartDir, "bantaypusta.desktop")
		desktopContent := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Bantay Pusta
Exec=%s -tray
Icon=%s
Comment=Bantay Pusta Protection Service
Terminal=false
X-GNOME-Autostart-enabled=true`, exePath, exePath)
		os.WriteFile(desktopPath, []byte(desktopContent), 0644)
	}
}

func loadConfig() Config {
	cfg := Config{
		ApiBaseUrl:     api.ApiBaseUrl,
		RefreshSeconds: 300,
	}
	data, err := os.ReadFile(configPath)
	if err == nil {
		json.Unmarshal(data, &cfg)
	} else {
		saveConfig(cfg)
	}
	return cfg
}

func saveConfig(cfg Config) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		log.Printf("Error marshaling config: %v", err)
		return
	}
	err = os.WriteFile(configPath, data, 0644)
	if err != nil {
		log.Printf("CRITICAL: Failed to save config.json to %s: %v", configPath, err)
	} else {
		log.Printf("Config saved to %s", configPath)
	}
}

func saveUserJson(u UserInfo) {
	data, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		log.Printf("Error marshaling user: %v", err)
		return
	}
	err = os.WriteFile(userPath, data, 0644)
	if err != nil {
		log.Printf("CRITICAL: Failed to save user.json to %s: %v", userPath, err)
	} else {
		log.Printf("User data saved to %s", userPath)
	}
}

func getMachineId() string {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("wmic", "csproduct", "get", "UUID")
	case "darwin":
		// Extract ONLY the UUID from ioreg
		cmd = exec.Command("sh", "-c", "ioreg -rd1 -c IOPlatformExpertDevice | awk -F'\"' '/IOPlatformUUID/{print $4}'")
	case "linux":
		cmd = exec.Command("cat", "/etc/machine-id")
	default:
		return "unknown"
	}

	output, err := cmd.Output()
	if err != nil {
		return "fallback-" + runtime.GOOS
	}
	return strings.TrimSpace(string(output))
}

func fetchBlockedSites(cfg Config) ([]string, error) {
	userId := cfg.UserId
	if userId == "" {
		userData, err := os.ReadFile(userPath)
		if err == nil {
			var u UserInfo
			json.Unmarshal(userData, &u)
			userId = u.UserId
		}
	}

	var url string
	if userId == "" {
		url = api.Endpoints.BlockedSitesForExtension
	} else {
		url = fmt.Sprintf("%s?userId=%s", api.Endpoints.BlockedSitesForExtension, userId)
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %s", resp.Status)
	}

	var apiResp BlockedSitesResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	// Merge global and local blocks as per old logic
	merged := append(apiResp.GlobalBlocks, apiResp.LocalBlocks...)
	return merged, nil
}

func checkUserSync(cfg *Config) {
	userData, err := os.ReadFile(userPath)
	if err == nil {
		var u UserInfo
		if err := json.Unmarshal(userData, &u); err == nil {
			if u.UserId != cfg.UserId {
				cfg.UserId = u.UserId
				saveConfig(*cfg)
			}
		}
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
