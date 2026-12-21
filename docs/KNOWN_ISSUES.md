<!-- coderabbit-ai-generated:v1 -->

# Gerbang terbuka

Lihat [tracker dan regresi](../PROJECT_STATUS.md) untuk B01–B17 dan cakupan sandbox. Jangan menerima transaksi produksi.

- Publik: DNS/TLS/health enam host belum lulus. Semua rute menggunakan SPA yang sama.
- VPS: alokasi internal dan SSH fixture terpisah, belum ada provisioning berbayar. Hosting, cPanel, inventaris resmi dan toko reseller belum lengkap.
- Docker: host uji tidak mendelegasikan pids.max. Jangan menonaktifkan isolasi. noVNC pada perangkat fisik belum diuji.
- Auth, gateway, email dan provider memerlukan konfigurasi serta uji eksternal berizin.
- Host installer: belum ada bukti boot bersih Ubuntu target, penerbitan TLS, reboot VPS, firewall aktif atau restore Supabase hosted. Paket lokal bukan rilis. Pemulihan binary mengharuskan migrasi kompatibel. Kunci backup dan backup provider harus dikelola terpisah.