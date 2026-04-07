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
	app.Get("/barcode", handler.Barcode)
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
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code128&data=Hello123", nil)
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

func TestBarcodeCodabarSuccess(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=codabar&data=A1234567890B", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestBarcodeCode39Success(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code39&data=HELLO", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestBarcodeMissingMethod(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?data=Hello123", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "parameter 'method' is required" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeMissingData(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code128", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "parameter 'data' is required" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeInvalidMethod(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=qrcode&data=test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "method must be one of: codabar, code128, code39" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestBarcodeInvalidWidth(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code128&data=Hello&width=abc", nil)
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
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code128&data=Hello&height=0", nil)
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

func TestBarcodeCustomSize(t *testing.T) {
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=code128&data=Hello&width=400&height=150", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestBarcodeInvalidDataForMethod(t *testing.T) {
	// codabar only accepts digits and specific chars; lowercase letters are invalid
	app := newApp()
	req := httptest.NewRequest(http.MethodGet, "/barcode?method=codabar&data=invalidchars", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	if msg := decodeError(t, resp); msg != "invalid data for method codabar" {
		t.Errorf("unexpected error message: %q", msg)
	}
}
