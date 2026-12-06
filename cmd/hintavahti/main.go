// Command hintavahti serves Finnish spot electricity prices and the cheapest hours.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/onniytikka/hintavahti/internal/api"
	"github.com/onniytikka/hintavahti/internal/prices"
)

func main() {
	port := env("PORT", "8080")
	area := env("PRICE_AREA", "fi")
	webDir := env("WEB_DIR", "web/dist")
	if _, err := os.Stat(webDir); err != nil {
		webDir = "" // API only, e.g. when the frontend hasn't been built
	}

	var fetcher prices.Fetcher = prices.NewElering()
	if env("PRICE_SOURCE", "elering") == "sample" {
		fetcher = prices.Sample{}
		slog.Warn("using fictional sample prices (PRICE_SOURCE=sample)")
	}
	svc := prices.NewService(fetcher, area)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: api.Handler(svc, webDir),
		// Timeouts protect the server from slow or stuck clients.
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	// Graceful shutdown: on Ctrl+C or `docker stop` (SIGTERM), stop taking new requests
	// and let the ones in progress finish, instead of cutting them off.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("listening", "addr", srv.Addr, "area", area, "web", webDir != "")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
	slog.Info("stopped")
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
