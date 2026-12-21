<!-- coderabbit-ai-generated:v1 -->

# Instalasi sandbox dari checkout

Prasyarat: pengguna non-root terpisah, Go 1.26.8, Node 24 dengan npm, PostgreSQL CLI kompatibel, Bash, flock, GnuPG, dan Caddy untuk uji proxy. Siapkan variabel di ENVIRONMENT_VARIABLES.md melalui secret manager. Gunakan database Supabase baru dan kredensial khusus. Jangan pakai data produksi.

1. Jalankan scripts/install.sh dari checkout. Skrip membuat build privat, menerapkan migrasi dengan checksum, lalu mengalihkan current secara atomik. Jika skema sudah ada diperlukan BACKUP_KEY_FILE. Tidak mengelola sistem operasi.
2. Jalankan dari direktori rilis dengan pasangan binary dan dist yang sama:

```sh
cd "${ZETA_ROOT:-$HOME/.local/share/zetacloud}/current"
./zetacloud
```

3. Dari checkout lain di terminal kedua jalankan scripts/health-check.sh. Buka http://localhost:8080 melalui akses privat. Setelah mendaftarkan pengguna terverifikasi dan masuk, periksa UUID di Supabase dan jalankan scripts/bootstrap-admin.sh UUID dengan hak istimewa DB yang sesuai. Masuk ulang.
4. Untuk melepas aplikasi, hentikan proses dan jalankan scripts/uninstall.sh. Konfirmasi DETACH hanya menghapus symlink current. Data, rilis dan backup dipertahankan.

Pengujian lokal Ubuntu dengan akses sudo postgres dan autentikasi peer: scripts/test-install.sh membuat database sementara, menjalankan instalasi dan pembaruan, mengecek preservasi data, melakukan rollback dan melepas symlink. scripts/test-db.sh menjalankan suite API terisolasi. Jangan jalankan fixture terhadap basis data pelanggan.