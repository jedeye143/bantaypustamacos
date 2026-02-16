package notification

import (
	"bufio"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

var (
	cooldowns = make(map[string]time.Time)
	mu        sync.Mutex
)

// StartMonitor starts a local server to detect when a blocked site is accessed.
func StartMonitor(onBlock func(domain string), stop chan bool) {
	// Standard HTTP Port
	go listenAndDetect(onBlock, "80", stop)
	// Standard HTTPS Port
	go listenAndDetect(onBlock, "443", stop)
}

func listenAndDetect(onBlock func(domain string), port string, stop chan bool) {
	addr := "127.0.0.1:" + port
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("⚠️  Monitor Warning: Could not listen on %s (Requires Root for ports < 1024): %v", addr, err)
		return
	}
	defer ln.Close()

	log.Printf("✅ Monitor: Listening on %s for block events", addr)

	go func() {
		if stop != nil {
			<-stop
		}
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
		go handleBlockEvent(onBlock, conn, port)
	}
}

func handleBlockEvent(onBlock func(domain string), conn net.Conn, port string) {
	defer conn.Close()
	
	domain := "A gambling website"
	
	if port == "80" {
		reader := bufio.NewReader(conn)
		conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		req, err := http.ReadRequest(reader)
		if err == nil && req.Host != "" {
			domain = req.Host
		}
		
		response := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nConnection: close\r\n\r\n<html><body style='font-family:sans-serif;text-align:center;padding:50px;'><h1>Site Blocked by RecoverPH</h1></body></html>"
		conn.Write([]byte(response))
	}

	mu.Lock()
	lastTime, exists := cooldowns[domain]
	if exists && time.Since(lastTime) < 5*time.Second {
		mu.Unlock()
		return
	}
	cooldowns[domain] = time.Now()
	mu.Unlock()

	log.Printf("Monitor: Blocked access detected to %s", domain)

	if onBlock != nil {
		onBlock(domain)
	}
}
