package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	_ "image/png"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"siteblocker/api"
	"siteblocker/auth"
	"siteblocker/blocking"
	"siteblocker/device"
	"siteblocker/notification"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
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

// Global state
var (
	baseDir      string
	configPath   string
	userPath     string
	blockedSites []string
	statusLabel  *widget.Label
	sitesList    *widget.List
	stopLoopChan chan bool
)

func init() {
	// Initialize paths based on OS
	// Allow override for testing
	if override := os.Getenv("BANTAYPUSTA_BASE_DIR"); override != "" {
		baseDir = override
	} else {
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
	}

	configPath = filepath.Join(baseDir, "config.json")
	userPath = filepath.Join(baseDir, "user.json")
}

// Stored machine ID
var machineId string

func getMachineId() string {
	if machineId == "" {
		// Simple persistent ID mechanism
		midPath := filepath.Join(baseDir, "machine_id")
		if data, err := os.ReadFile(midPath); err == nil {
			machineId = string(data)
		} else {
			// Generate new ID if not exists
			machineId = fmt.Sprintf("desktop-%d", time.Now().UnixNano()) // In real app, use UUID
			os.WriteFile(midPath, []byte(machineId), 0644)
		}
	}
	return machineId
}

func main() {
	// Handle startup arguments
	isTray := false
	for _, arg := range os.Args[1:] {
		if arg == "-tray" {
			isTray = true
		}
	}

	// 1. Ensure directories exist
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		log.Fatalf("Failed to create base directory: %v", err)
	}

	// 2. Setup Safe Auto-Start (Shortcut method)
	SafeSetAutoStart()

	// 3. Initialize Fyne App
	myApp := app.NewWithID("com.bantaypusta.desktop")
	myWindow := myApp.NewWindow(AppName)
	myWindow.Resize(fyne.NewSize(400, 500))

	// Setup System Tray
	if desk, ok := myApp.(desktop.App); ok {
		m := fyne.NewMenu(AppName,
			fyne.NewMenuItem("Show", func() {
				myWindow.Show()
			}),
			fyne.NewMenuItem("Quit", func() {
				myApp.Quit()
			}),
		)
		desk.SetSystemTrayMenu(m)
	}

	// Intercept Close Button (X) - Always hide instead of exit!
	myWindow.SetCloseIntercept(func() {
		myWindow.Hide()
	})

	// Check if already logged in
	cfg := loadConfig()
	if cfg.UserId != "" {
		// Logged in previously
		if stopLoopChan != nil {
			close(stopLoopChan)
		}
		stopLoopChan = make(chan bool)
		showStatusView(myWindow, "Resident User")
		go startProtectionServices(myApp, myWindow, stopLoopChan)
		go serviceLoop(myWindow, stopLoopChan)
		
		if !isTray {
			myWindow.Show()
		}
	} else {
		// Show Login Screen
		showLoginView(myWindow)
		myWindow.Show()
	}

	// 4. Run App
	myApp.Run()
}

