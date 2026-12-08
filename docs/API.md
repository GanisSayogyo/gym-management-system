# Gym Management API

Endpoint operasional memakai awalan `/api/v1`. Gunakan UUID pada parameter `:id` dan `Authorization: Bearer <token>` pada endpoint yang memerlukan login. Request yang membawa data menggunakan `Content-Type: application/json`.

## Endpoint

| Resource | Method dan path | Akses |
|---|---|---|
| Autentikasi | `POST /auth/login` | Publik |
| Profil akun | `GET /auth/me` | Admin dan Trainer, profil sendiri |
| Member | `GET /members`, `POST /members`, `GET /members/:id`, `PUT /members/:id`, `PATCH /members/:id`, `DELETE /members/:id` | Admin |
| Paket membership | `GET /membership-plans`, `POST /membership-plans`, `GET /membership-plans/:id`, `PUT /membership-plans/:id`, `PATCH /membership-plans/:id`, `DELETE /membership-plans/:id` | Admin |
| Membership | `GET /memberships`, `POST /memberships`, `GET /memberships/:id`, `PATCH /memberships/:id/status` | Admin |
| Pembayaran | `GET /payments`, `POST /payments`, `GET /payments/:id`, `PATCH /payments/:id/status` | Admin |
| Profil trainer | `GET /trainers`, `GET /trainers/:id` | Admin atau Trainer untuk profil sendiri |
| Pengelolaan trainer | `POST /trainers`, `PUT /trainers/:id`, `DELETE /trainers/:id` | Admin |
| Jadwal latihan | `GET /training-schedules`, `GET /training-schedules/:id`, `PATCH /training-schedules/:id/status` | Admin atau Trainer untuk jadwal sendiri. Trainer dapat menandai sesi sendiri selesai. |
| Pengelolaan jadwal | `POST /training-schedules`, `PUT /training-schedules/:id`, `DELETE /training-schedules/:id` | Admin |
| Kehadiran | `GET /attendances`, `GET /attendances/:id`, `POST /attendances/check-in`, `PATCH /attendances/:id/check-out` | Admin |
| Kesehatan database | `GET /health` | Publik |

## Isi request dan aturan

- Login menerima `username` dan `password`. Respons sukses memuat token, waktu kedaluwarsa, dan profil akun.
- Member menerima `name`, `email`, `phone`, dan `address`. Pada PATCH, field yang dilewatkan tetap dipertahankan. `phone` dan `address` bisa dihapus dengan nilai `null`.
- Paket membership menerima `name`, `price`, `duration_days`, `description`, dan `is_active`. Paket baru aktif secara bawaan.
- Membership menerima `member_id`, `plan_id`, dan `start_date` opsional dengan format `YYYY-MM-DD`. Tanggal mulai bawaan adalah hari ini dalam `GYM_TIMEZONE`. Masa berlaku mengikuti durasi paket dan mencakup `end_date`. Membership baru berstatus `pending`. Pakai `?member_id=<UUID>` untuk riwayat member.
- Pembayaran menerima `membership_id`, `amount`, `payment_method`, dan `status` opsional dengan nilai bawaan `pending`. Nominal mengikuti harga penuh paket saat pembayaran dicatat. Satu membership memiliki maksimal satu catatan pembayaran. Status `paid` dan aktivasi membership disimpan dalam satu transaksi. Status pembayaran yang sudah `paid` tidak dapat diturunkan. Pakai `?membership_id=<UUID>` untuk memfilter pembayaran.
- Profil trainer menerima `user_id`, `specialization`, dan `phone`. `user_id` merujuk pada akun dengan peran Trainer.
- Jadwal menerima `member_id`, `trainer_id`, `start_at`, `end_at`, dan `notes`. Waktu memakai RFC3339. Jadwal baru berstatus `scheduled`. Jadwal `scheduled` dan `completed` memblokir intervalnya. Dua sesi boleh bersambung pada waktu yang sama. Detail jadwal menyertakan ID dan nama member. Jadwal `cancelled` dan `completed` menjadi status akhir.
- Semua endpoint `/status` menerima objek JSON dengan field `status`. Membership dapat diaktifkan setelah dibayar, dibatalkan, atau ditandai `expired` setelah akhir masa berlaku. Detail dan daftar menampilkan `expired` untuk membership aktif yang melewati `end_date`. Check-in juga memeriksa tanggal berlaku. Endpoint status dapat menyimpan penandaan `expired` ke database.
- Check-in menerima `member_id`. Check-in dan check-out memakai jam server. Check-out tidak memerlukan body. Check-out kedua pada ID yang sama menghasilkan `409`. Pakai `?member_id=<UUID>` untuk riwayat kehadiran member.

Respons JSON memakai `success` dan `message`, serta `data` atau `errors` sesuai operasi. Berhasil membuat resource menghasilkan `201` dan header `Location`. Berhasil menghapus resource menghasilkan `204`. Validasi field menghasilkan `422`, format request yang salah `400`, kredensial atau token salah `401`, akses ditolak `403`, data hilang `404`, dan konflik `409`.

Catatan integrasi. Aplikasi menyimpan akun yang sudah dibuat di PostgreSQL. Siapkan akun Admin dan Trainer dengan password bcrypt yang diketahui tim untuk demonstrasi. Logout opsional belum diaktifkan.
