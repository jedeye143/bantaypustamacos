package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"siteblocker/api"
	"siteblocker/auth"
	"siteblocker/blocking"
	"siteblocker/device"
	"siteblocker/notification"
	"sort"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx         context.Context
	currentUser *UserInfo
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("CRITICAL RECOVERY: App encountered a panic: %v", r)
		}
	}()
	a.ctx = ctx
	log.Println("Wails app started")

	// Start always-on notification monitor
	if stopLoopChan != nil {
		safeClose(stopLoopChan)
	}
	stopLoopChan = make(chan bool)

	notification.StartMonitor(func(domain string) {
		runtime.EventsEmit(ctx, "site-blocked", domain)
		runtime.WindowShow(ctx)
	}, stopLoopChan)

	// Check if already logged in and subscription is active
	cfg := loadConfig()
	if cfg.UserId != "" {
		userDataBytes, err := os.ReadFile(userPath)
		if err == nil {
			var u UserInfo
			json.Unmarshal(userDataBytes, &u)
			if u.Token != "" {
				a.currentUser = &u // Set in-memory session

				// Force initial sync
				syncWithApiWails(a, true)

				go a.startProtectionServicesWails(stopLoopChan)
				go a.serviceLoopWails(stopLoopChan)
			}
		}
	}
}

func safeClose(ch chan bool) {
	select {
	case <-ch:
		// already closed
	default:
		close(ch)
	}
}

// Login handles user authentication
func (a *App) Login(email, password string) map[string]interface{} {
	log.Printf("Login: Attempting for %s", email)

	// Step 1: Authenticate
	user, err := auth.Login(email, password)
	if err != nil {
		log.Printf("Login: Auth failed: %v", err)
		return map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Authentication failed: %v", err),
		}
	}
	log.Printf("Login: Auth success for user %s", user.Id)

	// Step 2: Verify subscription
	sub, err := device.CheckSubscription(user.Token, user.Id)
	if err != nil || sub == nil || !sub.HasActiveSubscription {
		log.Printf("Login: Subscription check failed or inactive: %v", err)
		return map[string]interface{}{
			"success": false,
			"error":   "Subscription expired or invalid.",
		}
	}
	log.Printf("Login: Subscription active (Plan: %s)", sub.PlanType)

	// Step 3: Check device registration
	mid := getMachineId()
	log.Printf("Login: Local machine ID: %s", mid)
	isRegistered, err := device.IsDeviceRegistered(user.Token, mid)
	if err != nil {
		log.Printf("Login: Warning - could not check registration: %v", err)
	}

	if !isRegistered {
		log.Println("Login: Device not registered. Checking limits...")
		// Step 4: Check device limit
		limit, err := device.CheckDeviceLimit(user.Token)
		if err != nil || !limit.CanAddDevice {
			log.Printf("Login: Device limit check failed: %v (CanAdd: %v)", err, limit.CanAddDevice)
			return map[string]interface{}{
				"success": false,
				"error":   "Device limit reached or check failed.",
			}
		}

		log.Println("Login: Registering current device...")
		// Step 5: Auto-register device for better UX flow
		err = device.AddDevice(user.Token, mid, "1.0.0")
		if err != nil {
			log.Printf("Login: Warning - device registration failed: %v", err)
		}
	} else {
		log.Println("Login: Device already registered.")
	}

	// Step 6: Save config and user data
	cfg := loadConfig()
	cfg.UserId = user.Id
	saveConfig(cfg)

	userData := UserInfo{
		UserId:      user.Id,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Token:       user.Token,
	}
	a.currentUser = &userData // Set in-memory session
	saveUserJson(userData)

	// Step 7: Restart protection services ASYNC to avoid UI hang
	if stopLoopChan != nil {
		safeClose(stopLoopChan)
	}
	stopLoopChan = make(chan bool)

	// Process heavy lifting in background so UI can transition
	go func() {
		// Small delay to let UI finish transition
		time.Sleep(2 * time.Second)
		syncWithApiWails(a, true)
		go a.startProtectionServicesWails(stopLoopChan)
		go a.serviceLoopWails(stopLoopChan)
	}()

	return map[string]interface{}{
		"success": true,
		"user": map[string]string{
			"name":  user.DisplayName,
			"email": user.Email,
		},
	}
}

