package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"friction-trading/internal/config"
	"friction-trading/internal/server"
)

func main() {
	configLoaded, err := config.LoadConfig("")
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	newServer := server.NewServer(configLoaded)

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	// Run graceful shutdown in a separate goroutine
	go server.GracefulShutdown(newServer, done, configLoaded)

	err = newServer.HttpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		panic(fmt.Sprintf("http server error: %s", err))
	}

	// Wait for the graceful shutdown to complete
	<-done
	slog.Info("graceful shutdown complete")
}
