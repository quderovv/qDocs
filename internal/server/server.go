package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	httpServer *http.Server
	listener   net.Listener
}

type LogMode int

const (
	LogDrop LogMode = iota
	LogBlock
)

func Serve(dir string, host string, port int, logCh chan<- string, logMode LogMode) (*Server, error) {
	mux := http.NewServeMux()
	mux.Handle("/", logRequest(fileHandler(dir), logCh, logMode))

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", addr, err)
	}
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	server := &Server{httpServer: srv, listener: ln}

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			pushLog(logCh, "Server error: "+err.Error(), logMode)
		}
	}()

	pushLog(logCh, "HTTP server started on "+addr, logMode)
	return server, nil
}

func (s *Server) Stop() error {
	if s.listener != nil {
		_ = s.listener.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}

type responseRecorder struct {
	http.ResponseWriter
	status int
	size   int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(data)
	r.size += n
	return n, err
}

func logRequest(next http.Handler, logCh chan<- string, logMode LogMode) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &responseRecorder{ResponseWriter: w}
		start := time.Now()
		next.ServeHTTP(rec, r)
		dur := time.Since(start)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		pushLog(
			logCh,
			fmt.Sprintf("%s %s %d %db (%s)", r.Method, sanitizePath(r.URL.Path), status, rec.size, dur.Truncate(time.Millisecond)),
			logMode,
		)
	})
}

func fileHandler(root string) http.Handler {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		rootAbs = root
	}
	rootResolved, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		rootResolved = rootAbs
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawPath := r.URL.Path
		if rawPath == "" {
			rawPath = "/"
		}
		for _, segment := range strings.Split(rawPath, "/") {
			if segment == ".." {
				http.NotFound(w, r)
				return
			}
		}

		cleaned := path.Clean("/" + rawPath)
		relPath := strings.TrimPrefix(cleaned, "/")
		candidateBase := filepath.Join(root, filepath.FromSlash(relPath))

		var candidate string
		if relPath == "" {
			candidate = filepath.Join(root, "index.html")
		} else if strings.HasSuffix(rawPath, "/") {
			candidate = filepath.Join(candidateBase, "index.html")
		} else if filepath.Ext(candidateBase) == "" {
			candidate = filepath.Join(candidateBase, "index.html")
		} else {
			candidate = candidateBase
		}

		if relCheck, err := filepath.Rel(root, candidate); err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
			http.NotFound(w, r)
			return
		}

		if _, err := os.Stat(candidate); err == nil {
			if resolved, ok := resolveUnderRoot(rootResolved, candidate); ok {
				http.ServeFile(w, r, resolved)
				return
			}
			http.NotFound(w, r)
			return
		}

		fallback := filepath.Join(root, "404.html")
		if strings.HasPrefix(cleaned, "/en/") {
			lang404 := filepath.Join(root, "en", "404.html")
			if _, err := os.Stat(lang404); err == nil {
				fallback = lang404
			}
		}
		if _, err := os.Stat(fallback); err == nil {
			w.WriteHeader(http.StatusNotFound)
			if resolved, ok := resolveUnderRoot(rootResolved, fallback); ok {
				http.ServeFile(w, r, resolved)
				return
			}
			http.NotFound(w, r)
			return
		}

		http.NotFound(w, r)
	})
}

func sanitizePath(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return '?'
		}
		return r
	}, value)
}

func resolveUnderRoot(rootResolved, candidate string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(rootResolved, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return resolved, true
}

func pushLog(logCh chan<- string, msg string, mode LogMode) {
	if logCh == nil {
		return
	}
	if mode == LogBlock {
		select {
		case logCh <- msg:
		case <-time.After(500 * time.Millisecond):
		}
		return
	}
	select {
	case logCh <- msg:
	default:
	}
}
