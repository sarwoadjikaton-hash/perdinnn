# Integrasi SiNurdin Telegram dengan Perjadin

## Fitur yang ditambahkan

- Webhook Telegram memakai `X-Telegram-Bot-Api-Secret-Token`, bukan JWT pengguna.
- ID aktivasi dibuat Admin/Superadmin untuk akun pegawai. Kode berlaku 24 jam, sekali pakai, dan database hanya menyimpan hash kode.
- `/start` meminta ID aktivasi; setelah ID valid, `chat_id` Telegram terhubung ke akun Perjadin.
- Admin dapat melihat status tautan Telegram dan daftar laporan perjalanan yang belum selesai.
- Admin dapat mengirim pengingat dengan tombol **Buat Laporan** dan **Lihat Detail**.
- Pegawai dapat mengirim uraian dan maksimal enam foto dokumentasi lewat bot, lalu mengirim laporan.
- Telegram webhook didaftarkan otomatis saat backend mulai, jika token, secret, dan URL HTTPS tersedia.
- Pengingat otomatis harian bersifat opt-in. Aktifkan `TELEGRAM_AUTO_REMINDERS=true` jika memang diinginkan.

## Konfigurasi lokal

1. Simpan `.env` lokal Anda. Jangan commit atau membagikan file tersebut.
2. Jika menyiapkan lingkungan baru, salin `.env.example` menjadi `.env`, lalu isi semua kredensial yang valid.
3. `TELEGRAM_PUBLIC_BASE_URL` harus berupa URL HTTPS publik yang meneruskan request ke port backend `8081`, misalnya URL ngrok aktif.
4. `TELEGRAM_APP_PUBLIC_URL` harus URL aplikasi web yang dapat dibuka pegawai. Jangan isi dengan URL API backend.
5. Backend akan menerapkan migrasi `000027_create_telegram_integration` saat startup.

## Jalankan di VS Code (PowerShell)

Dari folder utama proyek:

```powershell
docker compose config --quiet
docker compose build --no-cache backend
docker compose up -d --force-recreate backend
docker compose ps
docker compose logs --tail 100 backend
```

Jika memakai ngrok, biarkan `ngrok http 8081` tetap berjalan dan perbarui `TELEGRAM_PUBLIC_BASE_URL` dengan alamat HTTPS terbaru. Restart backend setelah mengubah `.env`.

## Alur pegawai

1. Admin membuka **Manajemen Telegram** pada aplikasi.
2. Admin memilih pegawai dan menekan **Buat ID Aktivasi**.
3. Admin menyampaikan kode sekali pakai kepada pegawai secara privat.
4. Pegawai membuka bot dan mengirim `/start`, lalu mengirim ID aktivasi.
5. Backend menghubungkan Telegram chat ke akun pegawai.
6. Untuk perjalanan yang belum memiliki laporan setelah tanggal akhir, pegawai dapat menerima pengingat. Tombol **Buat Laporan** memulai pengisian uraian dan foto. Tombol **Lihat Detail** membuka halaman laporan pada aplikasi web.

## Alur Admin

Pada **Manajemen Telegram**, Admin/Superadmin dapat memeriksa akun yang sudah terhubung, melihat perjalanan yang tanggal akhirnya sudah lewat dan laporannya belum selesai, lalu menekan **Kirim Pengingat**. Pengiriman manual hanya berhasil jika pegawai telah menghubungkan Telegram.

## Catatan penting

- `401 Missing Authorization Header` berasal dari middleware JWT pada binary yang berjalan sebelumnya. Source ZIP yang diterima ternyata merujuk ke package `internal/domain/telegram` dan konfigurasi `cfg.Telegram`, tetapi file package serta konfigurasi tersebut tidak disertakan. Karena itu build source lokal tidak lengkap, sedangkan container masih dapat menjalankan image lama. Patch ini menambahkan kembali package dan konfigurasi yang hilang.
- Jika file `.env` lama pernah dibagikan melalui screenshot atau ZIP, rotasi token Telegram, password database/Redis, dan JWT secret sebelum produksi.
- Gunakan database pengujian dan backup sebelum menjalankan migrasi di lingkungan produksi.
