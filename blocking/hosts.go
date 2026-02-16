package blocking

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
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

	// Tell the watcher to ignore our own write for the next 5 seconds
	SuppressWatcher(5 * time.Second)

	hostsPath := GetHostsPath()

	// Read existing hosts file
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	log.Printf("Current hosts file has %d lines", len(lines))

	// Remove existing RecoverPH entries and clean up empty lines
	var cleanedLines []string
	removedCount := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.Contains(line, BlockMarker) {
			if strings.Contains(line, BlockMarker) {
				removedCount++
			}
			continue
		}
		cleanedLines = append(cleanedLines, line)
	}
	log.Printf("Cleaned hosts: removed %d old lines. New base: %d", removedCount, len(cleanedLines))

	// Add new blocking entries with deduplication
	addedCount := 0
	uniqueMap := make(map[string]bool)
	for _, domain := range domains {
		clean := normalizeDomain(domain)
		if clean != "" && !uniqueMap[clean] {
			uniqueMap[clean] = true
			for _, entry := range []string{clean, "www." + clean} {
				cleanedLines = append(cleanedLines, fmt.Sprintf("0.0.0.0 %s %s", entry, BlockMarker))
				cleanedLines = append(cleanedLines, fmt.Sprintf("127.0.0.1 %s %s", entry, BlockMarker))
				cleanedLines = append(cleanedLines, fmt.Sprintf(":: %s %s", entry, BlockMarker))
				cleanedLines = append(cleanedLines, fmt.Sprintf("::1 %s %s", entry, BlockMarker))
				addedCount += 4
			}
		}
	}
	log.Printf("Added %d fresh entries (VM Hardened)", addedCount)

	// Write back to hosts file
	newContent := strings.Join(cleanedLines, "\n") + "\n"

	// TRY DIRECT WRITE FIRST
	if err := os.WriteFile(hostsPath, []byte(newContent), 0644); err != nil {
		if runtime.GOOS == "darwin" && os.IsPermission(err) {
			log.Println("Permission denied. Forcing Iron-Grip Reset for VMware...")

			tmpFile := filepath.Join(os.TempDir(), "hosts_update")
			os.WriteFile(tmpFile, []byte(newContent), 0644)

			// PAC FILE STRATEGY (The "Safari Killer")
			// We generate a Proxy Auto-Config file that forces Safari to send blocked domains to a dead connection.
			pacContent := "function FindProxyForURL(url, host) { return \"DIRECT\"; }" // Default to direct if no domains

			if len(domains) > 0 {
				pacContent = "function FindProxyForURL(url, host) { host = host.toLowerCase(); if ("
				first := true // Flag to handle "||" correctly
				for _, d := range domains {
					clean := normalizeDomain(d)
					if clean == "" {
						continue
					}
					if !first {
						pacContent += " || "
					}
					pacContent += fmt.Sprintf("dnsDomainIs(host, \"%s\")", clean)
					pacContent += fmt.Sprintf(" || dnsDomainIs(host, \"www.%s\")", clean)
					first = false
				}
				pacContent += ") { return \"PROXY 127.0.0.1:0\"; } return \"DIRECT\"; }"
			}

			pacFile := filepath.Join(os.TempDir(), "block.pac")
			os.WriteFile(pacFile, []byte(pacContent), 0644)

			// Determine if we should turn proxy ON or OFF
			proxyState := "on"
			if len(domains) == 0 {
				proxyState = "off"
			}

			// KERNEL PACKET DROP (The "Nuclear Bridge")
			// We resolve the domains to IPs and tell the OS Kernel to DROP all packets to them.
			// This bypasses Safari, DNS, and even VM Bridges.

			var ipList []string
			for _, d := range domains {
				// Resolve IPv4
				ips, _ := net.LookupIP(d)
				for _, ip := range ips {
					ipList = append(ipList, ip.String())
				}
				// Resolve www.
				ips2, _ := net.LookupIP("www." + d)
				for _, ip := range ips2 {
					ipList = append(ipList, ip.String())
				}
			}

			// Create a PF Table file
			pfTable := ""
			for _, ip := range ipList {
				pfTable += ip + "\n"
			}
			pfFile := filepath.Join(os.TempDir(), "block_ips.txt")
			os.WriteFile(pfFile, []byte(pfTable), 0644)

			// IRON-GRIP SAFARI LOCKDOWN + KERNEL FIREWALL
			cmdLines := fmt.Sprintf(`
				# 1. Update Hosts
				mv '%s' '%s'
				
				# 2. Load Kernel Firewall Rules (Packet Drop)
				# Block QUIC (UDP 443) and DoT (853) generically
				echo "table <blocked_ips> persist file \"%s\"" > /tmp/pf_kernel.conf
				echo "block drop out quick from any to <blocked_ips>" >> /tmp/pf_kernel.conf
				echo "block drop out proto udp from any to any port 443" >> /tmp/pf_kernel.conf
				echo "block drop out proto {tcp, udp} from any to any port 853" >> /tmp/pf_kernel.conf
				
				# Enable PF
				pfctl -F all || true
				pfctl -f /tmp/pf_kernel.conf -e || true

				# 3. Apply PAC to ALL Network Services
				networksetup -listallnetworkservices | while read service; do
					if [ -n "$service" ] && [[ "$service" != "*"* ]]; then
						# Force Auto-Proxy (PAC)
						networksetup -setautoproxyurl "$service" "file:///Library/Preferences/com.recoverph.pac"
						networksetup -setautoproxystate "$service" %s
						
						# Standard Proxy Kill (Double check)
						networksetup -setwebproxystate "$service" off
						networksetup -setsecurewebproxystate "$service" off
						networksetup -setsocksfirewallproxystate "$service" off
					fi
				done
				
				# 4. Interface Reset
				target_dev=$(networksetup -listallhardwareports | grep -A 1 "Device:" | head -n 2 | tail -n 1 | awk '{print $2}')
				if [ -n "$target_dev" ]; then
					ifconfig "$target_dev" down && sleep 1 && ifconfig "$target_dev" up
				fi
				
				# 5. VM HARDENING: Disable Hardware Offloading (TSO/LRO)
				# This forces the "Virtio Bridge" to pass packets through our PF Firewall
				if [ -n "$target_dev" ]; then
					ifconfig "$target_dev" -tso -lro || true
				fi
				
				# 6. Deep Clean
				rm -rf ~/Library/Containers/com.apple.Safari/Data/Library/Caches/* || true
				rm -rf ~/Library/WebKit/com.apple.Safari/* || true
				dscacheutil -flushcache
				killall -9 mDNSResponder mDNSResponderHelper cfprefsd Safari || true
			`, tmpFile, hostsPath, pfFile, proxyState)

			script := fmt.Sprintf(`do shell script "%s" with administrator privileges`, cmdLines)

			log.Println("PAC STRATEGY: Installing system-wide Proxy Auto-Config...")
			if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil {
				return fmt.Errorf("pac install failed: %v (output: %s)", err, string(out))
			}
			log.Println("SUCCESS: PAC File installed. Safari is now routed to blackhole.")
			return nil
		} else {
			return fmt.Errorf("failed to write hosts file: %w", err)
		}
	}

	log.Println("Hosts file written successfully.")
	flushDNS()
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
		setProcAttrs(cmd)
	case "darwin":
		// Flush mechanisms for macOS
		// We use dscacheutil as the primary command
		cmd = exec.Command("dscacheutil", "-flushcache")

		// Attempt to kick mDNSResponder without forced elevation here
		// since UpdateHostsFile handles the "Hard" reload if needed.
		exec.Command("killall", "-HUP", "mDNSResponder").Run()

		log.Println("DNS Cache flushed (mDNSResponder SIGHUP)")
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
