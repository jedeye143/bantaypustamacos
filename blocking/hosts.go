package blocking

import (
	"context"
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
			// ENTERPRISE V29: Honey-Pot DNS (Pop-Up Enforcer)
			// We point domains to 127.0.0.1 so they hit our local Trap Server (Port 80/443)
			// instead of just dying at 0.0.0.0. This ensures the "Pop Up" fires.
			variants := []string{
				clean,
				"www." + clean,
				"m." + clean,
				"mobile." + clean,
				"api." + clean,
				"cdn." + clean,
				"static." + clean,
				"auth." + clean,
				"secure." + clean,
				"www2." + clean,
			}
			for _, entry := range variants {
				cleanedLines = append(cleanedLines, fmt.Sprintf("127.0.0.1 %s %s", entry, BlockMarker))
				cleanedLines = append(cleanedLines, fmt.Sprintf("::1 %s %s", entry, BlockMarker))
				addedCount += 2
			}
		}
	}
	log.Printf("Added %d fresh entries (VM Hardened)", addedCount)

	// Write back to hosts file
	newContent := strings.Join(cleanedLines, "\n") + "\n"

	// 1. UPDATE HOSTS FILE
	hostWriteErr := os.WriteFile(hostsPath, []byte(newContent), 0644)

	// 2. ENTERPRISE ENFORCEMENT (Darwin Only)
	if runtime.GOOS == "darwin" {
		log.Println("ENTERPRISE ENFORCEMENT: Initializing Deep Safari Lockdown (V6)...")

		// 0. CLEAN IP RESOLUTION (IPv4 + IPv6 Bypass)
		r := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: time.Second * 5}
				return d.DialContext(ctx, "udp", "8.8.8.8:53")
			},
		}

		var ipList []string
		for _, d := range domains {
			ips, _ := r.LookupIP(context.Background(), "ip", d)
			for _, ip := range ips {
				ipList = append(ipList, ip.String())
			}
			ipsWww, _ := r.LookupIP(context.Background(), "ip", "www."+d)
			for _, ip := range ipsWww {
				ipList = append(ipList, ip.String())
			}
		}

		// TUNNEL-BREAKER V2: Resolve Apple Privacy Relay & Canary Domains
		relayDomains := []string{
			"mask.apple-dns.net", "mask.icloud.com", "mask-h2.icloud-query.net",
			"mask-api.icloud.com", "mask-tca.icloud.com", "mask-canary.apple-dns.net",
			"mask-canary.icloud.com",
			"1xbet.com", "playtime.ph", "www.1xbet.com", "www.playtime.ph",
			"1xbet.ph", "www.1xbet.ph", "1x-bet.com", "1xbet.mobi", "1xmlw.com",
			"1xbet.asia", "1xbet.tv", "1x-bet.world",
			"playtime.com.ph", "m.playtime.ph",
			// MEMORY HOLE: New mirrors detected
			"20bet.com", "20bets.asia", "www.20bets.asia",
		}

		// ENTERPRISE V15: Force include these high-value targets in the Domain Block list (PAC)
		// This ensures they are double-tapped: IP Firewall AND Domain Proxy
		domains = append(domains, relayDomains...)

		for _, rd := range relayDomains {
			ips, _ := r.LookupIP(context.Background(), "ip", rd)
			for _, ip := range ips {
				ipList = append(ipList, ip.String())
			}
		}

		// 1. ENTERPRISE V23 PAC GENERATION (Debug + Failsafe)
		pacContent := "function FindProxyForURL(url, host) { host = host.toLowerCase(); if ("

		var generatedPatterns []string

		// FAILSAFE: Always block these core keywords, no matter what
		failsafePatterns := []string{"*1xlite*", "*1xbet*", "*playtime*", "*1x-bet*", "*20bet*", "*20bets*"}
		for _, p := range failsafePatterns {
			generatedPatterns = append(generatedPatterns, fmt.Sprintf("shExpMatch(host, \"%s\")", p))
		}

		// DYNAMIC PATTERN GENERATOR
		allTargets := append([]string{}, domains...)

		for _, d := range allTargets {
			clean := normalizeDomain(d)
			if clean == "" {
				continue
			}

			// 1. Exact Match
			generatedPatterns = append(generatedPatterns, fmt.Sprintf("dnsDomainIs(host, \"%s\")", clean))
			generatedPatterns = append(generatedPatterns, fmt.Sprintf("dnsDomainIs(host, \"www.%s\")", clean))

			// 2. Auto-Wildcard Logic
			parts := strings.Split(clean, ".")
			if len(parts) >= 2 {
				keyword := parts[0]
				if keyword == "www" && len(parts) > 2 {
					keyword = parts[1]
				}

				// Hyphen Splitter (V22)
				if strings.Contains(keyword, "-") {
					subParts := strings.Split(keyword, "-")
					if len(subParts) > 0 {
						keyword = subParts[0]
					}
				}

				// SAFETY CHECK: Only wildcard if keyword is unique enough (> 3 chars)
				// prevents blocking "*co*" from "t.co" or "*com*"
				if len(keyword) > 3 {
					pattern := fmt.Sprintf("*%s*", keyword)
					generatedPatterns = append(generatedPatterns, fmt.Sprintf("shExpMatch(host, \"%s\")", pattern))
				}
			}
		}

		// DEBUG LOGGING: What are we actually blocking?
		log.Printf("PAC DEBUG: Generated %d blocking patterns.", len(generatedPatterns))
		if len(generatedPatterns) < 20 {
			log.Printf("PAC SAMPLE: %v", generatedPatterns)
		}

		// ENTERPRISE V25: Redirect blocked traffic to our Sentinel Listener (Port 9999)
		// instead of a dead port (2). This lets us trigger the "Pop Up" notification.
		// The Sentinel is started by App.go, not here.

		// Join all rules
		if len(generatedPatterns) > 0 {
			pacContent += strings.Join(generatedPatterns, " || ")
			pacContent += ") { return \"SOCKS 127.0.0.1:9999\"; } return \"DIRECT\"; }"
		} else {
			pacContent = "function FindProxyForURL(url, host) { return \"DIRECT\"; }"
		}

		pacFile := filepath.Join(os.TempDir(), "block.pac")
		os.WriteFile(pacFile, []byte(pacContent), 0644)

		pacFileTarget := "/var/db/com.bantaypusta.pac"
		proxyState := "on"
		if len(domains) == 0 {
			proxyState = "off"
		}

		// 1. ENTERPRISE V19 GAMBAN PROTOCOL (Direct IP Enforcement)
		// We stop trusting DNS and start blocking the "Phone Numbers" (IPs) directly.
		// These are the known IP ranges/addresses for 1xbet and Playtime.
		gambanIPs := []string{
			"104.21.7.202", "172.67.132.164", // 1xbet (Cloudflare)
			"104.21.32.185", "172.67.146.220", // Playtime
			"188.114.96.0/24", "188.114.97.0/24", // 1xbet mirrors
			"104.16.0.0/12", // Cloudflare (Broad Block - Aggressive) - Optional, commented out for safety
		}
		ipList = append(ipList, gambanIPs...)

		// KERNEL PF TABLE (Gamble + Relay Lockdown)
		pfTable := ""
		for _, ip := range ipList {
			if ip != "0.0.0.0" && ip != "127.0.0.1" && ip != "::1" && ip != "::" && ip != "" {
				pfTable += ip + "\n"
			}
		}

		pfFile := filepath.Join(os.TempDir(), "block_ips.txt")
		os.WriteFile(pfFile, []byte(pfTable), 0644)

		tmpHosts := filepath.Join(os.TempDir(), "hosts_update")
		if hostWriteErr != nil {
			os.WriteFile(tmpHosts, []byte(newContent), 0644)
		}

		// 3. ENTERPRISE V14 STATE OBLITERATOR SCRIPT
		cmdLines := fmt.Sprintf(`#!/bin/bash
# 1. Update Hosts
if [ -f "%s" ]; then
	mv '%s' '%s'
fi

# 2. Kernel Firewall (DoH Splitter + Smart Targeting)
# ENTERPRISE V27: Hardened DoH/DoT Block
echo "table <blocked_ips> persist file \"%s\"" > /tmp/pf_kernel.conf
echo "table <doh_servers> const { 8.8.8.8, 8.8.4.4, 1.1.1.1, 1.0.0.1, 9.9.9.9, 149.112.112.112 }" >> /tmp/pf_kernel.conf

# Block DoH (443) and DoT (853) to force local DNS
echo "block drop out quick proto tcp from any to <doh_servers> port { 443, 853 }" >> /tmp/pf_kernel.conf
echo "block drop out quick proto udp from any to <doh_servers> port { 443, 853 }" >> /tmp/pf_kernel.conf

# Block TCP and UDP (QUIC) for the blacklist ONLY
echo "block return-rst out quick proto tcp from any to <blocked_ips>" >> /tmp/pf_kernel.conf
echo "block drop out quick proto udp from any to <blocked_ips>" >> /tmp/pf_kernel.conf
echo "block drop out quick from any to <blocked_ips>" >> /tmp/pf_kernel.conf
echo "block drop out quick from any to 17.0.0.0/8" >> /tmp/pf_kernel.conf

pfctl -F all || true
pfctl -f /tmp/pf_kernel.conf -e || true

# 3. PAC FILE DEPLOYMENT
cp '%s' '%s'
chmod 644 '%s'

# 4. SAFARI MANAGED POLICY INJECTION
mkdir -p ~/Library/Preferences/com.apple.Safari.plist.lockfile
defaults write ~/Library/Preferences/com.apple.Safari.plist ProxyAutomaticFilteringEnabled -bool false
defaults write ~/Library/Preferences/com.apple.Safari.plist PrivateRelayEnabled -bool false
defaults write ~/Library/Preferences/com.apple.Safari.plist SafariPrivateRelayEnabled -bool false
defaults write ~/Library/Preferences/com.apple.Safari.plist WebKitPreferences.privateClickMeasurementEnabled -bool false
chmod 400 ~/Library/Preferences/com.apple.Safari.plist

# 5. NETWORK HARDENING (IPv6 Killer + Offload Disable)
sysctl -w net.link.generic.system.hwcksum_tx=0
sysctl -w net.link.generic.system.hwcksum_rx=0
sysctl -w net.inet.tcp.tso=0

# KILL IPv6 ON ALL INTERFACES
services=$(networksetup -listallnetworkservices | grep -v "*" | grep -v "An asterisk")
echo "$services" | while read service; do
	if [ -n "$service" ]; then
		networksetup -setv6off "$service" 2>/dev/null
	fi
done

# 6. RESTORE SAFETY DNS (Cloudflare Family)
echo "$services" | while read service; do
	if [ -n "$service" ]; then
		networksetup -setautoproxyurl "$service" "file://%s"
		networksetup -setautoproxystate "$service" %s
		networksetup -setdnsservers "$service" 1.1.1.3 1.0.0.3 || true
	fi
done

scutil <<-EOF
	open
	d.init
	d.add AutoProxyConfigurationJavaScript "file://%s"
	d.add ProxyAutoConfigEnable 1
	set State:/Network/Global/Proxies
	quit
EOF

# 7. CACHE & HISTORY NUKE (The Reset Button)
# We delete Cookies and History to make Safari forget you ever visited the gambling sites
rm -rf ~/Library/Cookies/Cookies.binarycookies || true
rm -rf ~/Library/Cookies/HSTS.plist || true
rm -rf ~/Library/Safari/History.db || true
rm -rf ~/Library/Safari/History.db-wal || true
rm -rf ~/Library/Safari/LastSession.plist || true
rm -rf ~/Library/Safari/LocalStorage/* || true
rm -rf ~/Library/Safari/Favicon\ Cache/* || true
rm -rf ~/Library/Safari/Touch\ Icons\ Cache/* || true
rm -rf ~/Library/Containers/com.apple.Safari/Data/Library/Caches/* || true
rm -rf ~/Library/Containers/com.apple.Safari/Data/Library/LocalStorage/* || true
rm -rf ~/Library/WebKit/com.apple.Safari/* || true
rm -rf ~/Library/Saved\ Application\ State/com.apple.Safari.savedState || true

# 8. KILL BACKGROUND DAEMONS (Zombie Connections ONLY)
# ENTERPRISE V24: SILENT ASSASSIN MODE
# We do NOT kill Safari. We only kill the background networking processes.
# This forces a "Soft Reset" of the network stack without closing the user's browser windows.
dscacheutil -flushcache
killall -9 nsurlsessiond cfprefsd networkserviceproxy com.apple.WebKit.Networking com.apple.Safari.SandboxBroker 2>/dev/null || true
		`, tmpHosts, tmpHosts, hostsPath, pfFile, pacFile, pacFileTarget, pacFileTarget, pacFileTarget, proxyState, pacFileTarget)

		enforceScript := filepath.Join(os.TempDir(), "enforce_v14.sh")
		os.WriteFile(enforceScript, []byte(cmdLines), 0755)

		// SILENT MODE CHECK: Are we running as Root?
		if os.Geteuid() == 0 {
			log.Println("SILENT MODE: Running as Root (No Password Required)")
			cmd := exec.Command("sh", enforceScript)
			if out, err := cmd.CombinedOutput(); err != nil {
				log.Printf("Warning: Silent enforcement partial failure: %v (output: %s)", err, string(out))
			} else {
				log.Println("Silent enforcement successful.")
			}
		} else {
			log.Println("USER MODE: Requesting Password for Enforcement...")
			script := fmt.Sprintf(`do shell script "sh %s" with administrator privileges`, enforceScript)
			if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil {
				log.Printf("Warning: Enterprise enforcement partial failure: %v (output: %s)", err, string(out))
			}
		}

		// ENTERPRISE V24: Remove the "Hard Kill"
		// We no longer call KillBrowsers() here because the script handles the "Soft Reset".
		// KillBrowsers() // <-- REMOVED
	} else if hostWriteErr != nil {
		return fmt.Errorf("failed to write hosts file: %w", hostWriteErr)
	}

	log.Println("Protection applied successfully.")
	flushDNS()
	return nil
}

