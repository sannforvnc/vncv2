<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9381e37aeb17d18b1e8136ea42e54777dc56b2b99a23ba26053aaff66d3f8960 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:eba0cbfa082dc49e83a35e92c0d6539699cbe902249e59d800ddc6a1f91ec7a2 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:b15a3503b62b68743e951e258e843f5599589aa5e3a4ddcb75728025957c73e6 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:409feb08e197b430a8e9b0f73ddb64d2acaf75a56aad59508a23fc35a5e7cabc -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:4be6e5b02d56ffad3717674bfcc54dd03b5f5fe433a253a8a9e61ae4ac2fa8ac -->

# Arsitektur ZetaCloud

Setup privat menyimpan draf Supabase terenkripsi untuk aktivasi tertunda. Setelah validasi database, systemd menjalankan migrasi dan mengaktifkan layanan utama. Setup berhenti setelah health check berhasil.

<!-- /coderabbit-ai-generated:v1 -->

Pada VPS baru tanpa konfigurasi, installer menjalankan wizard lokal sekali lewat tunnel SSH. Setelah validasi Supabase, installer menghubungkan .env privat ke runtime.env, memigrasi skema lalu memberi peran pemilik. Gunakan mode staging selama DNS/TLS belum lulus. Lihat INSTALLATION.md.

<!-- /coderabbit-ai-generated:v1 -->

Satu proses Go melayani dist dan /api pada 127.0.0.1:8080. React memakai Supabase JS untuk sesi PKCE dan token bearer. Chi meneruskan permintaan ke main.go; identitas diverifikasi lewat Auth dan peran diambil dari profiles. pgxpool menggunakan search_path zeta,public. Halaman admin dimuat dalam dialog khusus peran; keenam host masih menuju SPA yang sama.

- payment.go mengunci harga dan stok sebelum panggilan Fintar, lalu memproses webhook di transaksi kedua. Worker melepas satu reservasi tanpa tautan yang berusia lebih dari sepuluh menit per siklus 15 detik.
- business.go menerbitkan invoice, masa aktif sandbox, kredit saldo, refund, notifikasi dan tiket. Tidak ada panggilan untuk membuat VPS riil.
- integrations.go membatasi tujuan HTTP, mengelola versi rahasia dan membaca DigitalOcean. mail.go memproses satu pekerjaan tiap dua detik dengan SKIP LOCKED. Notifikasi setelah konfigurasi aktif ikut masuk antrean.
- browser_test.go hanya dikompilasi saat go test. Server lokal sementara melayani SPA produksi dengan fixture Auth dan HTTP tiruan di proses tes.

Batas arsitektur: status langganan sandbox lokal tidak menjamin kapasitas penyedia. emulator.go memakai tiket sekali pakai dan docker exec untuk meneruskan RFB melalui WebSocket tanpa port VNC publik. Backend menjalankan game yang dipilih dalam namespace tanpa antarmuka eksternal, UID 10001 dan volume RMS per game. Player.tsx memakai noVNC dan menyimpan ukuran, posisi sisi dan opasitas di browser. JAD disimpan sebagai metadata saja. Belum ada deployment agent hosting, Supabase Realtime atau layanan lintas region.

console.go membatasi SSH ke pemetaan VPS tepercaya dan kunci host terikat. Tidak ada rute klien untuk membuat pemetaan. provisioner belum ada, jadi alur ini hanya bisa diuji menggunakan fixture. capacity.go membuat reservasi internal DigitalOcean; tidak ada pemenuhan lewat gateway pembayaran. renew.go mengurus perpanjangan wallet, profit.go mencatat biaya, affiliate.go mengelola komisi.

### Game resmi

library.go dan game_store.go mengikat metadata versi ke objek privat. Pemeriksa cmd/jarcheck berjalan tanpa jaringan di Docker, lalu clamd dan uji startup offline. Versi yang lolos berstatus SCANNING sampai superadmin menyetujui dengan catatan. Publish terpisah. Tiket dan start memerlukan j2me_allowed. Penonaktifan mencabut akses sebelum menghentikan sesi.

emulator/net/Online.java menghubungkan Connector.open ke loopback di namespace game. egress.go menjembatani satu koneksi per sesi lewat stdio Docker, irisan izin operator dan profil versi, resolusi IPv4 di host dan pembatas laju gabungan. Broker tidak menerima koneksi dari luar. Koneksi dibatasi 45 detik, ada jeda saat membuka ulang listener. Setelah restart API, mulai ulang sesi untuk memulihkan broker. JAD hanya metadata. Versi emulator dan tata letak awal tetap; kustomisasi kontrol disimpan di browser per pemilik dan versi.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->