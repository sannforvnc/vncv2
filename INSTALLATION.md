<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:452712c6c7c894a286bc50a63ea483e60ea984ce95f09b22d45b5a8ff8f57eeb -->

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

## FreeJ2ME (uji privat)

Gunakan host pengujian khusus dengan Docker Linux, cgroup v2 dan kapasitas disk terbatas. Akses daemon setara hak administratif; jangan bagikan dengan beban kerja lain. scripts/build-emulator.sh membangun image builder dan runtime dari FreeJ2ME eb4ac87e9a0b212ba701691eb67ee4892b2b1173 (sumber dan lisensi upstream di https://github.com/hex007/freej2me). Jaringan host dipakai saat build saja. Uji scripts/test-session.sh sebelum membuat ZETA_EMULATOR_ENABLED=1. Startup memeriksa pids=96, memori 384 MiB dan 0,5 CPU. Mode dinonaktifkan jika probe gagal. Jangan menerima JAR pihak luar di sandbox ini.

Untuk fixture tampilan saja: ZETA_FIXED_PROBE=1 ZETA_TOUCH=1 scripts/test-session.sh dengan Preview aktif. Ini mengompilasi Probe.java dan memeriksa perubahan piksel via RFB. Tidak memvalidasi startup berkuota. Volume RMS Docker tidak dicakup oleh pg_dump.

<!-- /coderabbit-ai-generated:v1 -->