// StartSocialLogin opens the browser for auth and starts polling
func (a *App) StartSocialLogin() {
	// 1. Open Browser (using the URL from your centralized config)
	openBrowser(api.WebAppUrls.Login)

	// 2. Start Polling logic (vibe-checking user.json)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				data, err := os.ReadFile(userPath)
				if err == nil {
					var u UserInfo
					if err := json.Unmarshal(data, &u); err == nil && u.UserId != "" && u.Token != "" {
						// Found credentials! Update config and trigger UI
						cfg := loadConfig()
						cfg.UserId = u.UserId
						saveConfig(cfg)

						if stopLoopChan != nil {
							close(stopLoopChan)
						}
						stopLoopChan = make(chan bool)

						// Async start to prevent network hiccup from freezing UI
						go func() {
							time.Sleep(2 * time.Second)
							a.startProtectionServicesWails(stopLoopChan)
							a.serviceLoopWails(stopLoopChan)
						}()

						// Tell Frontend to refresh
						runtime.EventsEmit(a.ctx, "logged-in")
						return
					}
				}
			}
		}
	}()
}

// Logout handles user logout
func (a *App) Logout() {
	log.Println("Logout: Cleaning up state...")
	if stopLoopChan != nil {
		safeClose(stopLoopChan)
		stopLoopChan = nil
	}

	blocking.StopHostsWatcher()
	blocking.ProtectionActive = false
	blocking.ClearBlocking()
	blocking.CleanupBrowserPolicies()

	blockedSites = []string{}
	a.currentUser = nil // Clear in-memory session
	cfg := loadConfig()
	cfg.UserId = ""
	saveConfig(cfg)
	os.Remove(userPath)

	log.Println("Logout: Success")
	runtime.EventsEmit(a.ctx, "logged-out")
}

// GetStatus returns current protection status
func (a *App) GetStatus() map[string]interface{} {
	// Prioritize in-memory session for instant UI feedback
	var statusUser *UserInfo = a.currentUser

	// Fallback to file if memory is empty
	if statusUser == nil {
		cfg := loadConfig()
		if cfg.UserId != "" {
			data, _ := os.ReadFile(userPath)
			var u UserInfo
			if err := json.Unmarshal(data, &u); err == nil && u.UserId != "" {
				a.currentUser = &u
				statusUser = &u
			}
		}
	}

	var name string
	loggedIn := false
	if statusUser != nil {
		name = statusUser.DisplayName
		loggedIn = true
	}

	return map[string]interface{}{
		"loggedIn":     loggedIn,
		"userName":     name,
		"blockedSites": blockedSites,
		"blockedCount": len(blockedSites),
	}
}

// SyncProtection manually triggers a sync
func (a *App) SyncProtection() {
	syncWithApiWails(a, true)
}

func (a *App) startProtectionServicesWails(stop chan bool) {
	log.Println("Initializing Protection Services...")
	blocking.StartHostsWatcher(func() []string {
		return blockedSites
	})

	// ENTERPRISE V30: Wails-based Block Notification
	// When Sentinel blocks a site, we tell the Frontend to show the "Blocked" screen
	go blocking.StartSentinel(stop, func(domain string) {
		log.Printf("🚫 BLOCKED: %s. Triggering Wails Popup...", domain)
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "site_blocked", domain)
			runtime.WindowShow(a.ctx)
			runtime.WindowSetAlwaysOnTop(a.ctx, true)
			// Reset AlwaysOnTop after a few seconds so user can switch away if needed
			// (Optional, but good UX)
		}
	})
}

func (a *App) serviceLoopWails(stop chan bool) {
	for {
		select {
		case <-stop:
			log.Println("Service loop stopped.")
			return
		default:
			syncWithApiWails(a, false) // Periodic syncs can use Smart Sync
			time.Sleep(10 * time.Second)
		}
	}
}

