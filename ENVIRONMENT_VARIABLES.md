<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:16155e260f356f4a7f8044c452609ffb887e57a651aba5f9d7c5f07b4e73ecf9 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:81180fc0ff6ad197524c2d5173f4b171ae2c31232caac74aea2b5f161a5c2e4b -->

# Konfigurasi

| Nama | Pemakaian |
|---|---|
| DATABASE_URL | DSN pgx milik proses Go, sama dengan target migrasi. Gunakan koneksi TLS terverifikasi untuk Supabase |
| SUPABASE_URL, SUPABASE_PUBLISHABLE_KEY | URL HTTPS, kunci publik berawalan sb_publishable_. Tanpa keduanya katalog tetap bisa dibaca |
| MASTER_KEY_BASE64 | 32 byte acak standar Base64 dari pengelola rahasia. Jangan dicetak atau disimpan di Git |
| PGHOST, PGPORT, PGDATABASE, PGUSER, PGPASSFILE, PGSSLMODE, PGSSLROOTCERT | Klien PostgreSQL untuk instalasi, migrasi dan backup. Lindungi file sandi dengan mode 0600 |
| BACKUP_KEY_FILE | File frasa sandi GnuPG terpisah di luar checkout |
| ZETA_EMULATOR_ENABLED | Default nonaktif. Nilai 1 meminta probe Docker dan cgroup saat startup. DOCKER_HOST hanya untuk daemon terpercaya di mesin khusus. |
| ZETA_ROOT | Direktori absolut rilis privat, default ~/.local/share/zetacloud |
| ZETA_TEST, ZETA_TEST_DB, ZETA_BROWSER | Khusus pengujian; scripts/test-db.sh mengatur dua pertama. ZETA_BROWSER=1 memakai Chromium Preview terdaftar |

Tidak ada pembacaan .env otomatis. Jangan memakai service role sebagai publishable key. API Fintar, DigitalOcean dan SMTP2GO disimpan lewat admin, bukan variabel frontend.

## Systemd

runtime.env bukan skrip shell. Satu KEY=value per baris tanpa tanda kutip, spasi, ekspansi atau komentar di akhir. Gunakan file root 0600. Karakter nilai: huruf, angka dan _./:@%+=,~- saja. Gunakan kredensial khusus yang kompatibel. Jangan letakkan di Git.

- Wajib PGHOST, PGUSER, PGPORT, PGDATABASE, PGPASSWORD untuk TCP dan MASTER_KEY_BASE64. Sediakan kunci acak 32 byte berbentuk base64 dari secret manager.
- Hosted: wajib PGSSLMODE=verify-full dengan PGSSLROOTCERT=/etc/ssl/certs/ca-certificates.crt (tambahkan CA yang dipercaya ke trust store), ZETA_REQUIRE_AUTH=1, SUPABASE_URL dan SUPABASE_PUBLISHABLE_KEY. Pastikan endpoint Auth dan DB dari proyek sama. Hanya database fixture loopback boleh tanpa Auth untuk katalog.
- Hilangkan DATABASE_URL, BACKUP_KEY_FILE, ZETA_ROOT dan ZETA_PROCESS dari file ini. Systemd mengisi ZETA_PROCESS=api atau worker. Proses pengembangan tanpa variabel ini tetap menjalankan keduanya. ZETA_EMULATOR_ENABLED=0. Gunakan ZETA_CONFIG untuk menunjuk file awal alternatif saat instalasi. Jangan memasukkan service role.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->