package blocking

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// ApplyBrowserPolicies disables DNS over HTTPS to ensure hosts file is respected
func ApplyBrowserPolicies() error {
	if runtime.GOOS == "windows" {
		return applyWindowsPolicies()
	}
	if runtime.GOOS == "darwin" {
		return applyMacPolicies()
	}
	return nil
}

// CleanupBrowserPolicies removes the policy locks
func CleanupBrowserPolicies() error {
	if runtime.GOOS == "windows" {
		return cleanupWindowsPolicies()
	}
	if runtime.GOOS == "darwin" {
		return cleanupMacPolicies()
	}
	return nil
}

func applyMacPolicies() error {
	// macOS uses 'defaults write' to set browser policies
	// Chrome and Edge respect these values to disable DoH
	commands := [][]string{
		{"defaults", "write", "com.google.Chrome", "DnsOverHttpsMode", "-string", "off"},
		{"defaults", "write", "com.microsoft.Edge", "DnsOverHttpsMode", "-string", "off"},
	}

	for _, cmdStr := range commands {
		exec.Command(cmdStr[0], cmdStr[1:]...).Run()
	}

	// Disable System-Wide "Limit IP Address Tracking" (Proxy Bypass)
	// AND Enforce DNS on ALL interfaces recursively
	HardenedInterfaces()

	// Safari Hardening: Disable "Hide IP Address" & Advanced Tracking Protection
	// This specifically targets macOS Sonoma's new privacy features
	safariCommands := [][]string{
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddress", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddressFromTrackers", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "CanaryPrivacyHideIPAddress", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "AdvancedTrackingProtectionStatus", "-int", "0"},
		{"defaults", "write", "com.apple.Safari", "PrivacyAdvancedTrackingAndFingerprintingProtection", "-int", "0"},
		{"defaults", "write", "com.apple.Safari.SandboxBroker", "DisablePrivateRelay", "-string", "true"},
	}

	for _, cmdStr := range safariCommands {
		exec.Command(cmdStr[0], cmdStr[1:]...).Run()
	}

	// Force Safari and its background "ghost" processes to die
	// Sonoma uses multiple networking services that must be killed together
	exec.Command("killall", "-HUP", "cfprefsd").Run()
	exec.Command("killall", "Safari").Run()
	exec.Command("killall", "com.apple.Safari.SafeBrowsing.Service").Run()
	exec.Command("killall", "com.apple.WebKit.Networking").Run()
	exec.Command("killall", "networkserviceproxy").Run()

	// Start a background enforcement loop if not already running
	startBackgroundEnforcement()

	log.Println("Applied Mac Browser Policies (Sonoma Hardened)")
	return nil
}

var (
	enforcementStarted bool
	ProtectionActive   bool
)

func startBackgroundEnforcement() {
	ProtectionActive = true
	if enforcementStarted {
		return
	}
	enforcementStarted = true

	go func() {
		log.Println("Background Enforcement: Starting persistent interface lock...")
		for {
			time.Sleep(60 * time.Second)
			if !ProtectionActive {
				log.Println("Background Enforcement: Protection inactive, pausing loop.")
				continue
			}
			HardenedInterfaces()
		}
	}()
}

// HardenedInterfaces scans all network services and locks them down
func HardenedInterfaces() {
	if runtime.GOOS != "darwin" {
		return
	}

	// List all services (Wi-Fi, Ethernet, VPNs, etc.)
	output, _ := exec.Command("networksetup", "-listallnetworkservices").Output()
	services := strings.Split(string(output), "\n")

	for _, service := range services {
		cleanService := strings.TrimSpace(service)
		// Skip empty lines or services with '*' (disabled/special)
		if cleanService == "" || strings.Contains(cleanService, "*") {
			continue
		}

		// 1. Force DNS to Cloudflare Family (Blocks Gambling/Malware at network level)
		exec.Command("networksetup", "-setdnsservers", cleanService, "1.1.1.3", "1.0.0.3", "2606:4700:4700::1113").Run()

		// 2. Disable Tracker Blocking (which is actually an Apple Proxy)
		exec.Command("networksetup", "-settrackerblocking", cleanService, "off").Run()

		// 3. Disable Proxy Auto-Config unless our app set it (safety first)
		// networksetup -setautoproxystate "$service" off
	}
}

func cleanupMacPolicies() error {
	commands := [][]string{
		{"defaults", "delete", "com.google.Chrome", "DnsOverHttpsMode"},
		{"defaults", "delete", "com.microsoft.Edge", "DnsOverHttpsMode"},
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddress", "-bool", "true"},
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddressFromTrackers", "-bool", "true"},
	}

	for _, cmdStr := range commands {
		// Ignore error if key doesn't exist
		exec.Command(cmdStr[0], cmdStr[1:]...).Run()
	}

	// Restore Default DNS (Empty = DHCP Default)
	interfaces, _ := exec.Command("networksetup", "-listallnetworkservices").Output()
	for _, dev := range strings.Split(string(interfaces), "\n") {
		cleanDev := strings.TrimSpace(dev)
		if cleanDev != "" && !strings.Contains(cleanDev, "*") {
			exec.Command("networksetup", "-setdnsservers", cleanDev, "Empty").Run()
		}
	}

	log.Println("Cleaned up Mac Browser Policies")
	return nil
}

func applyWindowsPolicies() error {
	// Policies for Chrome, Edge, and Firefox
	commands := [][]string{
		{"reg", "add", "HKLM\\SOFTWARE\\Policies\\Google\\Chrome", "/v", "DnsOverHttpsMode", "/t", "REG_SZ", "/d", "off", "/f"},
		{"reg", "add", "HKLM\\SOFTWARE\\Policies\\Microsoft\\Edge", "/v", "DnsOverHttpsMode", "/t", "REG_SZ", "/d", "off", "/f"},
		{"reg", "add", "HKLM\\SOFTWARE\\Policies\\Mozilla\\Firefox", "/v", "DNSOverHTTPS", "/t", "REG_DWORD", "/d", "0", "/f"},
	}

	for _, cmdStr := range commands {
		cmd := exec.Command(cmdStr[0], cmdStr[1:]...)
		setProcAttrs(cmd)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to apply policy %v: %w (output: %s)", cmdStr, err, string(output))
		}
	}
	log.Println("Applied Browser Policies (DoH Disabled)")
	return nil
}

func cleanupWindowsPolicies() error {
	// Remove the policy keys
	commands := [][]string{
		{"reg", "delete", "HKLM\\SOFTWARE\\Policies\\Google\\Chrome", "/v", "DnsOverHttpsMode", "/f"},
		{"reg", "delete", "HKLM\\SOFTWARE\\Policies\\Microsoft\\Edge", "/v", "DnsOverHttpsMode", "/f"},
		{"reg", "delete", "HKLM\\SOFTWARE\\Policies\\Mozilla\\Firefox", "/v", "DNSOverHTTPS", "/f"},
	}

	for _, cmdStr := range commands {
		// We ignore error here because the key might already be gone
		cmd := exec.Command(cmdStr[0], cmdStr[1:]...)
		setProcAttrs(cmd)
		cmd.Run()
	}
	log.Println("Cleaned up Browser Policies")
	return nil
}

// CheckAdmin returns true if running with administrative privileges
func CheckAdmin() bool {
	if runtime.GOOS == "windows" {
		_, err := os.Open("\\\\.\\PHYSICALDRIVE0")
		return err == nil
	}
	return os.Geteuid() == 0
}