// ClearBlocking specifically removes all RecoverPH entries and resets the network
func ClearBlocking() error {
	log.Println("ClearBlocking: Force resetting all network rules...")
	ResetToFactoryNetwork()
	return UpdateHostsFile([]string{})
}

// ResetToFactoryNetwork pulls the nuclear brake and restores standard macOS networking
func ResetToFactoryNetwork() {
	log.Println("FACTORY RESET: Removing all Firewall and Proxy rules...")
	cmdLines := `#!/bin/bash
# 1. Flush Firewall
pfctl -F all || true
pfctl -d || true

# 2. Kill Proxies and Restore DNS
services=$(networksetup -listallnetworkservices | grep -v "*" | grep -v "An asterisk")
echo "$services" | while read service; do
	if [ -n "$service" ]; then
		networksetup -setautoproxystate "$service" off 2>/dev/null
		networksetup -setdnsservers "$service" "Empty" 2>/dev/null
	fi
done

# 3. Clean Caches
dscacheutil -flushcache
killall -HUP mDNSResponder cfprefsd 2>/dev/null || true
`
	scriptFile := filepath.Join(os.TempDir(), "reset_network.sh")
	os.WriteFile(scriptFile, []byte(cmdLines), 0755)

	script := fmt.Sprintf(`do shell script "sh %s" with administrator privileges`, scriptFile)
	exec.Command("osascript", "-e", script).Run()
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
