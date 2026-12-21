package main

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/fnuritdinov/gomarket/order/internal/httpapi"
)

const (
	defaultPort       = "8080"
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

func main() {

	if err := run(); err != nil {
		slog.Error("order service failed", "error", err)
		os.Exit(1)
	}

}

func run() error {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = defaultPort
	}

	srv := http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           httpapi.NewRouter(),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	slog.Info("order service starting", "addr", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}

	return nil
}
