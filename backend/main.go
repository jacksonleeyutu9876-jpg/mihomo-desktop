package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

type apiResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
	Running bool   `json:"running,omitempty"`
}

type processManager struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	cancel context.CancelFunc
	binary string
	dir    string
	config string
}

func newProcessManager() *processManager {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, ".mihomo-desktop")
	_ = os.MkdirAll(dir, 0o755)

	binary := os.Getenv("MIHOMO_BIN")
	if binary == "" {
		name := "mihomo"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		binary = filepath.Join(dir, "bin", name)
	}

	return &processManager{
		binary: binary,
		dir:    dir,
		config: filepath.Join(dir, "config.yaml"),
	}
}

func (p *processManager) ensureConfig() error {
	_, err := os.Stat(p.config)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	defaultConfig := `mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
external-controller: 127.0.0.1:9097
dns:
  enable: true
  enhanced-mode: fake-ip
  nameserver:
    - 223.5.5.5
    - 1.1.1.1

proxies:
  - name: DIRECT
    type: direct

proxy-groups:
  - name: Proxy
    type: select
    proxies:
      - DIRECT

rules:
  - MATCH,DIRECT
`
	return os.WriteFile(p.config, []byte(defaultConfig), 0o600)
}

func (p *processManager) isRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil || p.cmd.Process == nil {
		return false
	}
	return p.cmd.ProcessState == nil || p.cmd.ProcessState.Exited() == false
}

func (p *processManager) start() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cmd != nil && p.cmd.Process != nil && (p.cmd.ProcessState == nil || !p.cmd.ProcessState.Exited()) {
		return errors.New("Mihomo is already running")
	}

	if err := p.ensureConfig(); err != nil {
		return err
	}
	if _, err := os.Stat(p.binary); err != nil {
		return fmt.Errorf("Mihomo binary not found at %s: %w", p.binary, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, p.binary, "-d", p.dir, "-f", p.config)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}

	p.cancel = cancel
	p.cmd = cmd
	go func() {
		_ = cmd.Wait()
		p.mu.Lock()
		p.cmd = nil
		p.mu.Unlock()
	}()
	return nil
}

func (p *processManager) stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cancel == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	p.cancel()
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func withLocalCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := os.Getenv("MIHOMO_DESKTOP_API_PORT")
	if port == "" {
		port = "17890"
	}

	manager := newProcessManager()
	mux := http.NewServeMux()

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Running: manager.isRunning()})
	})

	mux.HandleFunc("/api/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "POST required"})
			return
		}
		if err := manager.start(); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Running: true})
	})

	mux.HandleFunc("/api/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "POST required"})
			return
		}
		if err := manager.stop(); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{OK: true, Running: false})
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if err := manager.ensureConfig(); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: err.Error()})
			return
		}

		switch r.Method {
		case http.MethodGet:
			content, err := os.ReadFile(manager.config)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": manager.config, "content": string(content)})
		case http.MethodPut:
			var body struct {
				Content string `json:"content"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Message: err.Error()})
				return
			}
			if err := os.WriteFile(manager.config, []byte(body.Content), 0o600); err != nil {
				writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Message: err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": manager.config})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Message: "GET or PUT required"})
		}
	})

	server := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           withLocalCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Mihomo desktop backend listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
