package handler_test

import (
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
