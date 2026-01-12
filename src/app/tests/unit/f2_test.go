
package unit

import (
    "net/http/httptest"
    "testing"
    "functionapp/pkg/handlers"
)

func TestF2Handler_ReturnsHello(t *testing.T) {
    req := httptest.NewRequest("GET", "/api/f2", nil)
    rr := httptest.NewRecorder()

    handlers.F2Handler(rr, req)

    if rr.Code != 200 { t.Fatalf("status=%d", rr.Code) }
    if got := rr.Body.String(); got != "Hello from f2" { t.Fatalf("body=%q", got) }
    if ct := rr.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" { t.Fatalf("ct=%q", ct) }
}
