package blocking

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

const (
	BlockMarker = "# RecoverPH Desktop"
)

// GetHostsPath returns the platform-specific hosts file path
func GetHostsPath() string {
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(os.Getenv("SystemRoot"), "System32", "drivers", "etc", "hosts")
	case "darwin":
		return "/etc/hosts"
	case "linux":
		return "/etc/hosts"
	default:
		return "/etc/hosts"
	}
}

// UpdateHostsFile modifies the hosts file to block the given domains
func UpdateHostsFile(domains []string) error {
	log.Printf("UpdateHostsFile: Updating with %d domains...", len(domains))
	
	// Tell the watcher to ignore our own write
	SuppressWatcher(true)
	
	hostsPath := GetHostsPath()

	// Read existing hosts file
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	log.Printf("Current hosts file has %d lines", len(lines))

	// Remove existing RecoverPH entries
	var cleanedLines []string
	removedCount := 0
	for _, line := range lines {
		if strings.Contains(line, BlockMarker) {
			removedCount++
			continue
		}
		cleanedLines = append(cleanedLines, line)
	}
	log.Printf("Removed %d existing RecoverPH entries", removedCount)

	// Add new blocking entries
	addedCount := 0
	for _, domain := range domains {
		cleanDomain := normalizeDomain(domain)
		if cleanDomain != "" {
			// Block main domain
			cleanedLines = append(cleanedLines, fmt.Sprintf("127.0.0.1 %s %s", cleanDomain, BlockMarker))
			// Block www variant
			cleanedLines = append(cleanedLines, fmt.Sprintf("127.0.0.1 www.%s %s", cleanDomain, BlockMarker))
			addedCount += 2
		}
	}
	log.Printf("Added %d new blocking entries", addedCount)

	// Write back to hosts file
	newContent := strings.Join(cleanedLines, "\n")
	if err := os.WriteFile(hostsPath, []byte(newContent), 0644); err != nil {
		log.Printf("CRITICAL: Failed to write hosts file: %v", err)
		return fmt.Errorf("failed to write hosts file: %w", err)
	}
	log.Println("Hosts file written successfully")

	// Flush DNS cache
	if err := flushDNS(); err != nil {
		log.Printf("Warning: failed to flush DNS: %v", err)
	}

	return nil
}

// ClearBlocking specifically removes all RecoverPH entries from the hosts file
func ClearBlocking() error {
	log.Println("ClearBlocking: Force removing all entries...")
	return UpdateHostsFile([]string{})
}

// normalizeDomain cleans up a domain string
func normalizeDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "www.")
	
	// Remove path, query, etc
	if idx := strings.Index(domain, "/"); idx != -1 {
		domain = domain[:idx]
	}
	if idx := strings.Index(domain, ":"); idx != -1 {
		domain = domain[:idx]
	}
	
	return strings.ToLower(strings.TrimSpace(domain))
}

// flushDNS flushes the system DNS cache
func flushDNS() error {
	var cmd *exec.Cmd
	
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("ipconfig", "/flushdns")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	case "darwin":
		cmd = exec.Command("dscacheutil", "-flushcache")
	case "linux":
		// Linux varies, try systemd-resolve
		cmd = exec.Command("systemd-resolve", "--flush-caches")
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("flush DNS failed: %w (output: %s)", err, string(output))
	}

	return nil
}
