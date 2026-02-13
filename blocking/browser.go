package blocking

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

// ApplyBrowserPolicies disables DNS over HTTPS to ensure hosts file is respected
func ApplyBrowserPolicies() error {
	if runtime.GOOS == "windows" {
		return applyWindowsPolicies()
	}
	// macOS and Linux Safari/Chrome usually respect hosts file better, 
	// but we can add specific policy files for them in the future if needed.
	return nil
}

// CleanupBrowserPolicies removes the policy locks
func CleanupBrowserPolicies() error {
	if runtime.GOOS == "windows" {
		return cleanupWindowsPolicies()
	}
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
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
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
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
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
