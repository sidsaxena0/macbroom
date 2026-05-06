package server

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"macbroom/internal/cleaner"
	"macbroom/internal/scanner"
)

// FrontendFS is set by main with the embedded build of web/dist.
var FrontendFS embed.FS

// QuitChan is closed by handleQuit so main can exit cleanly.
var QuitChan = make(chan struct{})

// New returns the HTTP handler.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/disk", handleDisk)
	mux.HandleFunc("/api/scan", handleScan)
	mux.HandleFunc("/api/clean", handleClean)
	mux.HandleFunc("/api/history", handleHistory)
	mux.HandleFunc("/api/quit", handleQuit)
	mux.Handle("/", frontendHandler())
	return logRequests(mux)
}

func handleQuit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errResp{Error: "POST only"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "shutting down"})
	go func() {
		time.Sleep(100 * time.Millisecond)
		select {
		case <-QuitChan:
		default:
			close(QuitChan)
		}
	}()
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

// ── frontend (embedded) ─────────────────────────────────────────────────────

func frontendHandler() http.Handler {
	sub, err := fs.Sub(FrontendFS, "web/dist")
	if err != nil {
		// no frontend embedded (dev mode); return helpful page
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintln(w, devPlaceholderHTML)
		})
	}
	files := http.FS(sub)
	fileServer := http.FileServer(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// SPA fallback: serve index.html for non-asset paths.
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(sub, path); errors.Is(err, fs.ErrNotExist) && !strings.Contains(path, ".") {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

const devPlaceholderHTML = `<!doctype html>
<html><head><meta charset="utf-8"><title>MacBroom (dev)</title>
<style>body{font:14px system-ui;max-width:560px;margin:80px auto;color:#333}</style></head>
<body>
<h2>MacBroom backend is running</h2>
<p>The frontend wasn't embedded in this build.</p>
<ul>
<li><code>cd web && pnpm install && pnpm run build</code></li>
<li><code>go build -o macbroom ./cmd/macbroom</code></li>
</ul>
<p>Or for development: <code>cd web && pnpm run dev</code> (runs on :5173, proxies to :7327).</p>
</body></html>`

// ── handlers ────────────────────────────────────────────────────────────────

type errResp struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handleDisk(w http.ResponseWriter, r *http.Request) {
	d, err := scanner.Disk()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errResp{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func handleScan(w http.ResponseWriter, r *http.Request) {
	report := scanner.Scan()
	disk, _ := scanner.Disk()
	writeJSON(w, http.StatusOK, map[string]any{
		"disk":       disk,
		"categories": report,
		"scannedAt":  time.Now(),
	})
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
	hist, err := cleaner.ReadHistory()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errResp{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, hist)
}

// ── /api/clean — Server-Sent Events ─────────────────────────────────────────

type cleanRequest struct {
	IDs    []string `json:"ids"`
	DryRun bool     `json:"dryRun"`
}

type sseSink struct {
	w   http.ResponseWriter
	mu  sync.Mutex
	enc *json.Encoder
}

func (s *sseSink) Send(e cleaner.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprint(s.w, "data: ")
	_ = s.enc.Encode(e) // adds trailing \n
	fmt.Fprint(s.w, "\n")
	if f, ok := s.w.(http.Flusher); ok {
		f.Flush()
	}
}

func handleClean(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errResp{Error: "POST only"})
		return
	}
	var req cleanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errResp{Error: err.Error()})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, errResp{Error: "ids required"})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	sink := &sseSink{w: w, enc: json.NewEncoder(w)}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	run := &cleaner.Run{IDs: req.IDs, DryRun: req.DryRun, Sink: sink}
	run.Execute(ctx)
}
