package blocking

import (
	"log"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

var (
	watcher         *fsnotify.Watcher
	watchingStopped chan bool
	suppressUntil   time.Time
)

// SuppressWatcher temporarily silences the hosts watcher for a few seconds
func SuppressWatcher(duration time.Duration) {
	suppressUntil = time.Now().Add(duration)
}

// StartHostsWatcher monitors the hosts file for manual changes and restores blocking immediately
func StartHostsWatcher(getCurrentSites func() []string) {
	// Stop existing watcher if any
	StopHostsWatcher()

	var err error
	watcher, err = fsnotify.NewWatcher()
	if err != nil {
		log.Printf("Failed to create hosts watcher: %v", err)
		return
	}

	watchingStopped = make(chan bool)
	hostsPath := GetHostsPath()
	hostsDir := filepath.Dir(hostsPath)

	go func() {
		log.Printf("Starting hosts watcher on: %s", hostsPath)
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				// Check if we should ignore this event (triggered by app)
				if time.Now().Before(suppressUntil) {
					continue
				}

				// Check if the modified file is the hosts file
				if event.Name == hostsPath && (event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create) {
					log.Printf("Detection: Hosts file modified manually! Restoring blocking...")

					// Small debounce to allow the editor to finish saving
					time.Sleep(500 * time.Millisecond)

					sites := getCurrentSites()
					if len(sites) > 0 {
						if err := UpdateHostsFile(sites); err != nil {
							log.Printf("Auto-recovery failed: %v", err)
						} else {
							log.Println("Auto-recovery successful: Blocking restored instantly.")
						}
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("Watcher error: %v", err)
			case <-watchingStopped:
				return
			}
		}
	}()

	// Watch the directory because some editors replace the file entirely
	err = watcher.Add(hostsDir)
	if err != nil {
		log.Printf("Failed to add directory to watcher: %v", err)
	}
}

// StopHostsWatcher stops monitoring the hosts file
func StopHostsWatcher() {
	if watcher != nil {
		if watchingStopped != nil {
			close(watchingStopped)
			watchingStopped = nil
		}
		watcher.Close()
		watcher = nil
		log.Println("Hosts watcher stopped.")
	}
}
