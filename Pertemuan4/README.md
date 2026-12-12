# Tugas 4 — Simple API CRUD Profile (Gin + GORM + PostgreSQL)

REST API CRUD **Profile** yang terhubung ke PostgreSQL memakai GORM, disusun dengan
**layered architecture** (handler → usecase → repository) mengikuti boilerplate
[micro_users](https://gitlab.com/nusacode1/golang/learn/micro_users).
Redis dipakai sebagai cache detail profile (opsional, default nonaktif).

## Struktur Folder

```
Pertemuan4/
├── main.go                         # entry point: load env, open koneksi, route, graceful shutdown
├── environment/config.json         # konfigurasi server, postgres, redis
├── app/
│   ├── route/profile.go            # wiring dependency + daftar endpoint
│   └── features/profile/
│       ├── handler/                # baca request (body/param/query) + kirim response
│       ├── usecase/                # proses bisnis (validasi email unik, mapping, cache)
│       ├── repository/
│       │   ├── postgres/           # query CRUD ke database via GORM
│       │   └── cache/              # get/set/delete cache redis (no-op jika redis off)
│       └── utils/dto/              # kontrak request & response
├── common/
│   ├── config/                     # koneksi postgres, redis, load environment
│   ├── dto/                        # format response API & meta usecase
│   ├── handler/api|log/            # helper response JSON & logger
│   └── helper/                     # helper waktu
├── internal/model/postgres/        # model tabel GORM (profile)
└── doc/tugas4.postman_collection.json
```

### Kontrak antar layer

| Layer      | Input                                   | Output                                         |
|------------|-----------------------------------------|------------------------------------------------|
| Handler    | `*gin.Context`                          | JSON `{meta, data}`                            |
| Usecase    | `dto.ProfileRequest` / `id` / list req  | `MetaUsecaseResponse` + `dto.ProfileResponse`  |
| Repository | `*model.Profile` / `id` / filter        | `model.Profile` + `error`                      |

Handler tidak menyentuh database, usecase tidak membaca `gin.Context`, repository tidak berisi logika bisnis.

## Cara Menjalankan

1. Pastikan PostgreSQL berjalan dan database sudah dibuat:
   ```sql
   CREATE DATABASE tugas4_golang_nusacode;
   ```
2. Sesuaikan `environment/config.json` (user/password postgres). Tabel `profile` dibuat otomatis
   (`auto_migrate: true`).
3. (Opsional) Aktifkan Redis: set `redis.enabled` ke `true` dan isi host/password.
4. Jalankan:
   ```bash
   go mod tidy
   go run .
   ```
   Server berjalan di `http://localhost:8080`.

## Endpoint

Base URL: `http://localhost:8080/tugas4/v1/profiles`

| Method | Path    | Keterangan                                             |
|--------|---------|--------------------------------------------------------|
| POST   | `/`     | Buat profile                                           |
| GET    | `/`     | List profile (`?page=1&limit=10&search=nama/email`)    |
| GET    | `/:id`  | Detail profile (pakai cache jika redis aktif)          |
| PUT    | `/:id`  | Update seluruh data profile                            |
| DELETE | `/:id`  | Hapus profile (soft delete)                            |
| GET    | `/health` (root) | Health check                                  |

### Body (POST / PUT)

```json
{
  "full_name": "Sahid Jafar",
  "email": "sahid@example.com",
  "phone": "08123456789",
  "gender": "male",
  "birth_date": "2000-05-17",
  "address": "Bandung",
  "bio": "Belajar Golang"
}
```

Validasi: `full_name` wajib (3–150 karakter), `email` wajib & format email & unik,
`phone` angka 8–20 digit, `gender` = `male`/`female`, `birth_date` format `YYYY-MM-DD`.

### Format Response

```json
{
  "meta": {
    "title": "success",
    "message": "profile berhasil dibuat",
    "time": "2026-12-12T09:38:16+07:00"
  },
  "data": { "id": 1, "full_name": "Sahid Jafar", "...": "..." }
}
```

Jika gagal, `meta.error` berisi pesan error dan `data` bernilai `null`.

| HTTP | Kondisi                                  |
|------|------------------------------------------|
| 200  | Berhasil (list, detail, update, delete)  |
| 201  | Profile berhasil dibuat                  |
| 400  | Body / query / id tidak valid            |
| 404  | Profile tidak ditemukan                  |
| 409  | Email sudah digunakan                    |
| 500  | Error server / database                  |

## Contoh cURL

```bash
curl -X POST http://localhost:8080/tugas4/v1/profiles \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Sahid Jafar","email":"sahid@example.com","gender":"male"}'

curl "http://localhost:8080/tugas4/v1/profiles?page=1&limit=10&search=sahid"
curl http://localhost:8080/tugas4/v1/profiles/1

curl -X PUT http://localhost:8080/tugas4/v1/profiles/1 \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Sahid Jafar","email":"sahid@example.com","address":"Jakarta"}'

curl -X DELETE http://localhost:8080/tugas4/v1/profiles/1
```

Koleksi Postman tersedia di [doc/tugas4.postman_collection.json](doc/tugas4.postman_collection.json).