func SafeSetAutoStart() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}

	switch runtime.GOOS {
	case "windows":
		// Path to Windows Startup folder
		startupFolder := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
		shortcutPath := filepath.Join(startupFolder, "BantayPusta.lnk")

		// Check if already exists to avoid redundant PS calls
		if _, err := os.Stat(shortcutPath); err == nil {
			return
		}

		// Use PowerShell to create the shortcut safely with the -tray argument
		psCommand := fmt.Sprintf(
			"$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.Arguments='-tray';$s.Save()",
			shortcutPath, exePath,
		)

		cmd := exec.Command("powershell", "-Command", psCommand)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		cmd.Run()

	case "linux":
		// Linux: Create a .desktop file in ~/.config/autostart
		autostartDir := filepath.Join(os.Getenv("HOME"), ".config", "autostart")
		os.MkdirAll(autostartDir, 0755)
		
		desktopFile := filepath.Join(autostartDir, "bantaypusta.desktop")
		content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Bantay Pusta
Exec=%s -tray
Icon=%s
Comment=Bantay Pusta Protection Service
Terminal=false
`, exePath, exePath)
		
		os.WriteFile(desktopFile, []byte(content), 0644)

	case "darwin":
		// macOS: Create a LaunchAgent plist
		libDir := filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents")
		os.MkdirAll(libDir, 0755)
		
		plistFile := filepath.Join(libDir, "com.bantaypusta.desktop.plist")
		content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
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
		
		os.WriteFile(plistFile, []byte(content), 0644)
	}
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	if err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

func showLoginView(w fyne.Window) {
	// === THEME PALETTE ===
	bgDark := color.NRGBA{R: 24, G: 24, B: 27, A: 255}         // Zinc 900
	accentGreen := color.NRGBA{R: 16, G: 185, B: 129, A: 255}  // Emerald 500
	textWhite := color.White
	textGray := color.NRGBA{R: 161, G: 161, B: 170, A: 255}    // Zinc 400

	// 1. Background
	mainBg := canvas.NewRectangle(bgDark)

	// 2. Logo / Brand Header
	var brandVisual fyne.CanvasObject
	logoPath := filepath.Join("img", "Bantay-pusta.png")
	if _, err := os.Stat(logoPath); err == nil {
		img := canvas.NewImageFromFile(logoPath)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSize(200, 60))
		brandVisual = img
	} else {
		brandText := canvas.NewText("Bantay Pusta", accentGreen)
		brandText.TextSize = 28
		brandText.TextStyle = fyne.TextStyle{Bold: true}
		brandText.Alignment = fyne.TextAlignCenter
		brandVisual = brandText
	}

	subtitle := canvas.NewText("Sign in to your account", textWhite)
	subtitle.TextSize = 14
	subtitle.Alignment = fyne.TextAlignCenter

	header := container.NewVBox(
		layout.NewSpacer(),
		brandVisual,
		subtitle,
		layout.NewSpacer(),
	)

	// 3. Inputs
	emailEntry := widget.NewEntry()
	emailEntry.SetPlaceHolder("name@example.com")
	
	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("••••••••")

	// Custom styled input containers (simulated with labels)
	emailLabel := canvas.NewText("EMAIL", textGray)
	emailLabel.TextSize = 10
	emailLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	passLabel := canvas.NewText("PASSWORD", textGray)
	passLabel.TextSize = 10
	passLabel.TextStyle = fyne.TextStyle{Bold: true}

	inputContainer := container.NewVBox(
		container.NewPadded(emailLabel),
		emailEntry,
		container.NewPadded(passLabel),
		passwordEntry,
	)

	loginStatusLabel := widget.NewLabel("")
	loginStatusLabel.Alignment = fyne.TextAlignCenter
	loginStatusLabel.Wrapping = fyne.TextWrapWord

	// Define reusable transition function
	var proceedWithLogin func(token, userId, email, name string)
	proceedWithLogin = func(token, userId, email, name string) {
		cfg := loadConfig()
		cfg.UserId = userId
		saveConfig(cfg)
		
		userData := UserInfo{
			UserId:      userId, 
			Email:       email, 
			DisplayName: name,
			Token:       token,
		}
		saveUserJson(userData)

		if stopLoopChan != nil {
			close(stopLoopChan)
		}
		stopLoopChan = make(chan bool)
		showStatusView(w, name)
		
		go startProtectionServices(fyne.CurrentApp(), w, stopLoopChan)
		go serviceLoop(w, stopLoopChan)
	}

	// 4. Primary Action
	loginButton := widget.NewButton("Sign In with Email", func() {
		loginStatusLabel.SetText("Authenticating...")
		
		user, err := auth.Login(emailEntry.Text, passwordEntry.Text)
		if err != nil {
			loginStatusLabel.SetText(fmt.Sprintf("Error: %v", err))
			return
		}

		loginStatusLabel.SetText("Verifying...")
		sub, err := device.CheckSubscription(user.Token, user.Id)
		if err != nil || sub == nil || !sub.HasActiveSubscription {
			loginStatusLabel.SetText("Subscription expired or invalid.")
			return
		}

		mid := getMachineId()
		isRegistered, _ := device.IsDeviceRegistered(user.Token, mid)

		if !isRegistered {
			limit, _ := device.CheckDeviceLimit(user.Token)
			if !limit.CanAddDevice {
				loginStatusLabel.SetText("Device limit reached.")
				return
			}
			
			// Auto-register for better UX flow
			device.AddDevice(user.Token, mid, "1.0.0")
		}
		proceedWithLogin(user.Token, user.Id, user.Email, user.DisplayName)
	})
	loginButton.Importance = widget.HighImportance

	// 5. Social Auth (Icons Only)
	startExternalLoginPolling := func() {
		loginStatusLabel.SetText("Checking browser login...")
		go func() {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				data, err := os.ReadFile(userPath)
				if err == nil {
					var u UserInfo
					if err := json.Unmarshal(data, &u); err == nil && u.UserId != "" && u.Token != "" {
						proceedWithLogin(u.Token, u.UserId, u.Email, u.DisplayName)
						return
					}
				}
			}
		}()
	}

	// Google Button (Red G)
	// Since we don't have assets, we use a styled button with a distinctive color/text
	googleBtn := widget.NewButton("G", func() {
		openBrowser(api.WebAppUrls.Login)
		startExternalLoginPolling()
	})
	// Hack: We can't easily style Fyne buttons to have specific BG colors without custom renderers
	// So we stick to standard Importance for now, but layout them as iconic squares.
	
	// Facebook Button (Blue F)
	fbBtn := widget.NewButton("f", func() {
		openBrowser(api.WebAppUrls.Login)
		startExternalLoginPolling()
	})

	socialLabel := canvas.NewText("OR CONTINUE WITH", textGray)
	socialLabel.TextSize = 10
	socialLabel.Alignment = fyne.TextAlignCenter

	socialRow := container.NewGridWithColumns(2, googleBtn, fbBtn)

	// 6. Footer (Sign Up)
	signUpBtn := widget.NewButton("Create an Account", func() {
		openBrowser(api.WebAppUrls.Register)
	})
	signUpBtn.Importance = widget.LowImportance

	// === ASSEMBLY ===
	formContent := container.NewVBox(
		header,
		inputContainer,
		layout.NewSpacer(),
		loginButton,
		layout.NewSpacer(),
		socialLabel,
		socialRow,
		widget.NewSeparator(),
		signUpBtn,
		layout.NewSpacer(),
		loginStatusLabel,
	)

	// Center the form in a card
	card := container.NewPadded(formContent)
	
	// Overlay on Dark BG
	finalLayout := container.NewStack(
		mainBg,
		container.NewPadded(container.NewPadded(card)), // Double padding for "centered" feel
	)

	w.SetContent(finalLayout)
}


func showStatusView(w fyne.Window, name string) {
	// If name is "Resident User", try to get actual name
	if name == "Resident User" {
		data, err := os.ReadFile(userPath)
		if err == nil {
			var u UserInfo
			json.Unmarshal(data, &u)
			if u.DisplayName != "" {
				name = u.DisplayName
			}
		}
	}

	// === PREMIUM DARK PALETTE ===
	bgDark := color.NRGBA{R: 24, G: 24, B: 27, A: 255}         // Zinc 900
	cardBg := color.NRGBA{R: 39, G: 39, B: 42, A: 255}         // Zinc 800
	accentSuccess := color.NRGBA{R: 16, G: 185, B: 129, A: 255}// Emerald 500
	textSecondary := color.NRGBA{R: 161, G: 161, B: 170, A: 255} // Zinc 400

	// 1. App Background
	mainBg := canvas.NewRectangle(bgDark)

	// 2. Header (Branding & User)
	var brandHeader fyne.CanvasObject
	logoPath := filepath.Join("img", "Bantay-pusta.png")
	if _, err := os.Stat(logoPath); err == nil {
		img := canvas.NewImageFromFile(logoPath)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSize(140, 35))
		brandHeader = img
	} else {
		brandTitle := canvas.NewText("Bantay Pusta", accentSuccess)
		brandTitle.TextStyle = fyne.TextStyle{Bold: true}
		brandTitle.TextSize = 20
		brandHeader = brandTitle
	}

	brandSubtitle := canvas.NewText("ENTERPRISE SENTINEL", textSecondary)
	brandSubtitle.TextSize = 10
	
	userInfo := canvas.NewText(fmt.Sprintf("User: %s", name), textSecondary)
	userInfo.Alignment = fyne.TextAlignTrailing
	userInfo.TextSize = 12

	headerContent := container.NewHBox(
		container.NewVBox(brandHeader, brandSubtitle),
		layout.NewSpacer(),
		container.NewVBox(layout.NewSpacer(), userInfo, layout.NewSpacer()),
	)
	
	headerContainer := container.NewPadded(headerContent)

	// 3. Status Hero Section
	var statusVisual fyne.CanvasObject
	statusLogoPath := filepath.Join("img", "Bantay-pusta.png")
	if _, err := os.Stat(statusLogoPath); err == nil {
		img := canvas.NewImageFromFile(statusLogoPath)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSize(100, 100))
		statusVisual = img
	} else {
		shieldText := canvas.NewText("🛡️", accentSuccess)
		shieldText.TextSize = 42
		shieldText.Alignment = fyne.TextAlignCenter
		statusVisual = shieldText
	}

	statusLabel = widget.NewLabel("SYSTEM SECURE")
	statusLabel.Alignment = fyne.TextAlignCenter
	statusLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	statusDesc := canvas.NewText("All protection layers active", textSecondary)
	statusDesc.Alignment = fyne.TextAlignCenter
	statusDesc.TextSize = 12

	heroContent := container.NewVBox(
		container.NewCenter(statusVisual),
		statusLabel,
		statusDesc,
	)
	
	heroCardBg := canvas.NewRectangle(cardBg)
	heroCardBg.CornerRadius = 12
	heroCard := container.NewStack(
		heroCardBg,
		container.NewPadded(container.NewPadded(heroContent)),
	)
	heroContainer := container.NewPadded(heroCard)

	// 4. Blocked Domain List
	// Custom list item generator for better look
	sitesList = widget.NewList(
		func() int { return len(blockedSites) },
		func() fyne.CanvasObject { 
			icon := canvas.NewText("🔒", textSecondary)
			icon.TextSize = 12
			
			lbl := widget.NewLabel("loading...")
			lbl.TextStyle = fyne.TextStyle{Monospace: true}
			
			return container.NewHBox(icon, lbl)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			lbl := box.Objects[1].(*widget.Label)
			lbl.SetText(blockedSites[i])
		},
	)

	listLabel := canvas.NewText("ACTIVE BLOCKLIST", textSecondary)
	listLabel.TextSize = 12
	listLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	listContainer := container.NewBorder(
		container.NewPadded(listLabel), 
		nil, nil, nil, 
		container.NewPadded(sitesList), // Use Padded to give floating card effect
	)

	// 5. Action Buttons (Footer)
	syncIcon := widget.NewIcon(nil) // Placeholder if needed
	_ = syncIcon

	syncBtn := widget.NewButton("Sync Protection", func() {
		statusLabel.SetText("Checking Updates...")
		syncWithApi(w)
	})
	syncBtn.Importance = widget.HighImportance

	logoutBtn := widget.NewButton("Secure Logout", func() {
		dialog.ShowConfirm("Confirm Action", 
			"Disable protection and logout?\nThis will remove all security locks.",
			func(ok bool) {
				if !ok { return }

				// Start Logout Sequence
				progress := dialog.NewCustom("Deactivating...", "Please wait", container.NewVBox(
					widget.NewLabel("Removing policies & cleaning hosts..."),
					widget.NewProgressBarInfinite(),
				), w)
				progress.Show()

				go func() {
					// Stop Services
					if stopLoopChan != nil {
						close(stopLoopChan)
						stopLoopChan = nil
					}
					blocking.StopHostsWatcher()
					
					// Revert Blocking
					hostErr := blocking.ClearBlocking()
					polErr := blocking.CleanupBrowserPolicies()
					
					// Clear Data
					blockedSites = []string{}
					cfg := loadConfig()
					cfg.UserId = ""
					saveConfig(cfg)
					os.Remove(userPath)

					progress.Hide()

					if hostErr != nil || polErr != nil {
						dialog.ShowError(fmt.Errorf("Partial cleanup error. Run as Admin."), w)
					}

					d := dialog.NewInformation("Session Ended", "Protection disabled successfully.", w)
					d.SetOnClosed(func() {
						showLoginView(w)
						w.Show()
					})
					d.Show()
				}()
			}, w)
	})
	logoutBtn.Importance = widget.DangerImportance

	footerContent := container.NewVBox(
		widget.NewSeparator(),
		container.NewPadded(
			container.NewGridWithColumns(2, syncBtn, logoutBtn),
		),
	)

	// === ASSEMBLY ===
	// Use Border layout: Header (Top), Footer (Bottom), List (Center)
	// We insert Hero between Header and List by putting it in Top
	
	topSection := container.NewVBox(
		headerContainer,
		heroContainer,
	)

	content := container.NewBorder(
		topSection,
		footerContent,
		nil, nil,
		listContainer,
	)

	// Main Stack: Background + Content
	finalLayout := container.NewStack(
		mainBg,
		content,
	)

	w.SetContent(finalLayout)
}

func saveUserJson(u UserInfo) {
	data, _ := json.MarshalIndent(u, "", "  ")
	os.WriteFile(userPath, data, 0644)
}

func serviceLoop(w fyne.Window, stop chan bool) {
	cfg := loadConfig()
	fmt.Printf("Starting background loop for %s...\n", runtime.GOOS)

	ticker := time.NewTicker(MainLoopDelay)
	lastApiSync := time.Time{}

	for {
		select {
		case <-stop:
			log.Println("Service loop stopped.")
			ticker.Stop()
			return
		case <-ticker.C:
			refreshInterval := time.Duration(cfg.RefreshSeconds) * time.Second
			if refreshInterval == 0 {
				refreshInterval = DefaultRefresh
			}

			if time.Since(lastApiSync) >= refreshInterval {
				syncWithApi(w)
				lastApiSync = time.Now()
			}

			checkUserSync(&cfg)
		}
	}
}

func startProtectionServices(app fyne.App, w fyne.Window, stop chan bool) {
	log.Println("Initializing Protection Services...")
	
	// 1. Start the Instant Recovery Watcher (Anti-Tamper)
	blocking.StartHostsWatcher(func() []string {
		return blockedSites
	})

	// 2. Start the Block Monitor (Notification Server)
	notification.StartMonitor(app, stop)

	// 3. Start the Sentinel (Enterprise Grade - Kill VPNs/Bypassers)
	go blocking.StartSentinel(stop)
	
	// Initial sync
	syncWithApi(w)
}

func syncWithApi(w fyne.Window) {
	cfg := loadConfig()
	
	// 1. Double check subscription status (Background check)
	userData, _ := os.ReadFile(userPath)
	var u UserInfo
	json.Unmarshal(userData, &u)
	
	if u.Token != "" {
		sub, err := device.CheckSubscription(u.Token, u.UserId)
		if err == nil && sub != nil && !sub.HasActiveSubscription {
			log.Println("Background check: Subscription expired. Clearing protection...")
			performBackgroundLogout(w)
			return
		}
	}

	newBlocks, err := fetchBlockedSites(cfg)
	if err != nil {
		if statusLabel != nil {
			statusLabel.SetText(fmt.Sprintf("Status: Sync Error: %v", err))
		}
		return
	}

	// ENTERPRISE HARDENING: Automatically add top VPN domains to the blocklist
	// This ensures users cannot even access VPN websites to download help.
	vpnBypassers := []string{
		"nordvpn.com", "expressvpn.com", "protonvpn.com", "surfshark.com",
		"tunnelbear.com", "windscribe.com", "mullvad.net", "gethoop.com",
		"privateinternetaccess.com", "cyberghostvpn.com", "opera.com",
	}
	newBlocks = append(newBlocks, vpnBypassers...)

	blockedSites = newBlocks
	if statusLabel != nil {
		statusLabel.SetText(fmt.Sprintf("Status: Protected (%d sites)", len(blockedSites)))
	}
	if sitesList != nil {
		sitesList.Refresh()
	}
	
	// Apply blocking via hosts file (requires admin)
	hostsErr := blocking.UpdateHostsFile(blockedSites)
	policyErr := blocking.ApplyBrowserPolicies()

	if hostsErr != nil || policyErr != nil {
		log.Printf("Failed to apply protection: hostsErr=%v, policyErr=%v", hostsErr, policyErr)
		if statusLabel != nil {
			statusLabel.SetText(fmt.Sprintf("Status: Partial Protection - Run as Admin! (%d sites)", len(blockedSites)))
		}
	} else {
		log.Printf("Successfully blocked %d sites and hardened browsers", len(blockedSites))
	}
}

func performBackgroundLogout(w fyne.Window) {
	// Stop watcher
	blocking.StopHostsWatcher()
	
	// Clear hosts
	blocking.ClearBlocking()
	
	// Clear policies
	blocking.CleanupBrowserPolicies()
	
	// Reset state
	blockedSites = []string{}
	
	// Clear config
	cfg := loadConfig()
	cfg.UserId = ""
	saveConfig(cfg)
	os.Remove(userPath)
	
	// Show Alert
	dialog.ShowInformation("⚠️ Subscription Expired", 
		"Your subscription has expired.\nWebsite blocking has been disabled.\nPlease renew and login again.", 
		w)
	
	showLoginView(w)
	w.Show()
}


func loadConfig() Config {
	cfg := Config{
		ApiBaseUrl:     api.ApiBaseUrl, // Use the new centralized URL
		RefreshSeconds: 300,
	}

	data, err := os.ReadFile(configPath)
	if err == nil {
		json.Unmarshal(data, &cfg)
	} else {
		// Save default if not exists
		saveConfig(cfg)
	}
	return cfg
}

func saveConfig(cfg Config) {
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(configPath, data, 0644)
}

func fetchBlockedSites(cfg Config) ([]string, error) {
	userId := cfg.UserId
	// Try to get userId from user.json if not in config
	if userId == "" {
		userData, err := os.ReadFile(userPath)
		if err == nil {
			var u UserInfo
			json.Unmarshal(userData, &u)
			userId = u.UserId
		}
	}

	// Use the centralized endpoint structure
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

	log.Printf("API Response - Global: %d, Local: %d, UserId: %s", 
		len(apiResp.GlobalBlocks), len(apiResp.LocalBlocks), apiResp.UserId)
	log.Printf("Global blocks: %v", apiResp.GlobalBlocks)
	log.Printf("Local blocks: %v", apiResp.LocalBlocks)

	// Merge global and local blocks
	merged := append(apiResp.GlobalBlocks, apiResp.LocalBlocks...)
	log.Printf("Total merged sites: %d", len(merged))
	return merged, nil
}

func checkUserSync(cfg *Config) {
	// In a real app, we'd use fsnotify. 
	// Here we just check if config.json or user.json exists and update state.
	// This imitates the "SyncToService" flow
	userData, err := os.ReadFile(userPath)
	if err == nil {
		var u UserInfo
		if err := json.Unmarshal(userData, &u); err == nil {
			if u.UserId != cfg.UserId {
				fmt.Printf("User change detected: %s\n", u.UserId)
				cfg.UserId = u.UserId
				saveConfig(*cfg)
			}
		}
	}
}

// Stubs for Tunnel Management
func startTunnelStub() func() {
	// This would initialize utun (macOS) or tun (Linux)
	return func() {
		fmt.Println("Tunnel interface stopped.")
	}
}

func applyBlocksToTunnel(domains []string) {
	// This would update the DNS filter logic inside the TUN interface
	fmt.Printf("Tunnel now filtering %d domains\n", len(domains))
}
