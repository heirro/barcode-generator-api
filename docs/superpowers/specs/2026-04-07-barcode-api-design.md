# Barcode API — Design Spec

**Date:** 2026-04-07  
**Status:** Approved

---

## Overview

REST API untuk generate barcode image. Hanya menyediakan GET endpoint yang mengembalikan gambar PNG langsung di response body. Mendukung tiga metode barcode: Codabar, Code 128, dan Code 39.

---

## Stack

| Komponen | Pilihan |
|----------|---------|
| Language | Go |
| Framework | Fiber v2 (`github.com/gofiber/fiber/v2`) |
| CORS Middleware | `github.com/gofiber/fiber/v2/middleware/cors` |
| Barcode Library | `github.com/boombuler/barcode` |
| Image Encoding | `image/png` (stdlib) |

---

## Project Structure

```
barcode-api/
├── main.go
├── handler/
│   └── barcode.go       # HTTP handler (Fiber ctx)
├── barcode/
│   └── generator.go     # barcode generation logic
├── go.mod
└── go.sum
```

---

## API Design

### Endpoint

```
GET /barcode
```

### Query Parameters

| Parameter | Required | Type | Default | Keterangan |
|-----------|----------|------|---------|------------|
| `method` | Ya | string | — | Metode barcode: `codabar`, `code128`, `code39` |
| `data` | Ya | string | — | Isi barcode |
| `width` | Tidak | integer (px) | `300` | Lebar gambar output |
| `height` | Tidak | integer (px) | `100` | Tinggi gambar output |

### Response Sukses

```
HTTP 200
Content-Type: image/png
Body: <PNG bytes>
```

### Response Error

```
HTTP 400 / 500
Content-Type: application/json
Body: { "error": "<pesan error>" }
```

### Contoh Request

```
GET /barcode?method=code128&data=Hello123
GET /barcode?method=codabar&data=A1234567890B&width=400&height=120
GET /barcode?method=code39&data=HELLO&width=250
```

---

## Validasi Data per Metode

| Metode | Karakter yang Valid |
|--------|---------------------|
| `codabar` | Angka `0-9`, karakter `- $ : / . +`, start/stop `A B C D` |
| `code39` | Huruf kapital `A-Z`, angka `0-9`, dan `- . $ / + % SPACE` |
| `code128` | Semua ASCII printable (0x20–0x7E) |

---

## Error Handling

| Kondisi | HTTP Code | Pesan |
|---------|-----------|-------|
| `method` tidak diisi | 400 | `"parameter 'method' is required"` |
| `method` tidak valid | 400 | `"method must be one of: codabar, code128, code39"` |
| `data` tidak diisi | 400 | `"parameter 'data' is required"` |
| `data` tidak valid untuk metode | 400 | `"invalid data for method <method>"` |
| `width` bukan angka positif | 400 | `"width must be a positive integer"` |
| `height` bukan angka positif | 400 | `"height must be a positive integer"` |
| Error internal saat generate | 500 | `"failed to generate barcode"` |

---

## Konfigurasi

| Env Var | Default | Keterangan |
|---------|---------|------------|
| `PORT` | `3000` | Port server |

---

## CORS

Semua origin diizinkan, hanya method GET:

```go
app.Use(cors.New(cors.Config{
    AllowOrigins: "*",
    AllowMethods: "GET",
}))
```

---

## Flow

```
GET /barcode?method=code128&data=123456&width=300&height=100
        |
        v
    Handler (validasi params)
        |
        v
    Generator (pilih metode, buat barcode, scale ke ukuran)
        |
        v
    Response: Content-Type: image/png, body = PNG bytes
```
