package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "kt4-cache-service/internal/broker"
    "kt4-cache-service/internal/cache"
    "kt4-cache-service/internal/database"
    "kt4-cache-service/internal/httpapi"
)

func env(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    db, err := database.Open(ctx, env("DATABASE_URL", "postgres://app:app@localhost:5432/appdb?sslmode=disable"))
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    if err := db.InitSchema(ctx); err != nil {
        log.Fatal(err)
    }

    memory := cache.New()
    rows, err := db.LoadAll(ctx)
    if err != nil {
        log.Fatal(err)
    }
    for _, row := range rows {
        memory.Set(row.ID, row.Payload)
    }
    log.Printf("cache restored: %d records", len(rows))

    handler := httpapi.New(db, memory)
    server := &http.Server{
        Addr:              env("HTTP_ADDR", ":8080"),
        Handler:           handler,
        ReadHeaderTimeout: 5 * time.Second,
    }

    go func() {
        log.Printf("HTTP server listening on %s", server.Addr)
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Printf("HTTP server error: %v", err)
            stop()
        }
    }()

    subscriber, err := broker.Start(env("NATS_URL", "127.0.0.1:4222"),
        env("NATS_CLUSTER_ID", "test-cluster"),
        env("NATS_CLIENT_ID", "kt4-service"),
        env("NATS_CHANNEL", "messages"),
        func(id string, payload json.RawMessage) error {
            if err := db.Save(ctx, id, payload); err != nil {
                return err
            }
            memory.Set(id, payload)
            return nil
        })
    if err != nil {
        log.Fatal(err)
    }
    defer subscriber.Close()

    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := server.Shutdown(shutdownCtx); err != nil {
        log.Printf("HTTP shutdown error: %v", err)
    }
}
