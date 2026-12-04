# Simple API CRUD In Memory

Tugas Pembelajaran 2: REST API CRUD product dengan Go standard library (`net/http` + `encoding/json`). Data disimpan in memory pada `[]Product`, jadi data akan kembali ke data awal setiap server di-restart.

## Menjalankan

```bash
go run main.go
```

Server berjalan di `http://localhost:8080`.

## Struktur Product

```json
{
  "id": 1,
  "name": "Laptop Asus",
  "category": "elektronik",
  "price": 8500000,
  "stock": 10
}
```

## Endpoint

| Method | Endpoint         | Keterangan                                   |
|--------|------------------|----------------------------------------------|
| GET    | /products        | Ambil semua product (+ filtering & pagination) |
| GET    | /products/{id}   | Ambil product berdasarkan id                 |
| POST   | /products        | Tambah product baru                          |
| PUT    | /products/{id}   | Ubah product                                 |
| DELETE | /products/{id}   | Hapus product                                |

### Filtering & Pagination (GET /products)

| Query       | Contoh          | Keterangan                                  |
|-------------|-----------------|---------------------------------------------|
| `name`      | `name=laptop`   | Nama mengandung teks (tidak case-sensitive) |
| `category`  | `category=buku` | Kategori sama persis (tidak case-sensitive) |
| `min_price` | `min_price=100000` | Harga minimal                            |
| `max_price` | `max_price=1000000` | Harga maksimal                          |
| `page`      | `page=2`        | Halaman, default `1`                        |
| `limit`     | `limit=5`       | Jumlah data per halaman, default `10`, maks `100` |

## Validasi

- `name`: wajib diisi, 3–100 karakter (spasi di awal/akhir dibuang)
- `price`: wajib lebih besar dari 0
- `stock`: tidak boleh negatif
- Body harus JSON valid, tanpa field yang tidak dikenal

## Format Response

Sukses:

```json
{
  "success": true,
  "message": "berhasil mengambil data product",
  "data": [ ... ],
  "meta": { "page": 1, "limit": 10, "total_items": 5, "total_pages": 1 }
}
```

Error:

```json
{
  "success": false,
  "message": "validasi gagal",
  "errors": { "name": "name wajib diisi", "price": "price harus lebih besar dari 0" }
}
```

| Status | Kapan                                                      |
|--------|------------------------------------------------------------|
| 200    | Berhasil GET / PUT / DELETE                                |
| 201    | Berhasil POST                                              |
| 400    | id bukan angka, JSON rusak, tipe field salah, query salah  |
| 404    | Product atau route tidak ditemukan                         |
| 405    | Method tidak didukung (mis. `PATCH /products/1`)           |
| 422    | Validasi `name` / `price` / `stock` gagal                  |
| 500    | Panic di server (ditangkap middleware)                     |

## Contoh Test dengan curl

```bash
# Ambil semua product
curl http://localhost:8080/products

# Filtering + pagination
curl "http://localhost:8080/products?category=elektronik&min_price=200000&page=1&limit=1"

# Ambil product id 2
curl http://localhost:8080/products/2

# Tambah product
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Monitor LG","category":"elektronik","price":2000000,"stock":5}'

# Ubah product id 6
curl -X PUT http://localhost:8080/products/6 \
  -H "Content-Type: application/json" \
  -d '{"name":"Monitor LG 27","category":"elektronik","price":2500000,"stock":3}'

# Hapus product id 6
curl -X DELETE http://localhost:8080/products/6

# Contoh error validasi (422)
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"name":"","price":0}'
```

> Di PowerShell gunakan `curl.exe` (bukan alias `curl`), atau test lewat Postman.
