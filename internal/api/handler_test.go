package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler() http.Handler {
	return NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func request(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthEndpoints(t *testing.T) {
	t.Parallel()

	for _, path := range []string{"/healthz", "/readyz"} {
		rec := request(t, testHandler(), http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: got status %d, want %d", path, rec.Code, http.StatusOK)
		}
	}
}

func TestListOrders(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodGet, "/orders", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}

	var body struct {
		Orders []struct {
			ID string `json:"id"`
		} `json:"orders"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Orders) != 2 {
		t.Fatalf("got %d orders, want 2", len(body.Orders))
	}
}

func TestCreateOrder(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodPost, "/orders", `{"item":"monitor","quantity":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var body struct {
		Order struct {
			ID       string `json:"id"`
			Item     string `json:"item"`
			Quantity int    `json:"quantity"`
		} `json:"order"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Order.ID == "" || body.Order.Item != "monitor" || body.Order.Quantity != 2 {
		t.Fatalf("unexpected order: %+v", body.Order)
	}
}

func TestCreateOrderRejectsInvalidPayloads(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{`},
		{name: "missing item", body: `{"quantity":1}`},
		{name: "invalid quantity", body: `{"item":"monitor","quantity":0}`},
		{name: "trailing object", body: `{"item":"monitor","quantity":1}{"item":"mouse","quantity":1}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := request(t, testHandler(), http.MethodPost, "/orders", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestOrdersRejectsUnsupportedMethods(t *testing.T) {
	t.Parallel()

	rec := request(t, testHandler(), http.MethodDelete, "/orders", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
