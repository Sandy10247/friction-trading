package server

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"friction-trading/internal/config"
)

// Response represents response struct.
type Response struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

// GracefulShutdown stops the HTTP server and closes the database.
func GracefulShutdown(server *Server, done chan bool, c *config.Config) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	slog.Info("shutting down gracefully, press Ctrl+C again to force")
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.HttpServer.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "err", err)
	}

	if err := server.Store.Close(); err != nil {
		slog.Error("server forced to shutdown", "err", err)
	}

	slog.Info("server down")

	done <- true
}

// SendJSONResp sends data and error as a JSON HTTP response.
func SendJSONResp(data any, err error, code int, w http.ResponseWriter) {
	var errMsg string
	if err != nil {
		errMsg = err.Error()
	}
	writeJSON(w, code, Response{
		Data:  data,
		Error: errMsg,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.MarshalWrite(w, v); err != nil {
		slog.Error("error marshalling response", "err", err)
	}
}
