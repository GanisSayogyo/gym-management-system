# gym-management-system
Manajemen Sistem Informasi GYM menggunakan Go Lang dan Clean Architecture - Kelompok 2 Mata Kuliah Backend LanjutanPraktikum

## Menjalankan aplikasi

1. Siapkan Go sesuai `go.mod` dan database PostgreSQL kosong.
2. Salin `.env.example` ke `.env`. Isi konfigurasi database, `JWT_SECRET` lokal yang acak minimal 32 byte, dan `GYM_TIMEZONE` bila zona waktu gym berbeda.
3. Jalankan semua file `migrations/*.up.sql` sesuai urutan angka. Siapkan akun Admin dan Trainer untuk pengujian. Seed opsional tersedia di `seeds/001_initial_data.sql`.
4. Jalankan `go run .`, lalu cek `GET /api/v1/health`.

Lihat [kontrak API](docs/API.md) untuk endpoint, isi request, dan izin.

## Pengujian

```sh
go build ./...
go test ./...
```

Untuk uji API dan repository, isi `GYM_TEST_DATABASE_URL` dengan koneksi PostgreSQL uji yang boleh membuat skema. Test membuat dan membersihkan skemanya sendiri.

```sh
go test -tags=integration -count=1 ./...
```
