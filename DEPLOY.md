# SlotKit — Dokumentasi Teknis & Deploy

Dokumen ini untuk developer atau pengelola teknis: cara menjalankan, deploy, konfigurasi Midtrans, dan daftar API. Untuk pengenalan produk bagi calon pembeli, lihat [README.md](README.md).

## Stack

| Bagian | Teknologi | Deploy |
|---|---|---|
| Frontend | React + Vite + Tailwind, mobile-first | Vercel |
| Backend | Go (chi + pgx), REST API | Vercel (atau Render / Railway) |
| Database | PostgreSQL | Neon / Supabase |
| Pembayaran | Midtrans Snap, mode **SANDBOX** | — |

## Struktur

```
slotkit/
├── backend/                 # Go API
│   ├── cmd/server/          # main + handler
│   ├── cmd/migrate/         # runner semua migrations/*.sql
│   ├── seed/main.go         # seed demo (5 preset lewat SEED_PRESET)
│   ├── internal/
│   │   ├── booking/         # logika booking + anti booking ganda
│   │   ├── payment/         # Midtrans Snap + webhook idempotent
│   │   ├── auth/            # login admin (bcrypt + JWT)
│   │   ├── admin/           # handler dashboard admin
│   │   ├── timewall/        # zona waktu Asia/Jakarta + format Rupiah
│   │   └── config/ db/      # env + pool pgx
│   └── migrations/          # 0001_init.sql, 0002_needs_admin_not_blocking.sql
└── frontend/                # React + Vite + Tailwind
    └── src/ (lib/, pages/)
```

> Catatan penamaan: tabel database `fields` dan `field_rates` adalah nama
> internal untuk **unit** yang bisa dibooking (lapangan, studio, ruang, unit
> rental, dan sebagainya). Label yang tampil ke pengguna diatur lewat setting
> `resource_label` (`Lapangan`, `Studio`, `Ruang`, `Unit`, ...).

## Jalan cepat (lokal)

```bash
# 1. Database — siapkan PostgreSQL, lalu jalankan semua migrasi:
export DATABASE_URL=postgresql://user:pass@host:5432/slotkit
cd backend && go run ./cmd/migrate

# 2. Seed data demo (preset: futsal [default], badminton, studio, salon, rental):
ADMIN_PASSWORD=admin123 SEED_PRESET=studio go run ./seed

# 3. Backend:
ADMIN_JWT_SECRET=devsecret ADMIN_PASSWORD=admin123 \
  MIDTRANS_SERVER_KEY=SB-Mid-server-xxx go run ./cmd/server   # :8080

# 4. Frontend (terminal terpisah):
cd frontend && npm install && npm run dev                     # :5173
```

Login admin demo: username `admin`, password = `ADMIN_PASSWORD` yang disemai.

## Deploy

### Database — Neon / Supabase
1. Buat proyek → salin connection string (`...?sslmode=require`).
2. Dari folder `backend/` dengan `DATABASE_URL` produksi, jalankan migrasi lalu seed:
   ```bash
   go run ./cmd/migrate
   SEED_PRESET=studio ADMIN_PASSWORD=admin123 go run ./seed
   ```
   `cmd/migrate` menjalankan semua file `migrations/*.sql` berurutan (idempoten);
   isinya juga bisa ditempel manual di SQL editor Neon/Supabase.

### Backend — Render (atau Railway)
- **New Web Service** → hubungkan repo → root `backend/`.
- **Build:** `go build -o app ./cmd/server` — **Start:** `./app`.
- Environment variable: isi semua dari [`.env.example`](.env.example)
  (`DATABASE_URL`, `ADMIN_USERNAME`, `ADMIN_PASSWORD`, `ADMIN_JWT_SECRET`,
  `MIDTRANS_SERVER_KEY`, `MIDTRANS_IS_PRODUCTION=false` untuk sandbox,
  `FRONTEND_ORIGIN` = domain Vercel Anda).
- Catat URL, mis. `https://slotkit-api.onrender.com`.

### Backend — Vercel (yang dipakai sekarang)

Proyek `slotkit-api` memakai **Root Directory = `backend`**. Ini punya dua
konsekuensi operasional yang wajib diingat:

1. **JANGAN pakai tombol "Redeploy" di dashboard.** Redeploy memakai ulang
   snapshot file yang *sudah* di-root, lalu menerapkan `backend/` sekali lagi,
   sehingga build gagal dalam ~1 detik dengan
   `The specified Root Directory "backend" does not exist`.
