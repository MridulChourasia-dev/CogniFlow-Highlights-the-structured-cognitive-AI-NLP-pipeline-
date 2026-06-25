package api

import (
	"net/http"
	"strings"
)

// SetupRouter initializes routes and links static assets.
func SetupRouter(h *Handlers, staticDir string) http.Handler {
	mux := http.NewServeMux()

	// Health Check
	mux.HandleFunc("/health", h.Health)

	// API Routing
	mux.HandleFunc("/api/documents", func(w http.ResponseWriter, r *http.Request) {
		// Enable simple CORS
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodPost {
			h.Upload(w, r)
		} else if r.Method == http.MethodGet {
			h.List(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// WebSocket event stream
	mux.HandleFunc("/ws/events", func(w http.ResponseWriter, r *http.Request) {
		h.WebSocket(w, r)
	})

	// Metadata query
	mux.HandleFunc("/api/metadata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		h.GetMetadata(w, r)
	})

	mux.HandleFunc("/api/documents/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.HasSuffix(r.URL.Path, "/tags") {
			h.UpdateTags(w, r)
			return
		}

		if r.Method == http.MethodGet {
			h.GetDetail(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Static files for frontend UI
	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Serve static directory, but if a sub-path matches API, route it differently.
		// Serve index.html if the URL doesn't have an extension (for single-page look and feel)
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/") {
			http.NotFound(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})

	return mux
}
