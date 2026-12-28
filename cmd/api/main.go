package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/pulsewatch/internal/config"
	"github.com/example/pulsewatch/internal/monitor"
	"github.com/example/pulsewatch/internal/store/postgres"
	"github.com/example/pulsewatch/internal/transport/httpapi"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	repo := postgres.NewMonitorRepository(db)
	service := monitor.NewService(repo)
	handler := httpapi.NewHandler(service)

	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.LoggingMiddleware(handler.Routes()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("PulseWatch API listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}
