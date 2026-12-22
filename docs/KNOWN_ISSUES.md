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

- Koneksi Supabase hosted dan alur wizard menggunakan kredensial pemilik belum diuji.

<!-- /coderabbit-ai-generated:v1 -->

- Marketplace dan dashboard admin utama bergantung pada PostgreSQL. Mode NEEDS_CONFIGURATION hanya menyalakan dashboard setup privat. Cloudflare tidak mengubah DNS.

<!-- /coderabbit-ai-generated:v1 -->

Wizard: hanya proyek hosted baru dengan host Direct atau Session pooler, sandi kompatibel systemd, dan pilihan privat atau enam domain tetap. Koneksi hosted dan pengujian clean VPS masih memerlukan akses.

<!-- /coderabbit-ai-generated:v1 -->

Lihat [tracker dan regresi](../PROJECT_STATUS.md) untuk B01–B17 dan cakupan sandbox. Jangan menerima transaksi produksi.

- Publik: DNS/TLS/health enam host belum lulus. Semua rute menggunakan SPA yang sama.
- VPS: alokasi internal dan SSH fixture terpisah, belum ada provisioning berbayar. Hosting, cPanel, inventaris resmi dan toko reseller belum lengkap.
- Docker: host uji tidak mendelegasikan pids.max. Jangan menonaktifkan isolasi. noVNC pada perangkat fisik belum diuji.
- Auth, gateway, email dan provider memerlukan konfigurasi serta uji eksternal berizin.
- Host installer: belum ada bukti boot bersih Ubuntu target, penerbitan TLS, reboot VPS, firewall aktif atau restore Supabase hosted. Paket lokal bukan rilis. Pemulihan binary mengharuskan migrasi kompatibel. Kunci backup dan backup provider harus dikelola terpisah.

- 015: lihat B23–B24. Broker satu aliran dengan jeda antar koneksi; tidak semua metode Java ME tersedia. Pengujian internet publik, scanner langsung, penyimpanan objek dan kontrol perangkat fisik masih terbuka. Jangan menjual sesi.

<!-- /coderabbit-ai-generated:v1 -->