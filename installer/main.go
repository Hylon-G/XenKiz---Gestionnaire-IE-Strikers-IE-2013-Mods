// Installeur de Xenkiz : petit serveur local qui sert une page d'installation
// stylée (ui.html) dans une fenêtre sans barre d'adresse, et effectue la
// copie du programme embarqué + raccourcis quand on clique sur "Installer".
package main

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed app.exe
var payload []byte

//go:embed ui.html
var uiHTML []byte

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	url := "http://" + ln.Addr().String() + "/"

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})

	mux.HandleFunc("/default-dir", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{
			"dir": filepath.Join(os.Getenv("LOCALAPPDATA"), "Xenkiz"),
		})
	})

	mux.HandleFunc("/browse", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"dir": browseFolder()})
	})

	mux.HandleFunc("/install", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir     string `json:"dir"`
			Desktop bool   `json:"desktop"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		dir := req.Dir
		if dir == "" {
			dir = filepath.Join(os.Getenv("LOCALAPPDATA"), "Xenkiz")
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		exePath := filepath.Join(dir, "Xenkiz.exe")
		if err := os.WriteFile(exePath, payload, 0o755); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}

		shortcut(exePath, dir, startMenuDir())
		if req.Desktop {
			if d, err := desktopDir(); err == nil {
				shortcut(exePath, dir, d)
			}
		}
		writeJSON(w, map[string]any{"ok": true, "path": exePath})
	})

	mux.HandleFunc("/launch", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Path string `json:"path"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Path != "" {
			cmd := exec.Command(req.Path)
			cmd.Dir = filepath.Dir(req.Path)
			cmd.Start()
		}
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
		go func() {
			time.Sleep(200 * time.Millisecond)
			os.Exit(0)
		}()
	})

	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)

	openWindow(url)
	select {}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func startMenuDir() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)
}

func desktopDir() (string, error) {
	d := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	if _, err := os.Stat(d); err != nil {
		return "", err
	}
	return d, nil
}
