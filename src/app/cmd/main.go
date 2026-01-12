
package main

import (
    "log"
    "net/http"
    "os"
    "time"

    "functionapp/pkg/router"
)

func main() {
    port := os.Getenv("APP_PORT")
    if port == "" {
        port = "8444"
    }

    mux := router.New()

    srv := &http.Server{
        Addr:    ":" + port,
        Handler: mux,
        ReadTimeout: 10 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout: 60 * time.Second,
    }

    log.Printf("Listening on :%s", port)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}
