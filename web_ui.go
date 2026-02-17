package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"siteblocker/auth"
	"siteblocker/blocking"
	"siteblocker/device"
	"time"
)

// StartWebUI launches a local web server for the UI
func StartWebUI() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/logout", handleLogout)
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/sync", handleSync)

	port := "8765"
	url := fmt.Sprintf("http://localhost:%s", port)

	log.Printf("Starting Web UI on %s", url)

	// Open browser
	go func() {
		time.Sleep(500 * time.Millisecond)
		openBrowserURL(url)
	}()

	// Start background services
	if stopLoopChan != nil {
		close(stopLoopChan)
	}
	stopLoopChan = make(chan bool)

	cfg := loadConfig()
	if cfg.UserId != "" {
		go startProtectionServicesWeb(stopLoopChan)
		go serviceLoopWeb(stopLoopChan)
	}

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	cfg := loadConfig()

	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Bantay Pusta Desktop</title>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            max-width: 500px;
            width: 100%;
            padding: 40px;
        }
        h1 {
            color: #667eea;
            margin-bottom: 10px;
            font-size: 28px;
        }
        .subtitle {
            color: #666;
            margin-bottom: 30px;
        }
        .form-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            color: #333;
            font-weight: 500;
        }
        input {
            width: 100%;
            padding: 12px;
            border: 2px solid #e0e0e0;
            border-radius: 8px;
            font-size: 16px;
            transition: border-color 0.3s;
        }
        input:focus {
            outline: none;
            border-color: #667eea;
        }
        button {
            width: 100%;
            padding: 14px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 8px;
            font-size: 16px;
            font-weight: 600;
            cursor: pointer;
            transition: transform 0.2s;
        }
        button:hover {
            transform: translateY(-2px);
        }
        .status {
            background: #f5f5f5;
            padding: 20px;
            border-radius: 10px;
            margin-bottom: 20px;
        }
        .status-item {
            display: flex;
            justify-content: space-between;
            margin-bottom: 10px;
        }
        .badge {
            display: inline-block;
            padding: 4px 12px;
            border-radius: 12px;
            font-size: 14px;
            font-weight: 600;
        }
        .badge-success {
            background: #10b981;
            color: white;
        }
        .sites-list {
            max-height: 200px;
            overflow-y: auto;
            background: #f9f9f9;
            padding: 15px;
            border-radius: 8px;
            margin-top: 15px;
        }
        .site-item {
            padding: 8px;
            background: white;
            margin-bottom: 5px;
            border-radius: 4px;
            font-size: 14px;
        }
        .btn-secondary {
            background: #6c757d;
            margin-top: 10px;
        }
        .error {
            color: #dc3545;
            margin-top: 10px;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        {{if .LoggedIn}}
            <h1>🛡️ Bantay Pusta</h1>
            <p class="subtitle">Protection Active</p>
            
            <div class="status">
                <div class="status-item">
                    <span>Status:</span>
                    <span class="badge badge-success">PROTECTED</span>
                </div>
                <div class="status-item">
                    <span>Blocked Sites:</span>
                    <strong>{{.BlockedCount}}</strong>
                </div>
            </div>
            
            <div class="sites-list">
                {{range .BlockedSites}}
                    <div class="site-item">🔒 {{.}}</div>
                {{end}}
            </div>
            
            <form action="/sync" method="POST">
                <button type="submit">Sync Protection</button>
            </form>
            
            <form action="/logout" method="POST">
                <button type="submit" class="btn-secondary">Logout</button>
            </form>
        {{else}}
            <h1>🛡️ Bantay Pusta</h1>
            <p class="subtitle">Sign in to activate protection</p>
            
            <form action="/login" method="POST">
                <div class="form-group">
                    <label>Email</label>
                    <input type="email" name="email" required placeholder="name@example.com">
                </div>
                <div class="form-group">
                    <label>Password</label>
                    <input type="password" name="password" required placeholder="••••••••">
                </div>
                <button type="submit">Sign In</button>
                {{if .Error}}
                    <div class="error">{{.Error}}</div>
                {{end}}
            </form>
        {{end}}
    </div>
</body>
</html>
`

	data := map[string]interface{}{
		"LoggedIn":     cfg.UserId != "",
		"BlockedSites": blockedSites,
		"BlockedCount": len(blockedSites),
	}

	t := template.Must(template.New("home").Parse(tmpl))
	t.Execute(w, data)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	// Step 1: Authenticate
	user, err := auth.Login(email, password)
	if err != nil {
		renderError(w, fmt.Sprintf("Authentication failed: %v", err))
		return
	}

	// Step 2: Verify subscription
	sub, err := device.CheckSubscription(user.Token, user.Id)
	if err != nil || sub == nil || !sub.HasActiveSubscription {
		renderError(w, "Subscription expired or invalid.")
		return
	}

	// Step 3: Check device registration
	mid := getMachineId()
	isRegistered, _ := device.IsDeviceRegistered(user.Token, mid)

	if !isRegistered {
		// Step 4: Check device limit
		limit, _ := device.CheckDeviceLimit(user.Token)
		if !limit.CanAddDevice {
			renderError(w, "Device limit reached.")
			return
		}

		// Step 5: Auto-register device
		device.AddDevice(user.Token, mid, "1.0.0")
	}

	// Step 6: Save config and user data
	cfg := loadConfig()
	cfg.UserId = user.Id
	saveConfig(cfg)

	userData := UserInfo{
		UserId:      user.Id,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Token:       user.Token,
	}
	saveUserJson(userData)

	// Step 7: Start protection services
	if stopLoopChan != nil {
		close(stopLoopChan)
	}
	stopLoopChan = make(chan bool)
	go startProtectionServicesWeb(stopLoopChan)
	go serviceLoopWeb(stopLoopChan)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if stopLoopChan != nil {
		close(stopLoopChan)
		stopLoopChan = nil
	}
	blocking.StopHostsWatcher()
	blocking.ClearBlocking()
	blocking.CleanupBrowserPolicies()

	blockedSites = []string{}
	cfg := loadConfig()
	cfg.UserId = ""
	saveConfig(cfg)
	os.Remove(userPath)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"blockedCount": len(blockedSites),
		"sites":        blockedSites,
	}
	json.NewEncoder(w).Encode(data)
}

func handleSync(w http.ResponseWriter, r *http.Request) {
	syncWithApiWeb()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func renderError(w http.ResponseWriter, msg string) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Error</title>
    <style>
        body { font-family: sans-serif; padding: 40px; text-align: center; }
        .error { color: #dc3545; margin: 20px 0; }
        a { color: #667eea; text-decoration: none; }
    </style>
</head>
<body>
    <h1>Error</h1>
    <div class="error">{{.}}</div>
    <a href="/">← Back to Home</a>
</body>
</html>
`
	t := template.Must(template.New("error").Parse(tmpl))
	t.Execute(w, msg)
}

