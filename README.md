# Barcode API

REST API untuk generate barcode image. Mendukung metode **Codabar**, **Code 128**, dan **Code 39**. Response berupa gambar PNG langsung di body.

## API

### `GET /api/:method/:data`

| Segmen/Parameter | Wajib | Default | Keterangan |
|------------------|-------|---------|------------|
| `:method`        | Ya    | —       | `128` (Code 128) atau `39` (Code 39) |
| `:data`          | Ya    | —       | Isi barcode |
| `width`          | Tidak | `300`   | Lebar gambar (px, integer positif) |
| `height`         | Tidak | `100`   | Tinggi gambar (px, integer positif) |

**Response sukses:** `Content-Type: image/png`, body berisi PNG bytes.

**Response error:** `Content-Type: application/json`
```json
{ "error": "pesan error" }
```

**Contoh:**
```
GET /api/128/LJN12345
GET /api/128/LJN12345?width=300&height=100
GET /api/39/HELLO?width=250&height=80
```

---

## Menjalankan Lokal

### Prasyarat

- [Go 1.23+](https://golang.org/dl/)
- [Air](https://github.com/air-verse/air) — live reload untuk development

### Install Air

```bash
go install github.com/air-verse/air@latest
```

### Clone & Install Dependensi

```bash
git clone <repo-url>
cd barcode-api
go mod download
```

### Setup Environment

Salin file contoh lalu sesuaikan:

```bash
cp .env.example .env
```

Isi `.env`:

```env
PORT=3000
```

### Development dengan Air (live reload)

```bash
air
```

Server akan otomatis restart setiap ada perubahan file `.go`. Default berjalan di `http://localhost:3000`.

Untuk custom port:
```bash
PORT=8080 air
```

Konfigurasi air bisa dikustomisasi lewat file `.air.toml` di root project (opsional). Air akan menggunakan konfigurasi default jika file tidak ada.

### Tanpa Air (run biasa)

```bash
go run main.go
```

Atau build dulu lalu jalankan binary-nya:

```bash
go build -o barcode-api .
./barcode-api
```

### Menjalankan Tests

```bash
go test ./...
```

Verbose:
```bash
go test ./... -v
```

---

## Environment Variables

| Variabel | Default | Keterangan |
|----------|---------|------------|
| `PORT`   | `3000`  | Port server |

---

## Deploy

### Docker

Buat `Dockerfile` di root project:

Buat `Dockerfile` dan `.dockerignore` di root project.

`Dockerfile`:
```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o barcode-api .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/barcode-api .
CMD ["./barcode-api"]
```

`.dockerignore`:
```
.env
tmp/
.git/
*.md
```

> **Catatan:** `.env` tidak boleh masuk ke image Docker. PORT di-pass lewat `-e` atau `--env-file` saat `docker run`.

Build image:

```bash
docker build -t barcode-api .
```

Jalankan di background dengan port dari `.env` (misal PORT=3113):

```bash
docker run -d --name barcode-api --env-file .env -p 3113:3113 barcode-api
```

Atau tanpa `.env`, langsung lewat `-e`:

```bash
docker run -d --name barcode-api -e PORT=3113 -p 3113:3113 barcode-api
```

Cek status:

```bash
docker ps
docker logs barcode-api
```

Stop:

```bash
docker stop barcode-api
```

### Fly.io

1. Install [flyctl](https://fly.io/docs/hands-on/install-flyctl/) dan login:

```bash
fly auth login
```

2. Inisialisasi app (jalankan sekali):

```bash
fly launch
```

Fly akan mendeteksi Go project dan membuat `fly.toml` secara otomatis. Pastikan `internal_port` di `fly.toml` sesuai dengan PORT yang dipakai (default: `3000`).

3. Deploy:

```bash
fly deploy
```

4. Buka di browser:

```bash
fly open /barcode?method=code128&data=Hello123
```

### Railway / Render

Keduanya mendukung deploy langsung dari GitHub. Cukup:

1. Connect repo
2. Set environment variable `PORT` jika diperlukan (Railway/Render biasanya inject `PORT` otomatis)
3. Set start command: `go run main.go` atau `./barcode-api` jika pakai build step

---

## Struktur Project

```
barcode-api/
├── main.go              # Entry point: Fiber app, CORS, routing
├── handler/
│   ├── barcode.go       # HTTP handler GET /barcode
│   └── barcode_test.go
├── barcode/
│   ├── generator.go     # Logic generate barcode image
│   └── generator_test.go
├── go.mod
└── go.sum
```
