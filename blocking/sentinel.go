package blocking

import (
	"bufio"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

// StartSentinel starts a local proxy server that intercepts blocked traffic
// and triggers the provided callback (e.g., Wails Event) before terminating the connection.
func StartSentinel(stopChan <-chan bool, onBlock func(string)) {
	// Port 9999 for PAC Proxy
	// Port 443 for DNS Honey-Pot (Requires Root)
	ports := []string{"9999", "443"}

	for _, p := range ports {
		go startListener(p, stopChan, onBlock)
	}

	// Block here waiting for stop signal so the function doesn't exit immediately
	<-stopChan
	log.Println("Sentinel: Master shutdown signal received.")
}

func startListener(port string, stopChan <-chan bool, onBlock func(string)) {
	addr := "127.0.0.1:" + port
	log.Printf("🛡️ Sentinel Listener: Starting trap on %s", addr)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("⚠️ Sentinel Warning: Could not listen on %s (Requires Root for ports < 1024): %v", addr, err)
		return
	}
	defer l.Close()

	// Watch for stop signal in a separate routine for this listener
	go func() {
		<-stopChan
		l.Close()
	}()

	for {
		conn, err := l.Accept()
		if err != nil {
			// Check if we are stopping
			select {
			case <-stopChan:
				return
			default:
				continue
			}
		}
		go handleTrapConnection(conn, onBlock)
	}
}

func handleTrapConnection(conn net.Conn, onBlock func(string)) {
	defer conn.Close()

	// Read first few bytes to peek at the Host
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	reader := bufio.NewReader(conn)
	req, err := http.ReadRequest(reader)

	target := ""
	if err == nil {
		target = req.Host
		// Strip port if present
		if strings.Contains(target, ":") {
			parts := strings.Split(target, ":")
			target = parts[0]
		}
	}

	// ENTERPRISE V31: Smart Filter (Only trigger if it's a REAL gambling site)
	// Prevent false positives from Safari background checks
	if target != "" && isGamblingSite(target) {
		log.Printf("🚫 SENTINEL DETECTED: %s", target)
		if onBlock != nil {
			onBlock(target)
		}
	}

	// Just close it (whether gambling or not, we drop the connection)
}

// isGamblingSite checks if the domain matches known gambling patterns
func isGamblingSite(domain string) bool {
	domain = strings.ToLower(domain)
	// Strip www. prefix
	domain = strings.TrimPrefix(domain, "www.")

	// Known gambling keywords
	gamblingKeywords := []string{
		"1xbet", "1xlite", "1x-bet",
		"playtime", "20bet", "20bets", "22bet",
		"bet", "casino", "poker", "gambl",
	}

	for _, keyword := range gamblingKeywords {
		if strings.Contains(domain, keyword) {
			return true
		}
	}

	return false
}
