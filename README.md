# Simple Order & Stock Management App

Aplikasi web sederhana untuk mengelola produk, stok, dan pesanan. Dibuat untuk Junior Fullstack Engineer Technical Test.

> Status: In Development

## Features

- User list untuk pemilihan customer.
- Product catalog dan product management.
- Create order dengan satu atau lebih produk.
- Pengurangan stok secara otomatis.
- Validasi stok dan rollback transaksi.
- Order history dan order detail.
- Cancel order dengan pengembalian stok satu kali.
- Concurrency-safe stock management.

## Tech Stack

| Area | Technology |
|---|---|
| Backend | Go |
| API | REST API |
| Database | PostgreSQL |
| Frontend | Vue 3 / Nuxt atau React / Next.js |
| Language | TypeScript (recommended) |
| Local Environment | Docker Compose (recommended) |

Perbarui tabel ini sesuai teknologi yang benar-benar digunakan.

## Documentation

Dokumentasi lengkap tersedia di folder [`docs/`](./docs/README.md):

- [PRD](./docs/PRD.md)
- [Architecture](./docs/ARCHITECTURE.md)
- [Database Design](./docs/DATABASE.md)
- [REST API Contract](./docs/API.md)
- [Testing Strategy](./docs/TESTING.md)
- [Implementation Plan](./docs/IMPLEMENTATION_PLAN.md)

Instruksi coding agent tersedia pada [`AGENTS.md`](./AGENTS.md).

## Project Structure

```text
.
├── AGENTS.md
├── README.md
├── docker-compose.yml
├── .env.example
├── docs/
├── backend/
└── frontend/
```

## Prerequisites

Sesuaikan versi dan kebutuhan berdasarkan implementasi aktual:

- Go
- PostgreSQL atau Docker
- Node.js dan package manager yang sesuai dengan frontend
- Git

## Environment Configuration

1. Salin `.env.example` menjadi `.env`.
2. Isi konfigurasi database dan port aplikasi.
3. Jangan commit file `.env`.

Contoh variabel backend:

```env
APP_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/order_stock?sslmode=disable
FRONTEND_ORIGIN=http://localhost:5173
```

Contoh variabel frontend:

```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

Nama variabel di atas merupakan contoh. Sesuaikan dengan konfigurasi aktual.

## Run Locally

Petunjuk berikut perlu disesuaikan setelah implementasi framework dan migration tool dipilih.

### 1. Start PostgreSQL

Jika menggunakan Docker Compose:

```bash
docker compose up -d db
```

### 2. Run Backend

```bash
cd backend
go mod download
# Jalankan migration menggunakan tool yang dipilih.
go run ./cmd/api
```

### 3. Run Frontend

```bash
cd frontend
npm install
npm run dev
```

Buka URL development yang ditampilkan oleh frontend framework.

## API

Base URL default:

```text
http://localhost:8080/api/v1
```

Endpoint utama:

| Method | Endpoint | Description |
|---|---|---|
| GET | `/users` | List users |
| GET | `/products` | List products |
| POST | `/products` | Create product |
| GET | `/products/{id}` | Product detail |
| PUT | `/products/{id}` | Update product and stock |
| GET | `/orders` | List orders |
| POST | `/orders` | Create order |
| GET | `/orders/{id}` | Order detail |
| POST | `/orders/{id}/cancel` | Cancel order |

Lihat [API Contract](./docs/API.md) untuk contoh payload dan cURL.

## Database

Database menggunakan migration dan seed data. Seed minimal harus berisi:
- 2 users.
- 3–5 products.

Rancangan tabel dan aturan transaksi tersedia di [Database Design](./docs/DATABASE.md).

## Testing

Jalankan test backend:

```bash
cd backend
go test ./...
```

Jalankan build frontend:

```bash
cd frontend
npm run build
```

Lihat [Testing Strategy](./docs/TESTING.md) untuk skenario pengujian penting.

## Important Business Rules

- Stok dikurangi saat order berhasil dibuat.
- Jika satu item tidak cukup stok, seluruh order harus gagal tanpa perubahan stok.
- Stok dikembalikan saat order aktif dibatalkan.
- Cancel ulang tidak boleh mengembalikan stok lagi.
- Request bersamaan tidak boleh menyebabkan stok negatif.

## Trade-offs & Known Limitations

Isi bagian ini secara jujur sebelum submission, misalnya:
- Fitur yang belum selesai.
- Test yang belum tersedia.
- Batasan implementasi.
- Keputusan teknis yang diambil untuk memenuhi batas waktu.

## Submission

Push repository ke GitHub sebagai public repository. Sertakan Postman collection atau dokumentasi API, lalu kirim sesuai instruksi technical test.

## License

For technical test and evaluation purposes.