2. **Environment variable baru hanya terbaca oleh deployment baru.** Setelah
   mengubah env di dashboard, deploy ulang lewat git:

   ```bash
   git commit --allow-empty -m "chore: rebuild untuk env baru"
   git push origin main
   ```

   Tunggu build jadi `READY`, lalu arahkan alias produksi secara manual
   (build dari git tidak otomatis jadi alias):

   ```bash
   npx vercel alias set <url-deployment-baru> slotkit-api.vercel.app \
     --scope almondajas-projects
   ```

`npx vercel deploy` dari dalam `backend/` juga gagal dengan pesan Root
Directory yang sama, dan dari root repo gagal karena symlink `@vercel/build-utils`
di Windows. Jadi **git push adalah satu-satunya jalur deploy yang andal.**

`vercel.json` memakai `"regions": ["sin1"]` (Singapura) supaya latensi ke
pengguna Indonesia jauh lebih rendah daripada default `iad1` (Virginia, AS).

Membaca log runtime (hanya tersedia saat stream masih hidup, jadi jalankan
sebelum memicu request):

```bash
npx vercel logs --deployment <dpl_id> --scope almondajas-projects
```

> Env bertipe **sensitive** di Vercel tidak bisa dibaca ulang lewat API maupun
> `vercel env pull` (yang tertulis hanya `[SENSITIVE]`). Simpan salinan nilai
> aslinya di password manager.

### Frontend — Vercel
- **New Project** → **Root Directory wajib `frontend`** (Vercel otomatis deteksi Vite).
- Environment variable **di project frontend** (mis. project `slotkit-demo`):
  - `VITE_API_URL` = URL backend di atas
  - `VITE_MIDTRANS_CLIENT_KEY` = **Client Key** dengan mode yang **sama** dengan
    server key (`SB-Mid-client-…` untuk sandbox, `Mid-client-…` untuk production)
  - (opsional) `VITE_MIDTRANS_SNAP_URL` = default sandbox sudah benar
- Domain frontend ke `FRONTEND_ORIGIN` di backend agar CORS lolos.

> **Root Directory project frontend HARUS `frontend`.** Repo ini monorepo
> (`backend/` + `frontend/`), jadi tanpa Root Directory build dijalankan di akar
> repo yang tidak punya `package.json`. Gejalanya khas:
> ```
> Cloning github.com/almondaja/slotkit (Branch: main, ...)
> Running "vercel build"
> sh: line 1: vite: command not found
> Error: [BUILD_UTILS_SPAWN_127] Command "vite build" exited with 127
> ```
> Penyebabnya: **tidak ada langkah `Installing dependencies`** sama sekali di log.
> Bandingkan dengan build yang sehat — harus ada baris ini sebelum build:
> ```
> Installing dependencies...
> added 131 packages
> Running "npm run build"
> ```
> Perbaikannya: Project Settings → **Root Directory = `frontend`** (atau
> `PATCH /v9/projects/{id}` dengan `{"rootDirectory":"frontend"}`). Setelah itu
> **selalu** perlu deployment baru — mengubah setting tidak menyembuhkan build
> lama.

> **`VITE_*` wajib di project frontend, bukan backend.** Vite hanya membaca env
> project yang membangun bundle saat *build time*, lalu menanam nilainya sebagai
> literal di dalam JS. Menaruh `VITE_MIDTRANS_CLIENT_KEY` di project backend
> (apalagi sebagai *sensitive*) **tidak berefek apa pun** — kode Go tidak
> membacanya, dan bundle frontend tetap kosong. Setelah menambah/mengubah nilai,
> frontend harus **di-build ulang**; menyimpan env saja tidak mengubah bundle
> yang sudah live.
>
> Cara memverifikasi dari bundle yang live (tanpa buka dashboard):
> ```bash
> curl -s https://slotkit-demo.vercel.app/assets/index-*.js | findstr /C:"clientKey"
> ```
> Kalau hasilnya `dataset.clientKey=""` berarti client key belum ikut ter-build.

> **Client Key ≠ Server Key.** `SB-Mid-client-…` (publik, aman ada di browser)
> untuk frontend. `SB-Mid-server-…` (rahasia) hanya untuk backend sebagai
> `MIDTRANS_SERVER_KEY`. Jangan pernah menukar keduanya.

#### Prefix key: `SB-` vs `Mid-` (sumber kebingungan paling sering)

Key **tidak** "berawalan `Mid-`" dalam kedua mode. Prefix yang menentukan mode:

| Mode | Server Key (backend) | Client Key (frontend) | Host Snap | `MIDTRANS_IS_PRODUCTION` |
|---|---|---|---|---|
| Sandbox | `SB-Mid-server-…` | `SB-Mid-client-…` | `app.sandbox.midtrans.com` | `false` |
| Production | `Mid-server-…` | `Mid-client-…` | `app.midtrans.com` | `true` |