func openBrowserURL(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	}
	if err != nil {
		log.Printf("Failed to open browser: %v", err)
	}
}

func startProtectionServicesWeb(stop chan bool) {
	log.Println("Initializing Protection Services...")
	blocking.StartHostsWatcher(func() []string {
		return blockedSites
	})
	go blocking.StartSentinel(stop, func(domain string) {
		log.Printf("WEB UI SENTINEL: Blocked %s", domain)
	})
	syncWithApiWeb()
}

func serviceLoopWeb(stop chan bool) {
	cfg := loadConfig()
	ticker := time.NewTicker(MainLoopDelay)
	lastApiSync := time.Time{}

	for {
		select {
		case <-stop:
			log.Println("Service loop stopped.")
			ticker.Stop()
			return
		case <-ticker.C:
			refreshInterval := time.Duration(cfg.RefreshSeconds) * time.Second
			if refreshInterval == 0 {
				refreshInterval = DefaultRefresh
			}
			if time.Since(lastApiSync) >= refreshInterval {
				syncWithApiWeb()
				lastApiSync = time.Now()
			}
			checkUserSync(&cfg)
		}
	}
}

func syncWithApiWeb() {
	cfg := loadConfig()
	userDataBytes, _ := os.ReadFile(userPath)
	var u UserInfo
	json.Unmarshal(userDataBytes, &u)

	if u.Token != "" {
		sub, err := device.CheckSubscription(u.Token, u.UserId)
		if err == nil && sub != nil && !sub.HasActiveSubscription {
			log.Println("Subscription expired")
			return
		}
	}

	newBlocks, err := fetchBlockedSites(cfg)
	if err != nil {
		log.Printf("Sync error: %v", err)
		return
	}

	vpnBypassers := []string{
		"nordvpn.com", "expressvpn.com", "protonvpn.com", "surfshark.com",
		"tunnelbear.com", "windscribe.com", "mullvad.net",
	}
	newBlocks = append(newBlocks, vpnBypassers...)

	blockedSites = newBlocks
	blocking.UpdateHostsFile(blockedSites)
	blocking.ApplyBrowserPolicies()

	log.Printf("Synced %d sites", len(blockedSites))
}
