<!-- coderabbit-ai-generated:v1 -->

# Konfigurasi

| Nama | Pemakaian |
|---|---|
| DATABASE_URL | DSN pgx milik proses Go, sama dengan target migrasi. Gunakan koneksi TLS terverifikasi untuk Supabase |
| SUPABASE_URL, SUPABASE_PUBLISHABLE_KEY | URL HTTPS, kunci publik berawalan sb_publishable_. Tanpa keduanya katalog tetap bisa dibaca |
| MASTER_KEY_BASE64 | 32 byte acak standar Base64 dari pengelola rahasia. Jangan dicetak atau disimpan di Git |
| PGHOST, PGPORT, PGDATABASE, PGUSER, PGPASSFILE, PGSSLMODE, PGSSLROOTCERT | Klien PostgreSQL untuk instalasi, migrasi dan backup. Lindungi file sandi dengan mode 0600 |
| BACKUP_KEY_FILE | File frasa sandi GnuPG terpisah di luar checkout |
| ZETA_ROOT | Direktori absolut rilis privat, default ~/.local/share/zetacloud |
| ZETA_TEST, ZETA_TEST_DB, ZETA_BROWSER | Khusus pengujian; scripts/test-db.sh mengatur dua pertama. ZETA_BROWSER=1 memakai Chromium Preview terdaftar |

Tidak ada pembacaan .env otomatis. Jangan memakai service role sebagai publishable key. API Fintar, DigitalOcean dan SMTP2GO disimpan lewat admin, bukan variabel frontend.