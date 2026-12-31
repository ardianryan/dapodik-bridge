# Catatan Rilis & Perubahan (Changelog)

Semua perubahan penting pada proyek **`dapodik-bridge`** akan didokumentasikan dalam berkas ini.
Format penulisan mengacu pada [Keep a Changelog](https://keepachangelog.com/id/1.0.0/) dan mengikuti [Semantic Versioning (SemVer)](https://semver.org/lang/id/).

---

## [1.4.0] - 2026-12-31

### Ditambahkan
- **Form Pengaturan WebService Resmi (`5774`) di Dashboard GUI**:
  - Konfigurasi `DAPODIK_WS_URL`, `SCHOOL_NPSN`, dan `DAPODIK_WS_TOKEN` langsung dari `http://localhost:4712/dashboard` lengkap dengan tombol **Simpan & Tes 5774**.
  - Endpoint REST API `GET /api/v1/config/ws` (tidak pernah membocorkan token) dan `POST /api/v1/config/ws` (validasi URL http/https, kontrol karakter, & simpan opsional ke `.env` permission `0600`).
- Pembaruan `README.md` dengan panduan WebService resmi `5774` dan proxy batch `POST /api/v1/rapor/push`.

---

## [1.3.0] - 2026-12-31

### Ditambahkan
- **Fast Batched e-Rapor Proxy (`POST /api/v1/rapor/push`)**:
  - Satu kunci API (`BRIDGE_API_KEY`) sebagai proxy aman ke WebService resmi Dapodik (`DAPODIK_WS_URL`, default `http://127.0.0.1:5774/WebService`) dengan token WS tersimpan di sisi server (`DAPODIK_WS_TOKEN`).
  - Allowlist ketat: hanya mengizinkan endpoint `postNilai` (default `table=rapor`) dan `postMatevRapor` sehingga tabel identitas tidak pernah tersentuh.
  - Pengiriman lebih cepat dengan HTTP keep-alive connection pooling, batch chunking (`chunk_size`, default 50, maks 200), bounded concurrency (`concurrency`, default 2, maks 4), dan auto-retry untuk error sementara (5xx / 429 / timeout).
  - Menolak redirect HTTP (`http.ErrUseLastResponse`) agar `DAPODIK_WS_TOKEN` tidak pernah bocor ke host lain.
- Flag CLI dan env baru: `-ws-url` / `DAPODIK_WS_URL` dan `-ws-token` / `DAPODIK_WS_TOKEN`.

---

## [1.2.0] - 2026-12-31

### Ditambahkan
- **Pengaturan Koneksi Database di GUI Dashboard**:
  - Menambahkan form **Pengaturan Koneksi Database** langsung di `http://localhost:4712/dashboard` untuk mengubah `Host`, `Port`, `Nama Database`, `User`, dan `Password` tanpa perlu mengedit `.env` secara manual.
  - Tombol preset cepat **Preset Dapodik (`54532`)** dan **Preset Default (`5432`)**.
  - Opsi **Simpan permanen ke file `.env`** (di folder aplikasi, permission `0600`) dengan mempertahankan variabel `.env` lain yang sudah ada.
  - Endpoint REST API baru: `GET /api/v1/config/db` (tidak pernah membocorkan password) dan `POST /api/v1/config/db` (tervalidasi & dilindungi `AuthMiddleware`).
- **Auto-Detect Port & Nama Database Dapodik**:
  - Saat startup maupun reconnect, bridge kini otomatis mencoba port `54532` (default PostgreSQL Dapodik Windows) dan `5432`, serta nama database `dapodik_dasmen`, `pendataan`, dan `dapodik`.
  - Healthcheck (`/api/v1/health`) dan tampilan dashboard otomatis menampilkan target host, port, dan database yang aktif.

---

## [1.1.1] - 2026-12-30

### Keamanan (Security)
- **Wajib `BRIDGE_API_KEY` untuk semua host non-loopback**: Validasi startup kini menggunakan helper `isLoopbackHost()` (`localhost`, `127.0.0.1`, `::1`). Binding ke `::`, `0.0.0.0`, string kosong, atau IP LAN tanpa `BRIDGE_API_KEY` langsung ditolak.
- **Proteksi HTML dashboard pada `/` & hapus auth lewat `?api_key=`**: Request browser (`Accept: text/html` / `Sec-Fetch-Dest: document`) ke `/` kini wajib terautentikasi saat `BRIDGE_API_KEY` aktif (metadata JSON `/` dan `/api/v1/health` tetap publik). Token hanya diterima melalui header `Authorization: Bearer <key>`.
- **Pisahkan log `remote` dan `forwarded`**: `r.RemoteAddr` dicatat terpisah dari header `X-Forwarded-For` / `X-Real-IP` untuk mencegah pemalsuan log.
- **HTML escaping di dashboard**: `DBHost` dan `DBName` di-escape menggunakan `html.EscapeString()`.
- **Cegah redirect pada Push Webhook**: `http.Client` menggunakan `CheckRedirect` (`http.ErrUseLastResponse`) agar header `Authorization` / `X-Bridge-Token` tidak pernah diteruskan ke host lain.
- **Filter schema sistem**: `GetSchemaColumns` mengecualikan `pg_catalog` dan `information_schema`.

### Diubah & Ditingkatkan
- **Pembaruan Dependensi Go**:
  - `github.com/jackc/pgx/v5` `v5.11.0 → v5.14.1`
  - `github.com/jackc/puddle/v2` `v2.2.2 → v2.2.4`
  - `github.com/godbus/dbus/v5` `v5.1.0 → v5.2.4`
  - `golang.org/x/sync` `v0.22.0 → v0.25.0`
  - `golang.org/x/sys` `v0.48.0 → v0.51.0`
  - `golang.org/x/text` `v0.41.0 → v0.45.0`
- Penambahan tes regresi keamanan pada `internal/config/config_test.go` dan `internal/server/server_test.go`.

---

## [1.1.0] - 2026-09-15

### Ditambahkan
- **Mode Desktop System Tray (`DapodikBridge-gui-windows-amd64.exe`)**:
  - Kompilasi Windows GUI tanpa konsol (`-H=windowsgui`), menghilangkan jendela hitam CMD secara total.
  - Ikon status dinamis di pojok kanan bawah taskbar (System Tray) dengan menu interaktif.
  - Kebal penutupan tidak sengaja (*anti-close*): tombol close tidak mematikan service, melainkan sembunyi di System Tray.
- **Autostart Otomatis Bebas UAC**:
  - Pendaftaran startup otomatis saat booting pada level user (`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`).
  - Tidak memicu popup UAC (*Run as Admin*) sehingga dijamin berjalan otomatis dan *silent* ke Tray.
  - Opsi toggle aktif/nonaktif autostart langsung dari klik kanan menu System Tray.
- **Dukungan Native Windows Service (`services.msc`)**:
  - Integrasi `kardianos/service` untuk komputer server sekolah 24/7.
  - Subperintah CLI: `service install`, `service uninstall`, `service start`, `service stop`, dan `service status`.
  - Dukungan restart otomatis jika terjadi kegagalan sistem (*auto-recovery*).
- **Otomatisasi Keamanan Dependabot**:
  - Konfigurasi `.github/dependabot.yml` untuk memantau pembaruan berkala dependensi Go (`gomod`) dan workflow (`github-actions`).
  - Penambahan audit kerentanan otomatis Go (`govulncheck`) pada alur CI `test.yml`.

---

## [1.0.0] - 2026-09-14

### Ditambahkan
- **Inisialisasi Daemon Dapodik Bridge**: Implementasi bridge daemon berkinerja tinggi berbasis Go (Golang) berukuran ~12 MB dan hemat memori (< 15 MB RAM).
- **Port Default Kustom (4712)**: Menghindari bentrok port dengan Dapodik (5774), Postgres (5432), atau web server lokal.
- **Jaminan 3 Lapis Strict Read-Only (`SELECT` only)**:
  - Eksekusi otomatis `SET default_transaction_read_only = on; SET transaction_read_only = on;` pada setiap koneksi.
  - Query sanitizer untuk memblokir seluruh kata kunci DDL/DML (`INSERT`, `UPDATE`, `DELETE`, `DROP`, `ALTER`, `TRUNCATE`).
  - Prepared statement dengan parameter `$1, $2, ...` untuk keamanan penuh terhadap SQL Injection.
- **Koneksi Cerdas & Fallback Password**: Otomatis mencoba koneksi ke `127.0.0.1:5432` dengan fallback password bawaan Dapodik (`""`, `"password"`, `"dapodik"`, `"dapodik123"`, `"123456"`, `"admin"`).
- **Endpoint Kesejahteraan Siswa Lengkap (`GET /api/v1/kesejahteraan`)**: Mengambil data seluruh bantuan siswa (PIP, KIP, PKH, KKS, KPS, PBI, Beasiswa) dengan filter jenis dan paginasi.
- **Endpoint Khusus PIP/KIP (`GET /api/v1/pip`)**: Shortcut cepat untuk filter data PIP dan KIP.
- **Endpoint Nilai Rapor Multi-Semester (`GET /api/v1/rapor`)**: Mengambil nilai rapor per semester (Semester 1–5 untuk PPDB Prestasi / e-Rapor).
- **Endpoint Siswa Komprehensif (`GET /api/v1/siswa/komprehensif`)**: Data siswa lengkap beserta data periodik (TB/BB, jarak sekolah, titik koordinat lintang bujur zonasi) dan profil penghasilan orang tua.
- **Endpoint GTK Lengkap (`GET /api/v1/gtk/lengkap`)**: Profil guru dan tenaga kependidikan lengkap dengan NUPTK, NIP, status kepegawaian, dan bidang studi.
- **Endpoint Rombongan Belajar (`GET /api/v1/rombel`)**: Daftar rombel beserta jumlah total anggota siswa aktif.
- **Dynamic Schema Inspector (`GET /api/v1/schema/tables` & `GET /api/v1/schema/columns`)**: Inspeksi skema tabel dan kolom database Dapodik secara langsung melalui API.
- **Push Webhook ke Server Cloud (`POST /api/v1/sync/push`)**: Pengiriman data lokal otomatis ke webhook server web sekolah pusat.
- **Middleware**: Dukungan CORS, Bearer Token Auth (`BRIDGE_API_KEY`), dan reverse proxy IP headers (`X-Forwarded-For`, `X-Real-IP`).
- **Otomasi CI/CD GitHub Actions**:
  - Validasi unit test dan linting otomatis (`test.yml`).
  - Rilis otomatis multiplatform untuk Windows 64-bit/32-bit (`.exe`), Linux, macOS Apple Silicon/Intel beserta SHA256 checksums (`release.yml`).
