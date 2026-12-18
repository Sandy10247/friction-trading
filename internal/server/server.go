package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	kiteconnect "github.com/zerodha/gokiteconnect/v4"
	kiteticker "github.com/zerodha/gokiteconnect/v4/ticker"

	"friction-trading/internal/config"
	"friction-trading/internal/database"
)

type Server struct {
	port       int
	Store      database.Store
	HttpServer *http.Server

	// Zerodha Kite
	KiteClient    *kiteconnect.Client
	AccessToken   string // Access token for Kite Connect API 🔥
	AccessTokenCh chan string

	// Ticker
	ticker          *kiteticker.Ticker
	tickCtxCancelFn context.CancelFunc

	// Base Context
	ctx context.Context

	// Config
	config *config.Config
}

func NewServer(c *config.Config) *Server {
	port, err := strconv.Atoi(c.Server.Port)
	if err != nil {
		slog.Error("invalid server port", "port", c.Server.Port, "err", err)
		os.Exit(1)
	}

	kc := kiteconnect.New(c.Kite.API_KEY)

	conn := database.Connect(c)

	NewServer := &Server{
		port:          port,
		Store:         database.NewStore(conn),
		KiteClient:    kc,
		ctx:           context.Background(),
		AccessTokenCh: make(chan string, 1),
		config:        c,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		BaseContext: func(l net.Listener) context.Context {
			return NewServer.ctx
		},
	}

	NewServer.HttpServer = server

	return NewServer
}