`SB-Mid-server-…` **tidak** diawali `Mid-` — ia diawali `SB-`; substring
`Mid-server` ada di tengah. Jadi kalau di env terlihat "ada `Mid-`-nya", itu
belum tentu key production. Yang benar-benar production adalah yang karakternya
diawali `Mid-` **tanpa** `SB-` di depan.

#### Resep pasti Opsi A (semua sandbox)

Keempat nilai harus satu mode. Kalau salah satu berbeda, Snap gagal walau
kode booking tetap dibuat.

1. Backend (project `slotkit-api`) → `MIDTRANS_SERVER_KEY` = **Server Key**
   dari https://dashboard.sandbox.midtrans.com → Settings → Access Keys
   (bentuknya `SB-Mid-server-…`).
2. Backend → `MIDTRANS_IS_PRODUCTION` = `false`.
3. Frontend (project `slotkit-demo`) → `VITE_MIDTRANS_CLIENT_KEY` = **Client Key**
   dari dashboard **sandbox** yang sama (bentuknya `SB-Mid-client-…`).
4. Frontend → biarkan `VITE_MIDTRANS_SNAP_URL` kosong (default sandbox).
5. **Rebuild frontend** (git push) + **rebuild backend** (git push, bukan
   tombol Redeploy). Env baru tidak dipakai deployment lama.

Hapus juga salinan `VITE_MIDTRANS_CLIENT_KEY` kalau ada di project backend —
kode Go tidak membacanya, jadi nilai itu hanya menyesatkan saat audit.

Cek hasilnya tanpa buka dashboard:

```bash
# client key yang benar-benar ter-inline di bundle live
curl -s https://slotkit-demo.vercel.app/assets/index-*.js | findstr /C:"clientKey"
# harus berisi SB-Mid-client-...
```

Kalau masih `Mid-client-…`, berarti langkah 5 (rebuild) belum jalan.

### Midtrans Sandbox
1. Daftar/akun dashboard sandbox: https://dashboard.sandbox.midtrans.com
2. Settings → Access Keys: salin **Server Key** (→ `MIDTRANS_SERVER_KEY`) dan
   **Client Key** (→ `VITE_MIDTRANS_CLIENT_KEY`).
3. Payment → Snap: aktifkan notifikasi, arahkan **Payment Notification URL**
   ke `https://<backend-anda>/api/payments/webhook` (HTTP POST).
4. Kartu uji sandbox: `4811 1111 1111 1114`, CVV `123`, expiry bebas,
   OTP `112233`.

#### Kalau Snap membalas `403 {"error":"Access denied"}`

`createBooking` sengaja **tetap** mengembalikan 201 (slot sudah ditahan) walau
Snap gagal, dan hanya menulis log. Jadi gejalanya adalah `snap_token: ""`.
Baca log-nya:

```bash
npx vercel logs --deployment <dpl_id> --scope almondajas-projects
```

Baris yang dicari:

```
snap token gagal untuk BK-XXXX: midtrans snap HTTP 403: {"error":"Access denied"}
(keyKind=sandbox len=38 spasiDiUjung=false host=https://app.sandbox.midtrans.com/...)
```

Arti tiap bagian:

| Bagian | Arti |
|---|---|
| `keyKind=sandbox` | Key berprefix `SB-Mid-server-` → cocok untuk host sandbox |
| `keyKind=production` | Key `Mid-server-` tapi host sandbox → set `MIDTRANS_IS_PRODUCTION=true` |
| `keyKind=SALAH: ini client key` | Yang di-paste client key; ambil **Server Key** |
| `len=` | Panjang key. Sandbox server key yang normal ≈ 38 karakter |
| `spasiDiUjung=true` | Key ter-paste dengan spasi/newline (kode sudah `TrimSpace`, tapi perbaiki nilainya juga) |

Baris `modeKey=` / `modeHost=` (ditambahkan kemudian) menyebut mode key dan
mode host secara terpisah, jadi salah-pasang langsung terlihat:

```
snap token gagal untuk BK-XXXX: midtrans snap HTTP 401: {"error":"Unauthorized"}
(keyKind=production len=35 spasiDiUjung=false host=https://app.sandbox.midtrans.com/...
 modeKey=production modeHost=sandbox)
```

Kalau `modeKey` ≠ `modeHost`, backend juga menulis peringatan sekali saat
klien dibuat:

```
PERINGATAN midtrans: key bermode production tapi Snap URL bermode sandbox
— pasang MIDTRANS_IS_PRODUCTION sesuai mode key
```

Membedakan penyebabnya:

- **`401 {"error":"Unauthorized"}`** → key tidak dikenali host yang dituju.
  Ada dua sebab: (a) nilai key salah/acak, atau (b) **mode key ≠ mode host** —
  key production (`Mid-server-…`) dikirim ke host sandbox atau sebaliknya.
  Cek dulu `modeKey` vs `modeHost` sebelum menyalahkan nilainya.