func syncWithApiWails(a *App, force bool) {
	userDataBytes, err := os.ReadFile(userPath)
	if err != nil {
		log.Printf("syncWithApiWails: CRITICAL - Could not read user.json at %s: %v", userPath, err)
		return
	}
	var u UserInfo
	if err := json.Unmarshal(userDataBytes, &u); err != nil {
		log.Printf("syncWithApiWails: Error unmarshaling user.json: %v", err)
		return
	}

	if u.Token == "" {
		log.Println("syncWithApiWails: Warning - User token is empty")
		return
	}

	// Step 1: Check Subscription
	sub, err := device.CheckSubscription(u.Token, u.UserId)
	if err == nil && sub != nil && !sub.HasActiveSubscription {
		log.Println("Subscription check: EXPIRED. Force logging out...")
		if a != nil {
			a.Logout()
		}
		return
	}

	// Step 2: Sync Sites
	cfg := loadConfig()
	newBlocks, err := fetchBlockedSites(cfg)
	if err != nil {
		log.Printf("Sync error: %v", err)
		return
	}

	// ENTERPRISE HARDENING: Automatically add top VPN and Privacy domains to the blocklist
	vpnBypassers := []string{
		"nordvpn.com", "expressvpn.com", "protonvpn.com", "surfshark.com",
		"tunnelbear.com", "windscribe.com", "mullvad.net", "gethoop.com",
		"privateinternetaccess.com", "cyberghostvpn.com", "opera.com",
		// macOS/Safari Bypass Domains (Total Lockdown of Apple Privacy Infrastructure)
		"mask.apple-dns.net", "mask-h2.icloud-query.net", "mask.icloud.com",
		"mask-api.icloud.com", "mask-tca.icloud.com", "mask-canary.icloud.com",
		"mask-h2.apple-dns.net", "mask-tca.apple-dns.net", "mask-api.apple-dns.net",
		"dns.apple.com", "doh.dns.apple.com", "gateway.icloud.com",
		// Major DoH Providers
		"dns.google", "dns.cloudflare.com", "cloudflare-dns.com", "dns.quad9.net",
	}
	newBlocks = append(newBlocks, vpnBypassers...)
	sort.Strings(newBlocks)

	// SMART SYNC: Only update if the list has actually changed
	if !force && len(newBlocks) == len(blockedSites) {
		unchanged := true
		for i := range newBlocks {
			if newBlocks[i] != blockedSites[i] {
				unchanged = false
				break
			}
		}
		if unchanged {
			log.Println("Sync: No changes detected. Skipping hosts update.")
			return
		}
	}

	log.Printf("Sync: Changes detected! Updating %d sites...", len(newBlocks))

	// Check cooldown (don't spam popups in VM)
	if time.Since(lastSyncFailure) < 1*time.Minute {
		log.Println("Sync: Skipping update due to recent failure (cooldown active).")
		return
	}

	if err := blocking.UpdateHostsFile(newBlocks); err != nil {
		log.Printf("Sync: Failed to update hosts file: %v. Entering 60s cooldown.", err)
		lastSyncFailure = time.Now()
		return
	}

	lastSyncFailure = time.Time{} // Reset on success

	// Commitment: Only update memory if the OS change was successful
	blockedSites = newBlocks
	blocking.ApplyBrowserPolicies()

	log.Printf("Sync Success: Protected with %d domains", len(blockedSites))
}

// CheckBlocking allows the UI to verify if a domain is correctly blocked in the OS
func (a *App) CheckBlocking() map[string]interface{} {
	if len(blockedSites) == 0 {
		return map[string]interface{}{"success": false, "error": "No sites in blocklist"}
	}

	testDomain := blockedSites[0]
	// dscacheutil is the authoritative way to check actual OS resolution on macOS
	cmd := exec.Command("dscacheutil", "-q", "host", "-a", "name", testDomain)
	output, _ := cmd.CombinedOutput()
	outStr := string(output)

	// If it contains loopback addresses, it's blocked in the OS
	isBlocked := strings.Contains(outStr, "0.0.0.0") ||
		strings.Contains(outStr, "127.0.0.1") ||
		strings.Contains(outStr, "::")

	return map[string]interface{}{
		"success":   true,
		"isBlocked": isBlocked,
		"domain":    testDomain,
		"rawOutput": outStr,
	}
}
