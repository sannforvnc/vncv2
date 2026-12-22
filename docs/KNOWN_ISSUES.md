<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9e9b8ec664ee935eda78e2e9fb42b94c0414055dc69b0cafbd47ea459e70b3be -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:600b8b598e676d61924088bf086c4f048e26e2de616bc39db18658df577f60a5 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7baec9439f75d79e2cfaadb045b6e6d0c5bfafb3e5e754a781d0e31737727946 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:4d3722d1d9c8c4bc1f68282d80c045fa2f24ef1f12ef700cf4e0f4518b1cf04d -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9f36b5185163b6f38f3ba333c68d7f58eb04a9e29c1f97ee0ee9e6536086c04d -->

# Gerbang terbuka

- Pembaruan installer memerlukan --update, pemeriksaan migrasi kompatibel dan akses database untuk membuat backup. Backup ZetaCloud tidak mencakup identitas Supabase Auth atau objek Storage.

<!-- /coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:04fd6a933c3e69316ead14c85d087d3364d2a5819dd880cc61a5e1c5c5d4eab8 -->

- Login PostgreSQL hosted dan integrasi asli memerlukan kredensial pemilik.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:95902a3f67fab37189209f97954e444f7e7ec235316a40a8c9a42fe9125be86f -->

- PostgreSQL dan Supabase Auth wajib. Cloudflare memeriksa zona tanpa mengubah DNS.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:280c163c260a617f038e358388d70ff54a463d6ad16a8cc933207e5508fff77d -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:2b883164dbb91be3e970c352c3ab89a898691e7026911ee3724e001951634e8c -->

B29: CA Ubuntu menolak rantai pooler Supabase. CA khusus berhasil memverifikasi host. HTTPS publik belum lulus sebelum deployment.

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c825742943e0eede32b58425e470dfc079a74adc857a380a8d1fe320722c1c2f -->

B30: jika installer lama berhenti pada lookup pemilik setelah COMMIT, unduh ulang installer dari main. Konfigurasi dan bootstrap pemilik yang telah selesai dipakai kembali.

B31: error Bootstrap failed: install (line 58) dapat berasal dari lebih dari satu tahap. Periksa pesan update terbaru dan proses pemegang lock sebelum mencoba kembali.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

Lihat [tracker dan regresi](../PROJECT_STATUS.md) untuk B01–B17 dan cakupan sandbox. Jangan menerima transaksi produksi.

- Publik: DNS/TLS/health enam host belum lulus. Semua rute menggunakan SPA yang sama.
- VPS: alokasi internal dan SSH fixture terpisah, belum ada provisioning berbayar. Hosting, cPanel, inventaris resmi dan toko reseller belum lengkap.
- Docker: host uji tidak mendelegasikan pids.max. Jangan menonaktifkan isolasi. noVNC pada perangkat fisik belum diuji.
- Auth, gateway, email dan provider memerlukan konfigurasi serta uji eksternal berizin.
- Host installer: belum ada bukti boot bersih Ubuntu target, penerbitan TLS, reboot VPS, firewall aktif atau restore Supabase hosted. Paket lokal bukan rilis. Pemulihan binary mengharuskan migrasi kompatibel. Kunci backup dan backup provider harus dikelola terpisah.

- 015: lihat B23–B24. Broker satu aliran dengan jeda antar koneksi; tidak semua metode Java ME tersedia. Pengujian internet publik, scanner langsung, penyimpanan objek dan kontrol perangkat fisik masih terbuka. Jangan menjual sesi.

<!-- /coderabbit-ai-generated:v1 -->