- **`403 {"error":"Access denied"}`** meski `keyKind` dan host sudah benar →
  key **valid dan dikenali Midtrans**, tetapi akun/kredensial itu tidak
  diizinkan memakai Snap. Periksa berurutan:
  1. Dashboard **sandbox** (https://dashboard.sandbox.midtrans.com) →
     Settings → Access Keys: apakah key yang di-paste memang masih tertera
     (belum di-regenerate)? Kalau pernah klik regenerate, nilai lama langsung
     mati.
  2. Status akun/aktivasi Snap: menu **Snap** harus sudah aktif. Akun yang
     belum menyelesaikan aktivasi bisnis tidak bisa membuat transaksi.
  3. Kalau key diambil dari dashboard **production**, nilainya akan berprefix
     `Mid-server-` dan pasti gagal terhadap host sandbox.
- Sudah diuji: memindahkan region fungsi ke `sin1` **tidak** mengubah apa pun,
  jadi ini bukan masalah geo/IP. Jangan buang waktu ke arah itu.

> **Jangan menebak prefix key.** `SB-Mid-server-…` juga mengandung teks
> `Mid-server`, jadi "kelihatannya sudah `Mid-`" bukan bukti mode production.
> Yang menentukan adalah karakter paling depan (`SB-` vs langsung `Mid-`).
> Baca dari ukuran, bukan dari ingatan: key sandbox ≈ 38 karakter, key
> production biasanya lebih pendek. Lebih aman lagi, percayai `modeKey` di log
> — nilainya dihitung dari key yang benar-benar dipakai deployment.

> Penting: status booking **hanya** berubah lewat webhook Midtrans yang sudah
> diverifikasi `signature_key` — redirect browser tidak pernah mengubah status.

## Aturan penting yang sudah diterapkan

- ✅ **Anti booking ganda di level database** — partial unique index
  `uq_active_slot_per_field`; dua transaksi bersamaan yang merebut slot yang
  sama pasti gagal salah satu (respons 409).
- ✅ **Slot ditahan 15 menit** (`status='held'` + `hold_expires_at`) — dilepas
  otomatis oleh worker tiap 30 detik + expire on-read saat GET slots.
- ✅ **Status hanya berubah lewat webhook Midtrans** yang diverifikasi
  `signature_key` (SHA512 terhadap gross amount **dari DB**).
- ✅ **Webhook idempotent** — `payments.order_id UNIQUE` +
  `INSERT ... ON CONFLICT DO NOTHING`.
- ✅ **Pembayaran telat** (setelah slot dilepas) → booking ditandai
  `needs_admin_check` untuk dicek admin.
- ✅ **Harga & DP dihitung di server** — frontend tidak pernah menentukan nilai.
- ✅ Zona waktu **Asia/Jakarta**, uang integer **Rupiah**, seluruh teks
  **Bahasa Indonesia**.
- ✅ Semua key/password **environment variable** — lihat [`.env.example`](.env.example).
- ✅ **Satu basis kode untuk banyak bisnis** — `business_name`, `tagline`,
  `resource_label`, `logo_url`, `theme_color`, `default_dp_percent`,
  `open_hour`, `close_hour`, dan `hold_minutes` disimpan di tabel `settings`;
  `theme_color` dan `resource_label` langsung dipakai frontend tanpa rebuild.
- ✅ **Seed preset** — `SEED_PRESET=futsal|badminton|studio|salon|rental`
  (default `futsal`); seed membuat unit, harga per jam, pengaturan, 8 booking
  contoh 7 hari ke depan, dan akun admin.

## Endpoint API

Publik: `GET /api/settings` · `GET /api/fields` · `GET /api/slots?field_id=&date=`
· `POST /api/bookings` · `GET /api/bookings/{code}` · `POST /api/bookings/{code}/pay`
· `POST /api/bookings/{code}/verify`

Midtrans: `POST /api/payments/webhook`

Admin (JWT `POST /api/admin/login`):
`GET /api/admin/calendar?date=&week=` · `GET /api/admin/summary`
· `GET|POST /api/admin/fields` · `DELETE /api/admin/fields/{id}`
· `PUT /api/admin/settings` · `POST /api/admin/bookings`
· `POST /api/admin/bookings/{id}/cancel` · `POST /api/admin/bookings/{id}/mark-paid`

Key untuk `PUT /api/admin/settings`: `business_name`, `tagline`,
`resource_label`, `logo_url`, `theme_color`, `default_dp_percent` (1–100),
`open_hour` (0–23), `close_hour` (1–24), `hold_minutes` (1–1440).
