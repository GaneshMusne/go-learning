package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-learning/internal/httpapi"
	"go-learning/internal/task"

	_ "modernc.org/sqlite"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run HTTP /healthz check and exit")
	flag.Parse()

	port := envOrDefault("PORT", "8080")
	if *healthcheck {
		os.Exit(runHealthcheck(port))
	}

	dbPath := envOrDefault("DB_PATH", "tasks.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	// SQLite allows one writer at a time, so capping OpenConns=1 avoids SQLITE_BUSY
	// lock contention (for Postgres/MySQL, you would typically use e.g. 25).
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelPing()
	if err := db.PingContext(pingCtx); err != nil {
		log.Fatalf("ping sqlite: %v", err)
	}

	store, err := task.NewSQLiteStore(db)
	if err != nil {
		log.Fatalf("init sqlite store: %v", err)
	}
	svc := task.NewService(store)
	h := httpapi.NewHandler(svc, db.PingContext)

	// Configure http.Server explicitly (instead of http.ListenAndServe) so we can
	// enforce timeouts and call srv.Shutdown() later.
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Cancel ctx when the process receives Ctrl+C (os.Interrupt) or SIGTERM (Docker/K8s stop).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run the HTTP server in a goroutine so main() can block waiting for a shutdown signal.
	go func() {
		fmt.Printf("listening on :%s (db=%s)\n", port, dbPath)
		err := srv.ListenAndServe()
		// srv.Shutdown() causes ListenAndServe to return http.ErrServerClosed—that's expected.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Block here until SIGINT or SIGTERM arrives.
	<-ctx.Done()
	fmt.Println("\nshutting down gracefully...")

	// Give active in-flight requests up to 5 seconds to finish before forcing exit.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	fmt.Println("server stopped cleanly")
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// runHealthcheck lets minimal distroless containers run Docker healthchecks without curl.
func runHealthcheck(port string) int {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
