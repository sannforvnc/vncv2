<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9faa0299ffe96a364c151336f98c8a6bc2d27d1c5d31a5c516dad491359734c4 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:57e3456a012cd4fd49d948dbf40c053a6009f8e9224552eb1a8bac10d6de3092 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:a958edc78602ac7018a09c67ee5b7b3a50942f2e2be2ec85c5f3bae2e8592a59 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c0c14f523e5a2ed4b067ca99feda9a0cf765cda9a3a5ca1bfd1e121cce58d48e -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c08412fc3c9f442aaeb99c8ef468830dd411990fa42669fe02e967482c5701b1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e1b9f809832b4846ab796fc066feef19e496e5c9dbe949771ba83f2a6eebe546 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ccc5fa0ad7e0198ad5ae9fd3be080b9fdfad419e05791cdce5449e5acbffecf3 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:a026aeb2c94b3af8741bc3c3bd1f6fb89a7fe211f85428379ecc6e05c93aee7f -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3686ecd603b74a0e41ed003693e91f6471d9d19bff7c415ee5c8fdbc5298364b -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:a764363f258421f63d8c9144c68ae2944824f03cc7b7edac3b41d1cdba73ab3f -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:cfc737a4bb155624e02ab33705f748912b6aedbcae002d9d252345c1cfbe4463 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:d3bb530b655070262562636d2c891dd71c722594e070b80f0980ffb679f257b7 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3e44847b6edfd90ad1f20857f0b4b4aff7ab2949a72037ae0db2e37a55409c13 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:656def583dbdfe755f2b70b28107d34738c8f50914f12025df80aa6922a339ae -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:24210941f0b04eda39e136cd0d3998b2b1f4ec0963c29b4a77a8e9fccc2cbc59 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:d58678b5174e88523939d8007acdf668b0861ddcf38a5546e647595d6d5d65e1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:55dbab66a3b2a7f899e8e8302fb4f908c4e05c1145fa0e2189b036121387242a -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:20baef456b29ead8000539ca2a8769dc6735a37891e9e85c84f4a48ba1af39d3 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ffb9262241ac969dac304c9dd836ef3d85764b0f5e9083fdd63b820aa7892104 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:1406df3479833b711261fe62f1641949a15fa4ebe4df3851287d006f06da0d36 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:79255319e88e0e9e95992e017188b51cd39f0926bd46d11e9b88ae851f9e3973 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:40a0d590f5106cc8e065bc57bb4fe957c2f356bc66047f858f1ef6ac754ca17c -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:af1b9a2bfc45ee306111a80bf859f7c83cf1c6f79e66b9be75a0fa51e3eba8d4 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7103b09207b45cbe1779d830693dfcee34588ede23aea82f7cdfae10d7dc33d0 -->

# Perubahan belum dirilis

- Tampilkan alasan ketika update terhenti karena kunci instalasi atau pemeriksaan migrasi; konfigurasi tetap dipertahankan.

<!-- /coderabbit-ai-generated:v1 -->

- Perbaiki lookup superadmin selama setup integrasi agar installer dapat dilanjutkan setelah bootstrap.

<!-- /coderabbit-ai-generated:v1 -->

- Ganti wizard web dengan terminal, diagnosis Session Pooler, CA Supabase, integrasi opsional dan verifikasi deployment langsung Caddy/WSS.

<!-- /coderabbit-ai-generated:v1 -->

- Installer unduhan mendukung --update dengan pemeriksaan migrasi dan backup sebelum update.

<!-- /coderabbit-ai-generated:v1 -->

- Setup menerima password database dengan karakter khusus tanpa perlu percent-encoding.

<!-- /coderabbit-ai-generated:v1 -->

- Tambah dashboard setup privat yang dapat dilanjutkan setelah database siap dan validasi token Cloudflare dengan izin baca zona.

<!-- /coderabbit-ai-generated:v1 -->

- Installer: wizard pemilik via SSH tunnel, konfigurasi .env eksklusif dan bootstrap UID terverifikasi; kontrol integrasi menampilkan status pengujian. Instalasi runtime.env lama tetap didukung.

<!-- /coderabbit-ai-generated:v1 -->

- Fondasi Go dan SPA Indonesia, 29 paket simulasi, editor harga, reseller, kupon, audit, checkout uji dan kredensial berversi.
- 003 menambahkan snapshot durasi, invoice cetak, saldo dan mutasi sandbox, refund internal, perpanjangan, tiket, notifikasi, analitik kontribusi serta akun DigitalOcean yang dapat dijeda dan disinkron manual.
- 004 menambahkan kontak terverifikasi dan antrean SMTP2GO, uji rotasi, backoff dan retry.
- 005–006 menambahkan polling Fintar dan DigitalOcean, status worker dan pelacakan email ambigu.
- 007 menambahkan pemulihan ID transaksi hilang. Delapan adapter baca inventaris tersedia dengan cakupan berbeda.
- 008 menambahkan pustaka JAR, sesi FreeJ2ME, noVNC dan pengujian input dengan probe, serta memperbaiki konversi UUID API.
- 009 memusatkan harga penawaran, perubahan massal berdasarkan versi produk dan riwayat harga.
- Menambahkan tes transaksi serentak, alur Chromium untuk pelanggan/admin, migrasi checksum, instalasi privat dan pengujian TLS lokal.
- Memperbaiki halaman kosong saat tab berubah dan status keluar bootstrap ganda. Lihat PROJECT_STATUS.md untuk batas rilis.

- 010: referral attribution, commission rules, wallet payout and refund offsets.

- 011: opt-in sandbox subscription renewal from wallet.

Supabase TOTP: formulir pendaftaran QR dan tantangan SDK. API memeriksa AAL2 setelah validasi bearer di /auth/v1/user bila ada faktor terverifikasi. Mock AAL1/2 dan tantangan browser desktop/390×844 PASSED. Pendaftaran QR, pemulihan, rotasi dan faktor pada proyek asli belum diverifikasi.

- Added domain health diagnostics to the Admin Control Center.

- 012: DigitalOcean regional plans, public images and internal quota reservations.

- 013: auditable transaction costs and sandbox profit reporting.

- 014: owner-bound WebSocket SSH gateway and xterm.js for mapped VPS subscriptions.

## Unreleased — deployment candidate

- Go 1.26.12, proses terpisah, log JSON, lint frontend dan empat workflow GitHub.
- Paket Linux amd64 dengan checksum, installer staging, layanan systemd, timer backup dan uji restore. Belum tersertifikasi produksi.
- Installer: fallback PostgreSQL APT bertanda tangan dan pembaruan runtime Actions.
- Backup dan restore kini mewajibkan versi mayor client PostgreSQL yang sama dengan server.

- 015: unggah game pelanggan diganti dengan pustaka superadmin, pemeriksa arsip, penyimpanan privat, persetujuan, pencabutan, profil egress, kontrol sentuh per versi dan probe jaringan MIDlet lokal.

- 016: bootstrap GitHub dan build Docker, uji installer dari unduhan pada push, pemeriksaan Supabase Auth, jeda dan uji ulang integrasi pembayaran/email di admin.

- Pesanan Digital, Cloud dan cPanel sandbox mendukung pengiriman manual kode uji terenkripsi, pemberitahuan, pembukaan satu kali dan pencabutan saat refund.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->