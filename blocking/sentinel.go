package blocking

import (
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Enterprise Blacklist: Apps that can be used to bypass blocking
var bypassApps = []string{
	// VPNs
	"NordVPN", "ExpressVPN", "ProtonVPN", "Surfshark", "TunnelBear", "Windscribe",
	"HotspotShield", "CyberGhost", "OpenVPN", "WireGuard", "Mullvad", "Tailscale",
	// Bypassing Browsers
	"Tor Browser", "tor.exe", "tora.exe", "Brave", "Opera", "DuckDuckGo",
	// Technical Tools
	"Wireshark", "Fiddler", "Charles", "Proxifier",
}

// StartSentinel monitors the system for forbidden processes and kills them.
// This is an "Enterprise Grade" persistence feature mimicking Gamban's behavior.
func StartSentinel(stop chan bool) {
	log.Println("Sentinel: Activation - Monitoring for bypass attempts...")
	
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			log.Println("Sentinel: Deactivated.")
			return
		case <-ticker.C:
			checkAndKillForbiddenApps()
		}
	}
}

func checkAndKillForbiddenApps() {
	// 1. Get the full process list ONCE to avoid system stutter or flickering
	allRunningProcesses := getAllRunningProcesses()
	if allRunningProcesses == "" {
		return
	}

	// 2. Check each forbidden app against the single snapshot
	for _, appName := range bypassApps {
		lowerAppName := strings.ToLower(appName)
		if strings.Contains(allRunningProcesses, lowerAppName) {
			log.Printf("Sentinel: SECURITY THREAT DETECTED. Killing forbidden app: %s", appName)
			killProcess(appName)
			// Small delay after a kill to let OS breathe
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func getAllRunningProcesses() string {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Get all task names in one go for maximum performance
		cmd = exec.Command("tasklist", "/NH", "/FO", "CSV")
		setProcAttrs(cmd)
	} else {
		// Linux/macOS
		// Use "command" to capture full arguments/path for accurate matching
		// "comm" only gives the short name (e.g. "firefox" vs "Tor Browser")
		cmd = exec.Command("ps", "-A", "-o", "command=")
	}

	output, err := cmd.Output()
	if err != nil {
		log.Printf("Sentinel: Failed to get process list: %v", err)
		return ""
	}

	return strings.ToLower(string(output))
}

func killProcess(name string) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Use /IM to kill all instances of the process name
		// We use a wildcard to catch both "App" and "App.exe"
		cmd = exec.Command("taskkill", "/F", "/T", "/IM", name+"*")
		setProcAttrs(cmd)
	} else {
		// Linux/macOS: Using pkill for robust name matching
		cmd = exec.Command("pkill", "-9", "-f", name)
	}
	
	err := cmd.Run()
	if err != nil {
		log.Printf("Sentinel: Failed to kill %s: %v", name, err)
	}
}
