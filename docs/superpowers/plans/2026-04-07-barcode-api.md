# Barcode API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a GET-only REST API in Go that generates and returns barcode images (PNG) for Codabar, Code 128, and Code 39 methods.

**Architecture:** Fiber v2 HTTP server with CORS enabled. Handler validates query params and delegates to a generator package. Generator uses `boombuler/barcode` to produce a scaled PNG image written directly to the response body.

**Tech Stack:** Go, Fiber v2, `github.com/boombuler/barcode`, `image/png` stdlib

---

## File Map

| File | Responsibility |
|------|----------------|
| `go.mod` / `go.sum` | Module definition and dependency lock |
| `barcode/generator.go` | Pure barcode generation: encode + scale → `image.Image` |
| `barcode/generator_test.go` | Unit tests for generator |
| `handler/barcode.go` | Fiber handler: parse params, validate, call generator, write PNG response |
| `handler/barcode_test.go` | HTTP-level tests using Fiber's test helper |
| `main.go` | App entry point: Fiber setup, CORS, route registration, PORT env |

---

## Task 1: Initialize Go Module and Install Dependencies

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Init module**

```bash
cd /Users/lintasnet/localhost/netovas-projects/barcode-api
go mod init barcode-api
```

Expected output: `go: creating new go.mod: module barcode-api`

- [ ] **Step 2: Install dependencies**

```bash
go get github.com/gofiber/fiber/v2
go get github.com/boombuler/barcode
```

Expected: both packages added to `go.mod` and `go.sum`.

- [ ] **Step 3: Commit**

```bash
git init
git add go.mod go.sum
git commit -m "chore: init go module with fiber and boombuler/barcode"
```

---

## Task 2: Barcode Generator Package (TDD)

**Files:**
- Create: `barcode/generator.go`
- Create: `barcode/generator_test.go`

- [ ] **Step 1: Write failing tests**

Create `barcode/generator_test.go`:

```go
package barcode_test

import (
	"image"
	"testing"

	gen "barcode-api/barcode"
)

func TestGenerateCode128(t *testing.T) {
	img, err := gen.Generate("code128", "Hello123", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateCode39(t *testing.T) {
	img, err := gen.Generate("code39", "HELLO", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateCodabar(t *testing.T) {
	img, err := gen.Generate("codabar", "A1234567890B", 300, 100)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 300 || bounds.Dy() != 100 {
		t.Errorf("expected 300x100, got %dx%d", bounds.Dx(), bounds.Dy())
	}
}

func TestGenerateUnknownMethod(t *testing.T) {
	_, err := gen.Generate("qrcode", "test", 300, 100)
	if err == nil {
		t.Fatal("expected error for unknown method, got nil")
	}
}

func TestGenerateEmptyData(t *testing.T) {
	_, err := gen.Generate("code128", "", 300, 100)
	if err == nil {
		t.Fatal("expected error for empty data, got nil")
	}
}

var _ image.Image = (image.Image)(nil) // ensure image package is used
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./barcode/... -v
```

Expected: FAIL with `cannot find package "barcode-api/barcode"`

- [ ] **Step 3: Implement generator**

Create `barcode/generator.go`:

```go
package barcode

import (
	"errors"
	"image"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/codabar"
	"github.com/boombuler/barcode/code128"
	"github.com/boombuler/barcode/code39"
)

// Generate creates a barcode image for the given method and data, scaled to width x height pixels.
// Supported methods: "code128", "code39", "codabar"
func Generate(method, data string, width, height int) (image.Image, error) {
	if data == "" {
		return nil, errors.New("data must not be empty")
	}

	var bc barcode.Barcode
	var err error

	switch method {
	case "code128":
		bc, err = code128.Encode(data)
	case "code39":
		bc, err = code39.Encode(data, false, false)
	case "codabar":
		bc, err = codabar.Encode(data)
	default:
		return nil, errors.New("method must be one of: codabar, code128, code39")
	}

	if err != nil {
		return nil, err
	}

	scaled, err := barcode.Scale(bc, width, height)
	if err != nil {
		return nil, err
	}

	return scaled, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./barcode/... -v
```

