package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"petalstudio/internal/auth"
	"petalstudio/internal/config"
	"petalstudio/internal/db"
	"petalstudio/internal/payments"
)

// TestIntegrationRoutes exercises the wired router with httptest. It is skipped
// unless PETALSTUDIO_TEST_DATABASE_URL points at a disposable PostgreSQL.
func TestIntegrationRoutes(t *testing.T) {
	dsn := os.Getenv("PETALSTUDIO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PETALSTUDIO_TEST_DATABASE_URL to run integration tests")
	}

	cfg := config.Config{
		Env:            "test",
		BaseURL:        "http://example.test",
		DatabaseURL:    dsn,
		SessionSecret:  "test-secret",
		StripeCurrency: "ron",
	}
	gdb, err := db.Connect(cfg)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.Migrate(gdb); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	srv := New(cfg, gdb, auth.NewSessionManager(cfg), nil, payments.New(cfg))
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	get := func(path string, want int) string {
		t.Helper()
		res, err := client.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("GET %s status = %d, want %d", path, res.StatusCode, want)
		}
		body, _ := io.ReadAll(res.Body)
		return string(body)
	}

	if body := get("/", http.StatusOK); !strings.Contains(body, "PetalStudio") {
		t.Error("home page missing wordmark")
	}
	if body := get("/healthz", http.StatusOK); strings.TrimSpace(body) != "ok" {
		t.Errorf("healthz body = %q", body)
	}
	get("/does-not-exist", http.StatusNotFound)
	get("/catalog", http.StatusOK)

	// CSRF must reject a POST that carries no token.
	res, err := client.Post(ts.URL+"/cos/adauga", "application/x-www-form-urlencoded",
		strings.NewReader("product_id=1&quantity=1"))
	if err != nil {
		t.Fatalf("POST cart: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("CSRF-less POST status = %d, want 403", res.StatusCode)
	}

	// Protected pages redirect anonymous visitors to login.
	res, err = client.Get(ts.URL + "/checkout")
	if err != nil {
		t.Fatalf("GET checkout: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Errorf("anonymous /checkout status = %d, want 303", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, "/cont/login") {
		t.Errorf("anonymous /checkout redirect = %q", loc)
	}
}
