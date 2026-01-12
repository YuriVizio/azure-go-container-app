
package integration

import (
    "io"
    "net/http"
    "os"
    "testing"
)

func TestEndpoints_ReturnHello(t *testing.T) {
    port := os.Getenv("APP_PORT")
    if port == "" { port = "8444" }
    base := "http://localhost:" + port

    cases := []struct{ route, expect string }{
        {"/api/f1", "Hello from f1"},
        {"/api/f2", "Hello from f2"},
        {"/api/f3", "Hello from f3"},
    }

    for _, c := range cases {
        resp, err := http.Get(base + c.route)
        if err != nil { t.Fatalf("GET %s: %v", c.route, err) }
        if resp.StatusCode != 200 { t.Fatalf("%s status=%d", c.route, resp.StatusCode) }
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        got := string(body)
        if got != c.expect { t.Fatalf("%s body=%q", c.route, got) }
    }
}
