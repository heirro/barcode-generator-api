package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"barcode-api/handler"
)

func newApp() *fiber.App {
	app := fiber.New()
	app.Get("/api/:method/:data", handler.Barcode)
	return app
}

func decodeError(t *testing.T, resp *http.Response) string {
	t.Helper()
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode error body: %v", err)
	}
	msg, ok := body["error"]
	if !ok {
		t.Fatal("expected JSON body with 'error' key")
	}
	return msg
}

func TestBarcodeCode128Success(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/128/Hello123", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Errorf("expected Content-Type image/png, got %s", ct)
	}
}

func TestBarcodeCode39Success(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/39/HELLO", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestBarcodeInvalidMethod(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/qr/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "method must be one of: 128, 39" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeInvalidWidth(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/128/Hello?width=abc", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "width must be a positive integer" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeInvalidHeight(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/128/Hello?height=0", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "height must be a positive integer" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeAutoSize(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/128/Hello123", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/png" {
		t.Errorf("expected Content-Type image/png, got %s", ct)
	}
}

func TestBarcodeCustomSize(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/128/Hello?width=400&height=150", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestBarcodeInvalidDataForMethod(t *testing.T) {
	// code39 only accepts uppercase letters, digits, and specific chars; lowercase is invalid
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/api/39/invalidlowercase", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "invalid data for method 39" {
		t.Errorf("unexpected error message: %q", msg)
	}
}
