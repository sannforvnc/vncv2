<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c95dba48ff40d2ee1dd2d7143dd026b98c8ec8cc30e6337a62aab020be011643 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3dcd470ee7ad900ef4e633b1704b13de6e0d86da7bb979e356d5e728996c38bc -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7865de73d4883031d378a125a625cc9135e85dfb7e5f055bf2987fba124dc1a4 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c78c03466c65acae91da6cb222a7e263a7bff730f0988b3e29a59174b47a3797 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e1dfd3682fbb01e2405a09fecad7458be29107a02bcbd361555b4e4714e60b84 -->

# Kontrol dan batas pengujian

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:41364321e9f2af9bfacdc2c48ebb7f5e70d7f556089daea529cf996f49fe42e1 -->

Bootstrap hanya melalui terminal root dengan input tersembunyi. CA publik Supabase Root 2021 dari https://supabase-downloads.s3-ap-southeast-1.amazonaws.com/prod/ssl/prod-ca-2021.crt digunakan untuk verifikasi PostgreSQL saja. Perbarui CA sebelum April 2031. Base64 bukan enkripsi. Jaga kedua lokasi konfigurasi root 0600.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

Backend menghubungi Supabase Auth untuk setiap permintaan privat dan memeriksa email terkonfirmasi. Peran berasal dari profiles. RLS menolak akses langsung klien; backend sebagai pemilik skema wajib memfilter pemilik. Otorisasi menggunakan bearer, tanpa cookie sesi bersama. Hanya gunakan origin tepercaya dengan HTTPS. Caddy menolak framing dan MIME sniffing.

Kredensial integrasi menggunakan AES-GCM dengan nonce acak dan identitas layanan/versi sebagai data terautentikasi. Kunci induk berasal dari deployment. Jangan menghapus kunci lama atau mengubahnya tanpa migrasi terenkripsi. Akses log, dump dan tabel kontak dibatasi operator. Jangan kirim kata sandi lewat tiket. Klien HTTP membatasi waktu dan menolak redirect. Pengaturan tidak menerima URL provider bebas.

Bukti fungsional: pengujian memastikan pemisahan tiket, izin admin, validasi tanda tangan, penolakan perubahan harga klien, deduplikasi dan rollback saldo. Belum ada audit keamanan penuh. Batas permintaan global belum memberi isolasi per pengguna. MFA, kebijakan lintas subdomain, unggahan, isolasi Docker dan gateway terminal belum tervalidasi. Tahan rilis publik.

Supabase TOTP: formulir pendaftaran QR dan tantangan SDK. API memeriksa AAL2 setelah validasi bearer di /auth/v1/user bila ada faktor terverifikasi. Mock AAL1/2 dan tantangan browser desktop/390×844 PASSED. Pendaftaran QR, pemulihan, rotasi dan faktor pada proyek asli belum diverifikasi.

Konsol mensyaratkan HTTPS melalui proxy tepercaya, asal sama, tiket sekali pakai dan kunci host SSH tersemat. Target IPv4 port 22 berasal dari vps_instances, bukan parameter pengguna. Hanya langganan VPS aktif yang dibayar dalam mode live dan berstatus running memenuhi syarat. Pemeriksaan ulang setiap lima detik, batas 15 menit. Password dipakai untuk autentikasi sesi saja. Sebelum rilis, validasi rantai penerbitan host key, isolasi jaringan keluar, pencabutan sesi Supabase dan pembatasan sesi. Jangan mengaktifkan pemetaan dari data tidak terverifikasi.

Pustaka 015 dibatasi ke superadmin. Arsip diproses tanpa ekstraksi ke host, dengan batas format, ukuran, rasio, path dan jumlah berkas. Scanner dan startup tidak membuktikan game aman. Gunakan host Docker terpisah, penyimpanan privat, resolver tepercaya dan firewall keluar independen. Hanya daftarkan layanan game khusus yang dikuasai atau diotorisasi; jangan izinkan proxy, CDN bersama atau domain internal. Broker memeriksa nama dan IP tetapi tidak memeriksa isi TLS. Pengujian AppArmor, kuota volume dan konektivitas publik masih wajib.

Installer GitHub memerlukan revisi yang dipercaya operator, direktori privat dan host khusus. Perbandingan install.sh mendeteksi perubahan skrip antar revisi, bukan tanda tangan rilis. Hanya jalankan build sumber tepercaya. Bootstrap tidak mengaktifkan transaksi nyata. Jeda checkout bukan pencabutan kunci: rekonsiliasi dan callback tetap memverifikasi transaksi.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->