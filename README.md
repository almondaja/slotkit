# SlotKit

**Template booking slot online + pembayaran DP** untuk bisnis apa pun yang menjual
waktu per jam: lapangan futsal, lapangan badminton, studio musik, salon, rental
PlayStation, dan banyak lagi. Pelanggan memesan jadwal sendiri tanpa login, membayar
DP lewat Midtrans Snap, lalu langsung mendapat kode booking. Pemilik mendapat
dashboard untuk memantau jadwal, pembayaran, dan booking manual.

- **Demo langsung:** https://slotkit-demo.vercel.app
- **Halaman admin demo:** https://slotkit-demo.vercel.app/#admin
- **Repo GitHub:** https://github.com/almondaja/slotkit

## Satu kode, banyak jenis usaha

SlotKit tidak terikat ke satu jenis bisnis. Nama usaha, tagline, label unit
("Lapangan", "Studio", "Ruang", "Unit"), warna tema, daftar unit, dan harga per
jam semuanya berasal dari database — bisa diganti tanpa mengubah kode.

Seeder demo sudah menyiapkan beberapa **preset** siap pakai (`SEED_PRESET`):

| Preset | Contoh bisnis | Label unit | Kisaran harga/jam |
|---|---|---|---|
| `futsal` (default) | Futsal Bagja | Lapangan | Rp 70.000 – 180.000 |
| `badminton` | GOR Smash | Lapangan | Rp 50.000 – 110.000 |
| `studio` | Studio Nada | Studio | Rp 65.000 – 200.000 |
| `salon` | Salon Kirana | Ruang | Rp 60.000 – 125.000 |
| `rental` | Rental PS Joy | Unit | Rp 20.000 – 45.000 |

## Fitur utama

**Untuk pelanggan** (tanpa daftar akun):

- Pilih unit, tanggal (7 hari ke depan), dan jam — tiap jam berstatus
  **tersedia**, **ditahan**, atau **terisi**.
- Isi nama dan nomor WhatsApp, lalu bayar DP lewat popup Midtrans Snap.
- Halaman invoice menampilkan total harga, DP yang sudah dibayar, **sisa tagihan
  yang dibayar di tempat**, hitungan mundur masa tahan slot, dan status yang ikut
  terbarui otomatis.
- Link invoice bisa dibuka ulang kapan saja, disalin, atau dibagikan lewat
  WhatsApp. Tombol **Cek Status Pembayaran** menyinkronkan status langsung ke
  Midtrans bila webhook telat sampai.

**Untuk pemilik** (buka `#admin`, login username dan password):

- Ringkasan hari ini: jumlah booking, DP masuk, dan sisa tagihan.
- Kalender booking harian dan mingguan.
- Tambah unit baru dan lihat daftar unit beserta harga mulai per jam.
- Buat booking manual (misalnya pesanan via telepon atau datang langsung).
- Tandai lunas dan batalkan booking.

**Yang bisa disesuaikan untuk usaha Anda:**

- `business_name`, `tagline`, `logo_url`, dan `theme_color` (warna brand langsung
  diterapkan ke seluruh halaman pelanggan).
- `resource_label` — sebutan unit di halaman pelanggan dan admin.
- `default_dp_percent`, `open_hour`, `close_hour`, `hold_minutes`.
- Jumlah unit dan harga per jam, terpisah untuk hari kerja dan akhir pekan
  (jam ramai bisa dibedakan).

Pengaturan di atas disimpan di tabel `settings` dan bisa diubah lewat dashboard
admin/API (`PUT /api/admin/settings`) atau seed preset.

## Kenapa aman dan andal

- **Anti booking ganda di level database** — dua orang yang berebut slot sama
  pada saat bersamaan tidak mungkin sama-sama berhasil.
- **Slot ditahan 15 menit** selama menunggu pembayaran, lalu dilepas otomatis
  jika tidak dibayar, sehingga jadwal tidak terkunci selamanya.
- **Status pembayaran hanya berubah lewat notifikasi resmi Midtrans** yang
  sudah diverifikasi tanda tangannya — bukan dari redirect browser.
- **Harga dan nominal DP dihitung di server**, jadi tidak bisa dimanipulasi
  dari sisi pelanggan.
- **Notifikasi pembayaran tidak dobel** walau Midtrans mengirim ulang pesan
  yang sama.
- **Pembayaran telat** setelah slot dilepas ditandai untuk dicek admin.
- Zona waktu **Asia/Jakarta (WIB)**, semua nominal dalam **Rupiah**, seluruh
  tampilan berbahasa Indonesia.

## Coba demo

1. Buka https://slotkit-demo.vercel.app dan coba alur pelanggan: pilih unit,
   tanggal, jam, isi nama dan WhatsApp, lalu lanjut ke pembayaran.
2. Demo memakai **Midtrans mode sandbox** — tidak ada uang sungguhan yang
   ditagih. Contoh kartu uji: `4811 1111 1111 1114`, CVV `123`, OTP `112233`.
3. Untuk melihat dashboard admin, buka https://slotkit-demo.vercel.app/#admin
   lalu login dengan username `admin` dan password `admin123`.

## Spesifikasi singkat

| Aspek | Keterangan |
|---|---|
| Jenis | Template aplikasi web, mobile-first (nyaman dipakai dari HP) |
| Akses pelanggan | Tanpa login — cukup nama dan nomor WhatsApp |
| Akses admin | Login username dan password (JWT) |
| Pembayaran | Midtrans Snap (mode sandbox untuk demo, production untuk usaha nyata) |
| Database | PostgreSQL (Neon/Supabase) |
| Teknologi | Backend Go (chi + pgx), frontend React + Vite + Tailwind |
| Hosting | Vercel (frontend & backend), atau Render/Railway untuk backend |
| Bahasa | Indonesia, zona waktu Asia/Jakarta, mata uang Rupiah |

## Yang Anda dapatkan

- Source code lengkap backend + frontend (monorepo `backend/` dan `frontend/`).
- 5 preset data demo (`SEED_PRESET`) dan runner migrasi (`go run ./cmd/migrate`).
- Panduan teknis [DEPLOY.md](DEPLOY.md), daftar skenario uji
  [TEST-CASES.md](TEST-CASES.md), dan contoh konfigurasi [.env.example](.env.example).
- Lisensi komersial — lihat [LICENSE.md](LICENSE.md).

## Cara membeli

Harga dan paket pemasangan dapat ditanyakan lewat email
**audreyraymond14@gmail.com** dengan subjek "Beli SlotKit". Produk ini juga
tercantum di halaman produk portofolio:
https://website-audrey-raymond.vercel.app/produk

## Untuk developer

Panduan teknis (menjalankan lokal, migrasi database, deploy, konfigurasi
Midtrans, troubleshooting, dan daftar endpoint API) ada di [DEPLOY.md](DEPLOY.md).
Daftar skenario pengujian ada di [TEST-CASES.md](TEST-CASES.md), dan daftar
environment variable ada di [.env.example](.env.example).
