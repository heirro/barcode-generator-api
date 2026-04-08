# Barcode API

REST API untuk generate barcode image. Mendukung metode **Code 128** dan **Code 39**. Response berupa gambar PNG langsung di body.

## API

### `GET /api/:method/:data`

| Segmen/Parameter | Wajib | Default | Keterangan |
|------------------|-------|---------|------------|
| `:method`        | Ya    | —       | `128` (Code 128) atau `39` (Code 39) |
| `:data`          | Ya    | —       | Isi barcode |
| `width`          | Tidak | auto    | Lebar gambar (px, integer positif) |
| `height`         | Tidak | auto    | Tinggi gambar (px, integer positif) |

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

## Menjalankan Lokal (Development)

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

```bash
cp .env.example .env
```

Edit `.env` sesuai kebutuhan:

```env
PORT=3000
```

### Development dengan Air (live reload)

```bash
make dev
```

Server otomatis restart setiap ada perubahan file `.go`.

### Menjalankan Tests

```bash
make test
```

---

## Deploy dengan Docker Compose

### Prasyarat

- [Docker](https://docs.docker.com/get-docker/)

### Setup Environment

```bash
cp .env.example .env
```

Edit `.env`:

```env
PORT=3000
```

### Jalankan

```bash
make up
```

Atau langsung:

```bash
docker compose up -d --build
```

### Perintah Lainnya

| Command | Fungsi |
|---------|--------|
| `make up` | Build image + jalankan di background |
| `make down` | Stop dan hapus container |
| `make restart` | Restart container |
| `make logs` | Follow logs container |
| `make deploy` | Jalankan test lalu deploy (`make up`) |

---

## Environment Variables

| Variabel | Default | Keterangan |
|----------|---------|------------|
| `PORT`   | `3000`  | Port server |

---

## Struktur Project

```
barcode-api/
├── main.go                  # Entry point: Fiber app, logger, CORS, routing
├── handler/
│   ├── barcode.go           # HTTP handler GET /api/:method/:data
│   └── barcode_test.go
├── barcode/
│   ├── generator.go         # Logic generate barcode image
│   └── generator_test.go
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── .env.example
├── .dockerignore
├── go.mod
└── go.sum
```
