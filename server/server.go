package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"golang.org/x/net/websocket"
)

// responseWriter is a wrapper to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs method, path, status, duration, and client IP
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newResponseWriter(w)

		next.ServeHTTP(rw, r)

		log.Printf("%d %s %s from %s in %v",
			rw.statusCode,
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			time.Since(start),
		)
	})
}

// ---- WebSocket connections ----
var (
	wsConns   []*websocket.Conn
	wsConnsMu sync.Mutex
)

func broadcast(msg string) {
	wsConnsMu.Lock()
	defer wsConnsMu.Unlock()

	for i := 0; i < len(wsConns); {
		ws := wsConns[i]
		if ws == nil {
			wsConns = append(wsConns[:i], wsConns[i+1:]...)
			continue
		}
		if err := websocket.Message.Send(ws, msg); err != nil {
			log.Printf("WebSocket send failed: %v", err)
			wsConns = append(wsConns[:i], wsConns[i+1:]...) // drop bad conn
		} else {
			i++
		}
	}
}

// WebSocket handler
func wsHandler(ws *websocket.Conn) {
	log.Printf("New WebSocket connection from %s", ws.RemoteAddr())

	wsConnsMu.Lock()
	wsConns = append(wsConns, ws)
	wsConnsMu.Unlock()

	for {
		var msg string
		if err := websocket.Message.Receive(ws, &msg); err != nil {
			log.Printf("WebSocket closed: %v", err)
			break
		}
		log.Printf("Received from client: %s", msg)
	}
}

// ---- fsnotify ----
func watchDir(path string) *fsnotify.Watcher {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}

	err = watcher.Add(path)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Watching for changes in %s", path)

	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				ev := map[string]string{
					"op":   event.Op.String(),
					"file": event.Name,
				}
				data, _ := json.Marshal(ev)

				log.Printf("EVENT: %s", data)
				broadcast(string(data))

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("Watcher error: %v", err)
			}
		}
	}()

	return watcher
}

func Serve(path, port string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		log.Fatalf("Failed to resolve path %s: %v", path, err)
	}

	info, err := os.Stat(absPath)
	if os.IsNotExist(err) {
		log.Fatalf("Directory %s does not exist", absPath)
	}
	if err != nil {
		log.Fatalf("Error checking directory %s: %v", absPath, err)
	}
	if !info.IsDir() {
		log.Fatalf("Path %s is not a directory", absPath)
	}

	watcher := watchDir(absPath)
	defer watcher.Close()

	// File server on /serve
	fs := http.FileServer(http.Dir(absPath))
	loggedHandler := loggingMiddleware(fs)
	http.Handle("/serve/", http.StripPrefix("/serve", loggedHandler))

	// Root handler with iframe
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<title>HMR Server</title>
	<style>
		body, html { margin: 0; padding: 0; height: 100%%; }
		iframe { border: none; width: 100%%; height: 100%%; }
	</style>
</head>
<body>
	<iframe id="frame" src="/serve/"></iframe>
	<script>
		const frame = document.getElementById("frame");
		const ws = new WebSocket("ws://" + location.host + "/ws");
		ws.onmessage = () => {
			console.log("Reloading iframe due to file change...");
      frame.contentWindow.location.reload();
		};
	</script>
</body>
</html>`)
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	})

	// WebSocket handler
	http.Handle("/ws", websocket.Handler(wsHandler))

	log.Printf("Serving %s at http://localhost:%s", absPath, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

