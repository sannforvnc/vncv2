<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:b174926b42e1770b550f362b14b20cce8e7866b01820d8b0ee34be6cb22fab2b -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ff4fc46ee94e8395da83c1383d717b50e78f24975dcf5b526dd86d7ff22e2bfd -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:16ee1bfa03e2610dcc7a3e9af7a3c76cf840eecc700e3a47ba1843a6c97cd301 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c813ec533377d623217bbc00afc02d79a8301688cf67ca8dddd7b68395ba397b -->

# ZetaCloud — kontrol rilis

**IN_PROGRESS — rilis ditahan.** Lingkungan lokal PostgreSQL 18, Go 1.26, Node 24. Tidak ada pesanan live yang diizinkan.

| Modul | Implementasi | Validasi / pekerjaan tersisa |
|---|---|---|
| Go, Chi, React, TypeScript, Tailwind, Vite, tema | IMPLEMENTED | Build dan smoke browser sebelumnya PASSED |
| Supabase PostgreSQL, Auth, peran, API, audit | IN_PROGRESS | Stub identitas lokal; OAuth, MFA, sesi lintas domain, RLS aktual BLOCKED |
| Marketplace VPS, J2ME, Cloud, Hosting, cPanel, Digital | IN_PROGRESS | 29 paket simulasi; listing publik, filter, editor. Belum ada delivery resmi |
| Harga, kupon, reseller | IN_PROGRESS | Gold dan kupon teruji lokal. Grosir, promo terjadwal, toko, affiliate dan komisi belum ada |
| Wallet, invoice, refund, renewal, laba | IN_PROGRESS | Saldo, invoice cetak, refund dan renewal manual sandbox PASSED; auto renewal, refund asli, laba bersih belum ada |
| Fintar | IN_PROGRESS | Mock QRIS, tanda tangan, rekonsiliasi PASSED; sandbox resmi dan refund gateway BLOCKED |
| DigitalOcean multi akun | IN_PROGRESS | Mock sinkronisasi manual dan terjadwal, prioritas dan jeda PASSED; alokasi dan provisioning belum ada |
| Civo, Linode, Vultr, UpCloud, AWS, Alibaba, Azure | IN_PROGRESS | Baca inventaris via mock PASSED, AWS DescribeInstances emulator PASSED. Region/gambar/paket, reservasi dan provisioning belum ada |
| VPS, SSH, WebSocket | NOT_STARTED | Manajemen, konsol, kredensial, otorisasi dan tes |
| JAR/JAD, Docker FreeJ2ME, RMS, noVNC | NOT_STARTED | Sesi, backup, kontrol sentuh, uji Android/iOS |
| Hosting dan lisensi | NOT_STARTED | Deployment, situs, database, TLS, batas, suspend, backup, reseller resmi |
| Dashboard pelanggan, riwayat, tiket, notifikasi | IN_PROGRESS | Tiket, notifikasi, saldo dan invoice Chromium mock PASSED; layanan nyata belum ada |
| Admin, produk, user, pengaturan integrasi | IN_PROGRESS | Monitoring, analitik, keamanan, domain, rotasi belum lengkap |
| SMTP2GO dan template | IN_PROGRESS | Mock SMTP2GO PASSED: antrean, pengujian rotasi, retry sampai 5 kali, dead. Template, pengiriman dan konfirmasi inbox nyata BLOCKED |
| Backup, install, update, uninstall, DNS dan HTTPS | IN_PROGRESS | Instalasi privat Ubuntu 26.04, update, rollback, detach dan TLS lokal PASSED. Ubuntu 22/24, enam domain dan pemulihan produksi BLOCKED |
| QA | TESTING | E2E lengkap, beban, kontrol akses, peninjauan keamanan, perangkat fisik belum lulus |

Riwayat: B01 (P2, scripts/bootstrap-admin.sh) psql mengabaikan kode keluar saat promosi kedua ditolak. Diperbaiki dengan exception; uji ulang mengembalikan 3 dan rollback. B02 (P1, payment.go) respons hilang menahan stok; worker melepas reservasi tanpa URL setelah 10 menit; tes pemulihan lokal lulus. Lihat B06.

B03 (P1, src/Account.tsx dan src/Admin.tsx): baris lama saat tab berganti membuat halaman kosong. Bersihkan data bersamaan dengan perubahan tab. PASSED pada 390×844 dan 1440×900. B04 (P2, browser_test.go): pencarian teks gabungan gagal untuk nomor invoice. Ganti locator ke role + nama; PASSED.

Bukti lokal: npm run build, go build -trimpath, go vet ./..., ZETA_BROWSER=1 scripts/test-db.sh lulus. PostgreSQL 18.7 dengan migrasi 001–007, identitas dan HTTP tiruan; restore 29 paket dan 19 tabel RLS. Belum membuktikan hasil pada akun asli.

B05 (P2, scripts/test-install.sh): PGUSER diwariskan ke pembuat DB sementara, autentikasi peer gagal. Peran postgres eksplisit untuk pembuatan dan pembersihan, tes instalasi ulang PASSED.

Bukti tambahan: scripts/test-aws.sh PASSED dengan AWS Emulator 1.0.1348 dan CLI 2.44.5, termasuk STS lokal dan respons EC2 kosong. GOFLAGS=-race ZETA_BROWSER=1 scripts/test-db.sh PASSED di Chromium 390×844. Satu dari 16 checkout bersamaan berhasil untuk satu stok. scripts/test-install.sh dan scripts/test-proxy.sh PASSED di Ubuntu 26.04 pada 6 hostname lokal; bukan uji sertifikat publik. Bukti SMTP2GO hanya HTTP tiruan. Dokumentasi tersedia di akar checkout.

B06 (P1, payment.go): webhook hilang menahan stok. Worker membaca transaksi pending dengan payment_id dan memverifikasi data sebelum settlement. Tes respons sukses lalu webhook ganda PASSED. B07 (P2, mail.go): crash setelah pengiriman bisa menggandakan email. Intent tersimpan sebelum menghubungi API; status ambigu masuk uncertain untuk ditinjau tanpa pengiriman otomatis. Uji pemulihan worker PASSED.

B08 (P1, payment.go): ID gateway hilang sesudah koneksi terputus. Pencarian memakai external_id dan merchant_ref UUID backend, nominal dan mode. Uji pemulihan mock PASSED. Pesanan lama tanpa referensi tetap perlu ditinjau.

Urutan berikut: kontrol layanan dan emulator → alokasi dan provisioning → verifikasi eksternal.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->