package main

import (
	"crypto/sha1"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

func hashFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}

	return h.Sum(nil), nil
}

func main() {
	// Start flutter run
	cmd := exec.Command("flutter", "run")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("🚀 flutter run started")
	fmt.Println("👀 Watching for content changes in lib/")

	// Catch Ctrl+C
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sig
		fmt.Println("\n🛑 Stopping flutter…")
		cmd.Process.Signal(syscall.SIGTERM)
		cmd.Wait()
		os.Exit(0)
	}()

	// FS Notify watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// Track hashes
	hashes := make(map[string][]byte)

	// Watch all folders inside lib/
	err = filepath.Walk("lib", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return watcher.Add(path)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	var lastReload time.Time

	for {
		select {
		case event := <-watcher.Events:
			if filepath.Ext(event.Name) == ".dart" &&
				(event.Op&(fsnotify.Write|fsnotify.Create) != 0) {

				// Hash new content
				newHash, err := hashFile(event.Name)
				if err != nil {
					continue
				}

				oldHash := hashes[event.Name]

				if oldHash != nil && string(oldHash) == string(newHash) {
					continue
				}

				hashes[event.Name] = newHash

				if time.Since(lastReload) > 200*time.Millisecond {
					lastReload = time.Now()
					stdin.Write([]byte("r\n"))
					fmt.Println("🔥 Hot reload:", filepath.Base(event.Name))
				}
			}

		case err := <-watcher.Errors:
			fmt.Println("Watcher error:", err)
		}
	}
}
