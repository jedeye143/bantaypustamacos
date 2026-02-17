//go:build darwin
// +build darwin

package blocking

import (
	"log"
	"os/exec"
	"strings"
	"syscall"
)

func setProcAttrs(cmd *exec.Cmd) {
	// macOS doesn't support HideWindow
	// Set process group for proper cleanup
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}

// KillProcess forcefully terminates a process by name
func KillProcess(name string) error {
	cmd := exec.Command("pkill", "-9", "-f", name)
	if err := cmd.Run(); err != nil {
		// pkill returns non-zero if no process found, which is fine
		return nil
	}
	log.Printf("KillProcess: Terminated %s", name)
	return nil
}

// KillBrowsers terminates all major web browsers to force network reload
func KillBrowsers() {
	browsers := []string{
		"Safari", "Google Chrome", "Firefox", "Brave Browser", "Microsoft Edge", "Arc", "Opera",
		"com.apple.WebKit.Networking", // Safari's network engine
		"nsurlsessiond",               // Background download daemon (Zombie connections)
	}

	for _, b := range browsers {
		KillProcess(b)
	}
}

// IsProcessRunning checks if a process is currently active
func IsProcessRunning(name string) bool {
	cmd := exec.Command("pgrep", "-f", name)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(strings.TrimSpace(string(output))) > 0
}
