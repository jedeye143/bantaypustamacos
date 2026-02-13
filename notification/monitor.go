package notification

import (
	"bufio"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"fyne.io/fyne/v2"
)

var (
	cooldowns = make(map[string]time.Time)
	mu        sync.Mutex
)

// StartMonitor starts a local server to detect when a blocked site is accessed.
// Since blocked sites are redirected to 127.0.0.1 in the hosts file,
// connections to ports 80 and 443 will hit this monitor.
func StartMonitor(app fyne.App, stop chan bool) {
	// Standard HTTP Port
	go listenAndDetect(app, "80", stop)
	// Standard HTTPS Port (Encrypted, but connection attempt is visible)
	go listenAndDetect(app, "443", stop)
}

func listenAndDetect(app fyne.App, port string, stop chan bool) {
	addr := "127.0.0.1:" + port
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("Monitor: Could not listen on %s (it might be in use or require Admin): %v", addr, err)
		return
	}
	defer ln.Close()

	log.Printf("Monitor: Listening on %s for block events", addr)

	// Close listener when stop signal received
	go func() {
		<-stop
		ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-stop:
				return
			default:
				continue
			}
		}
		go handleBlockEvent(app, conn, port)
	}
}

func handleBlockEvent(app fyne.App, conn net.Conn, port string) {
	defer conn.Close()
	
	domain := "A gambling website"
	
	if port == "80" {
		// For HTTP, we can actually see the domain requested
		reader := bufio.NewReader(conn)
		// Set a short deadline so we don't hang
		conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		req, err := http.ReadRequest(reader)
		if err == nil && req.Host != "" {
			domain = req.Host
		}
		
		// Send a small response so the browser doesn't wait
		fmt := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nConnection: close\r\n\r\n<html><body style='font-family:sans-serif;text-align:center;padding:50px;'><h1>Site Blocked by RecoverPH</h1><p>This gambling site has been blocked. Check the popup on your desktop.</p></body></html>"
		conn.Write([]byte(fmt))
	} else {
		// Port 443 is encrypted. Without a full proxy setup, we can't see the domain.
		// However, the connection itself confirms the block happened.
		// We'll just show the generic notification.
	}

	// 5-second cooldown per domain to prevent window spamming while still
	// popping up "every time" a user deliberately tries to access a site.
	// (Browsers often make 10+ connections for a single page load, so we 
	// need a tiny gap to avoid opening 10 windows at once).
	mu.Lock()
	lastTime, exists := cooldowns[domain]
	if exists && time.Since(lastTime) < 5*time.Second {
		mu.Unlock()
		return
	}
	cooldowns[domain] = time.Now()
	mu.Unlock()

	log.Printf("Monitor: Blocked access detected to %s", domain)

	// Trigger the popup UI
	// We use the application's reference to create a new window
	ShowBlockNotification(app, domain)
}
