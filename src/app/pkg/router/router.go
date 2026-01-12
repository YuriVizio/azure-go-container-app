
package router

import (
    "net/http"
    "functionapp/pkg/handlers"
)

func New() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("/api/f1", handlers.F1Handler)
    mux.HandleFunc("/api/f2", handlers.F2Handler)
    mux.HandleFunc("/api/f3", handlers.F3Handler)
    // optional health
    mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request){ w.WriteHeader(http.StatusOK) })
    return mux
}
