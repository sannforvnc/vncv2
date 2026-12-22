<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7da1c8e5e7d1a4c7588e8d1efb95b7ce159a9b498b3cf358a6c4c3565662afee -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e74986bba5893799e16e9d2b88a3badc783cce3047bde2e27c094c034d64bd87 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:6df32969b2e1b4114b8c35b3f24a4026ac45f66881c2546527683cd331e2a2fc -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c2cc22559640da649ec47d560d13dbe9a6e28acbb831ce271b3146e7b634e6ea -->

# Deployment privat

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7dde160190c6464c705f6af713a79d4b956c57e68ac2767d4ff1f4b5d605229d -->

Instalasi baru membutuhkan PostgreSQL. Ikuti INSTALLATION.md untuk konfigurasi terminal dan pengujian domain.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:396a424016d3f852801534c1ad09382d86187e42107b11bd2662489288bac922 -->

Installer terminal → /opt/zetacloud/.env (root 0600) → migrasi → systemd API/worker. Caddy meneruskan enam host HTTPS termasuk WebSocket ke 127.0.0.1:8080. Konfigurasi lama dipertahankan.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

1. Pilih host terisolasi. Sediakan dependensi dan basis data sesuai INSTALLATION.md. Jalankan aplikasi sebagai pengguna khusus dari current/. Port backend 127.0.0.1:8080. Jangan buka port database atau backend ke publik.
2. Caddyfile memetakan zetacloud, admin, api-zetav1, login, console, vnc di bawah zeetasi.cloud ke backend yang sama. Ini belum memisahkan aplikasi per domain. Jalankan caddy validate --config Caddyfile. scripts/test-proxy.sh memakai sertifikat sementara dan resolusi lokal untuk menguji keenam rute pada 18443 tanpa mengubah DNS.
3. Untuk staging yang berwenang, periksa A/AAAA, akses masuk 80/443, kebijakan firewall, TLS, renewal dan redirect OAuth sebelum membuka trafik. Jangan mengekspos sandbox ke publik. Autentikasi lintas subdomain belum tersedia.
4. Jalankan scripts/health-check.sh setelah startup. Endpoint ini hanya memeriksa koneksi database. Uji login, daftar produk dan transaksi uji sebelum mempertimbangkan cutover.
5. scripts/update.sh membuat rilis baru dengan backup sebelum migrasi. Hentikan penulisan selama pembaruan. Restart dari current/ setelah mengecek rilis. scripts/update.sh --rollback memilih aplikasi sebelumnya tanpa membalik data; gunakan hanya bila skema kompatibel.

Belum ada pemasangan otomatis dependency OS, systemd, Docker, firewall atau sertifikat publik. Uji lokal memakai Ubuntu 26.04 dengan sandbox-init, bukan target produksi 22.04/24.04.

Admin → Domain menampilkan hasil DNS, HTTPS, masa berlaku dan GET /api/health. Cache satu menit, alamat pertama, tanpa mengikuti redirect. Uji dari jaringan deployment dengan ZETA_CHECK_DOMAINS=1 go test -v -run TestPublicRoutes . sebelum membuka akses. Konfigurasi domain masih statis; pemeriksaan DB tidak menjamin tiap aplikasi siap.

Untuk paket systemd lihat INSTALLATION.md. Unit zetacloud-api dan zetacloud-worker memakai pengguna sistem khusus dan jurnal JSON aplikasi. Periksa systemctl status zetacloud-{api,worker}, systemctl list-timers zetacloud-backup.timer dan health-check.sh. CI menguji mode lokal melalui scripts/test-host.sh di runner sekali pakai. Reboot penuh VPS dan TLS publik memerlukan pengujian terpisah.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->