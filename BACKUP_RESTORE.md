<!-- coderabbit-ai-generated:v1 -->

# Pemulihan

- Siapkan PGPASSFILE dan BACKUP_KEY_FILE privat, terpisah dari master key. Simpan backup di volume terlindungi. Jalankan scripts/backup.sh /protected/unique.dump.gpg. Nama harus baru. Dump format custom hanya mencakup skema zeta dan tidak menyertakan owner atau ACL.
- Cadangkan proyek Supabase, auth.users, penyimpanan objek dan secret secara independen. Pastikan identitas tersedia pada snapshot yang sama. Hentikan penulisan sebelum membuat snapshot untuk pemindahan.
- Untuk uji pemulihan, gunakan database baru. Pulihkan auth.users dahulu. Arahkan variabel PG ke target kosong dan jalankan scripts/restore.sh /protected/unique.dump.gpg. GnuPG mendekripsi ke file sementara privat. Gunakan TMPDIR pada volume terenkripsi. Restore menolak namespace zeta yang sudah ada.
- Bandingkan jumlah order, invoice, mutasi dompet, saldo, pengaturan terenkripsi, versi migrasi dan pekerjaan tertunda sebelum menghidupkan worker. Periksa pesan yang mungkin terkirim ulang. Jangan memulihkan di atas data aktif.
- Bukti lokal hanya memulihkan katalog simulasi dan struktur. Drill pemulihan proyek Supabase berisi identitas, order dan kredensial riil masih dibutuhkan.