Expected: all 5 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add barcode/generator.go barcode/generator_test.go
git commit -m "feat: barcode generator package with code128, code39, codabar support"
```

---

## Task 3: HTTP Handler (TDD)

**Files:**
- Create: `handler/barcode.go`
- Create: `handler/barcode_test.go`

- [ ] **Step 1: Write failing tests**

Create `handler/barcode_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./handler/... -v
```

Expected: FAIL with `cannot find package "barcode-api/handler"`

- [ ] **Step 3: Implement handler**

Create `handler/barcode.go`:

```go
package handler

import (
	"bytes"
	"image/png"
	"strconv"

	"github.com/gofiber/fiber/v2"

	gen "barcode-api/barcode"
)

// Barcode handles GET /barcode and returns a PNG barcode image.
func Barcode(c *fiber.Ctx) error {
	method := c.Query("method")
	if method == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "parameter 'method' is required",
		})
	}

	validMethods := map[string]bool{"codabar": true, "code128": true, "code39": true}
	if !validMethods[method] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "method must be one of: codabar, code128, code39",
		})
	}

	data := c.Query("data")
	if data == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "parameter 'data' is required",
		})
	}

	width := 300
	if w := c.Query("width"); w != "" {
		parsed, err := strconv.Atoi(w)
		if err != nil || parsed <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "width must be a positive integer",
			})
		}
		width = parsed
	}

	height := 100
	if h := c.Query("height"); h != "" {
		parsed, err := strconv.Atoi(h)
		if err != nil || parsed <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "height must be a positive integer",
			})
		}
		height = parsed
	}

	img, err := gen.Generate(method, data, width, height)
	if err != nil {
		// Distinguish between bad input and internal error
		if isUserError(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid data for method " + method + ": " + err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate barcode",
		})
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate barcode",
		})
	}

	c.Set("Content-Type", "image/png")
	return c.Send(buf.Bytes())
}

// isUserError returns true for errors caused by invalid input data.
// boombuler/barcode returns plain errors for invalid characters — we treat all
// generator errors as user errors since method/data are the only inputs.
func isUserError(err error) bool {
	return err != nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./handler/... -v
```

Expected: all 9 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add handler/barcode.go handler/barcode_test.go
git commit -m "feat: barcode HTTP handler with param validation and PNG response"
```

---

## Task 4: Main Entry Point

**Files:**
- Create: `main.go`

- [ ] **Step 1: Create main.go**

```go
package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"barcode-api/handler"
)

func main() {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET",
	}))

	app.Get("/barcode", handler.Barcode)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("barcode-api listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
```

- [ ] **Step 2: Build to verify compilation**

```bash
go build ./...
```

Expected: no errors, binary produced.

- [ ] **Step 3: Run all tests**

```bash
go test ./... -v
```

Expected: all tests PASS.

- [ ] **Step 4: Smoke test the running server**

```bash
# Terminal 1
go run main.go

# Terminal 2
curl -o /tmp/barcode.png "http://localhost:3000/barcode?method=code128&data=Hello123"
file /tmp/barcode.png
```

Expected: `PNG image data` in file output.

Test error case:
```bash
curl -s "http://localhost:3000/barcode?data=Hello" | jq .
```

Expected:
```json
{ "error": "parameter 'method' is required" }
```

Test custom port:
```bash
PORT=8080 go run main.go
curl -o /tmp/barcode2.png "http://localhost:8080/barcode?method=code39&data=HELLO&width=400&height=120"
file /tmp/barcode2.png
```

Expected: `PNG image data`.

- [ ] **Step 5: Commit**

```bash
git add main.go
git commit -m "feat: wire up fiber app with CORS, routes, and PORT env override"
```

---

## Self-Review

**Spec coverage check:**
- [x] GET /barcode endpoint — Task 3 & 4
- [x] method parameter (codabar, code128, code39) — Task 2 & 3
- [x] data parameter — Task 2 & 3
- [x] width/height parameters with defaults 300/100 — Task 3
- [x] Response: Content-Type: image/png — Task 3
- [x] Error responses as JSON with `error` key — Task 3
- [x] CORS AllowOrigins=* AllowMethods=GET — Task 4
- [x] PORT env var override, default 3000 — Task 4
- [x] All error cases documented in spec — Task 3

**No placeholders:** All steps contain actual code and commands.

**Type consistency:** `gen.Generate(method, data string, width, height int) (image.Image, error)` used consistently across Task 2 and Task 3.
