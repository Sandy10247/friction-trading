package server

import (
	"net/http"
	"os"
	"path/filepath"
)

func (s *Server) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", s.HelloWorldHandler)
	mux.HandleFunc("GET /health", s.healthHandler)
	mux.HandleFunc("POST /login", s.loginHandler)
	mux.HandleFunc("GET /check-login", s.checkLogin)
	// {$} keeps this an exact match so it stays outside the /api/ auth mount.
	mux.HandleFunc("GET /api/user/callback/kite/{$}", s.loginCallbackHandler)

	api := http.NewServeMux()
	api.HandleFunc("GET /api/user/profile", s.profileHandler)
	api.HandleFunc("GET /api/watch-nifty50-option", s.watchNifty50OptionHandler)
	api.HandleFunc("GET /api/instruments", s.fetchAllInstruments)
	api.HandleFunc("GET /api/symbol_search", s.searchSymbol)
	mux.Handle("/api/", AuthWithServerCtx(s)(api))

	serveReactSPA(mux, "./frontend/dist")

	return requestLogger(recoverer(corsMiddleware(mux)))
}

func serveReactSPA(mux *http.ServeMux, publicDir string) {
	fs := http.FileServer(http.Dir(publicDir))

	mux.HandleFunc("GET /", func(w http.ResponseWriter, req *http.Request) {
		path := filepath.Clean(req.URL.Path)
		fullPath := filepath.Join(publicDir, path)

		info, err := os.Stat(fullPath)
		if os.IsNotExist(err) || info.IsDir() {
			http.ServeFile(w, req, filepath.Join(publicDir, "index.html"))
			return
		}

		fs.ServeHTTP(w, req)
	})
}
