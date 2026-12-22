<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7cacdbc8986b10ce4248274f7d66c516ae5bcb3ff2a8bdef0a1a82ba63ff9a38 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:35db1105e87530883383586d5cdc8ba622e49523af8771cb61b4e2563b775bb6 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:01882c91337d6abfa44536bf7ef02f1b0ca8be8503a0bdba363f831f58cc43d9 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:988cc3d814d1239e5eb363c05dc474bef644dff48b6c7cdf0f78fb610969bda8 -->

# Pemulihan

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:fceb418ad36ee116c1f05ed2a1e3fc117ac3f1d374cb5538f3c221de9c31696c -->

Pulihkan juga /opt/zetacloud/.env dari runtime.env dengan izin root 0600. Simpan salinan terenkripsi runtime.env, backup.key dan penanda owner-initialized, configured serta public (jika ada) secara privat di luar VPS. Jangan membuat kunci baru saat pemulihan. Pulihkan identitas Supabase sebelum dump zeta. Jangan menyalin konfigurasi ke Git.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

- Siapkan PGPASSFILE dan BACKUP_KEY_FILE privat, terpisah dari master key. Simpan backup di volume terlindungi. Jalankan scripts/backup.sh /protected/unique.dump.gpg. Nama harus baru. Dump format custom hanya mencakup skema zeta dan tidak menyertakan owner atau ACL.
- Cadangkan proyek Supabase, auth.users, penyimpanan objek dan secret secara independen. Pastikan identitas tersedia pada snapshot yang sama. Hentikan penulisan sebelum membuat snapshot untuk pemindahan.
- Untuk uji pemulihan, gunakan database baru. Pulihkan auth.users dahulu. Arahkan variabel PG ke target kosong dan jalankan scripts/restore.sh /protected/unique.dump.gpg. GnuPG mendekripsi ke file sementara privat. Gunakan TMPDIR pada volume terenkripsi. Restore menolak namespace zeta yang sudah ada.
- Bandingkan jumlah order, invoice, mutasi dompet, saldo, pengaturan terenkripsi, versi migrasi dan pekerjaan tertunda sebelum menghidupkan worker. Periksa pesan yang mungkin terkirim ulang. Jangan memulihkan di atas data aktif.
- Bukti lokal hanya memulihkan katalog simulasi dan struktur. Drill pemulihan proyek Supabase berisi identitas, order dan kredensial riil masih dibutuhkan.

Unit zetacloud-backup.timer menjalankan backup.sh harian, juga sebelum migrasi skema yang sudah ada. /var/backups/zetacloud menyimpan dump skema dan arsip runtime.env terenkripsi; cek daftar isi setelah dekripsi dan retensi lokal 30 hari. Replikasi keluar host dan simpan /etc/zetacloud/backup.key terpisah. Restore dump aplikasi saja: dari paket, sudo RESTORE_CONFIG=/root/target.env bash restore.sh /path/to/file.dump.gpg ke skema baru dengan identitas Auth yang cocok. Konfirmasi RESTORE. Dekripsi arsip konfigurasi hanya di direktori privat terpisah dan tinjau sebelum memulihkan; jangan menimpa file aktif. Untuk pemulihan proyek hosted gunakan backup resmi atau PITR sesuai paket melalui dashboard Supabase. Pulihkan Storage dan RMS secara terpisah. Validasi transaksi, saldo dan akses sebelum cutover.

Untuk 015, hentikan penulisan dan sesi, salin bucket privat j2me dan snapshot volume zeta-rms-<order>-<versi> secara terenkripsi dengan waktu snapshot skema yang sama. Pulihkan ke target terisolasi, cocokkan ukuran dan SHA-256 dengan j2me_game_files dan uji save/load per pemilik sebelum memulai sesi. scripts/backup.sh hanya mencakup metadata PostgreSQL; pemulihan objek dan RMS belum teruji.

Migrasi 016 menyimpan status jeda di integration_controls dalam skema zeta. Setelah pemulihan verifikasi status sebelum membuka trafik. Pertahankan runtime.env dan backup.key asli secara terpisah; jangan gunakan mode interaktif dengan kunci baru pada pemulihan.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->