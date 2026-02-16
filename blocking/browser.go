package blocking

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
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
	// This hits the Ethernet/Wi-Fi adapters directly
	interfaces, _ := exec.Command("networksetup", "-listallnetworkservices").Output()
	for _, dev := range strings.Split(string(interfaces), "\n") {
		cleanDev := strings.TrimSpace(dev)
		if cleanDev != "" && !strings.Contains(cleanDev, "*") {
			// Disable bypass mechanisms
			exec.Command("networksetup", "-settrackerblocking", cleanDev, "off").Run()

			// ENFORCE NETWORK FILTER: Set DNS to Cloudflare Family (Blocks Gambling/Malware)
			// This works even if the hosts file is bypassed!
			log.Printf("Network Hardening: Enforcing DNS Filter on %s", cleanDev)
			exec.Command("networksetup", "-setdnsservers", cleanDev, "1.1.1.3", "1.0.0.3", "2606:4700:4700::1113").Run()
		}
	}

	// Safari Hardening: Disable "Hide IP Address" (Privacy Relay)
	// This forces Safari to use the system hosts file instead of Apple's proxy
	safariCommands := [][]string{
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddress", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "PrivacyHideIPAddressFromTrackers", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "CanaryPrivacyHideIPAddress", "-bool", "false"},
		{"defaults", "write", "com.apple.Safari", "AdvancedTrackingProtectionStatus", "-int", "0"},
	}

	for _, cmdStr := range safariCommands {
		exec.Command(cmdStr[0], cmdStr[1:]...).Run()
	}

	// Force Safari and the OS to reload preferences
	exec.Command("killall", "-HUP", "cfprefsd").Run()

	// Force Safari to restart so it picks up the new "No Proxy" policy
	exec.Command("killall", "Safari").Run()

	log.Println("Applied Mac Browser Policies (Auto-Hardened Safari & DoH)")
	return nil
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
