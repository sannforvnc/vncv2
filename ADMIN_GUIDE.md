<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:167f1a12bc720b0439eb070eece5b0309d4ad9e8b87cbcf223b19ccdfa3ac1a1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3226e4f3883d4719eab048b17ccdd3c1034d5bd4b2cff65644c256dc52d03ac9 -->

# Operasi ZetaCloud · staging

Gunakan identitas Supabase terverifikasi. Setelah login pertama, operator di host tepercaya menjalankan scripts/bootstrap-admin.sh dengan UUID pengguna dan konfigurasi PG untuk memberi peran superadmin pertama. Periksa hasil di Audit.

## Integrasi

Superadmin → Integrasi. Fintar hanya menerima key uji dan secret webhook; daftarkan /api/webhook pada origin API HTTPS. Uji koneksi membaca API transaksi. Jeda menghentikan checkout baru; callback dan rekonsiliasi tagihan yang sudah dibuat tetap berjalan. Hindari rotasi ketika ada tagihan terbuka.

SMTP2GO mengirim pesan uji lewat antrean ke alamat superadmin. Periksa status di Antrean email. Respons accepted berarti API menerima permintaan, bukan jaminan masuk inbox. Jeda menahan pengiriman notifikasi reguler; uji eksplisit tetap diproses. Lanjutkan untuk memproses antrean tertunda.

Masukkan nama unik per akun cloud. Lihat hasil sinkronisasi dan nonaktifkan akun di Provider. Gunakan Alokasi hanya untuk reservasi uji. Jangan menerbitkan produk yang belum memiliki jalur pemenuhan resmi. Perubahan harga memerlukan versi produk terkini.

## Operasional

Periksa Kesehatan, Domain dan Audit. Kredensial bootstrap, domain proxy dan kunci induk dikelola operator host. Jangan simpan nilainya dalam tiket. Game Library khusus superadmin di host emulator privat; ikuti INSTALLATION.md. Hosting otomatis dan lisensi distributor belum tersedia.

Superadmin → Pesanan → Kirim kode uji. Hanya untuk pesanan sandbox kategori Digital, Cloud atau cPanel yang sudah dibayar dan masih aktif. Gunakan penanda TEST- diikuti minimal empat karakter sintetis. Pelanggan membuka kode sekali di Pesanan. Jika respons hilang setelah commit, kode tidak dapat dibaca ulang. Ini tidak mengaktifkan lisensi, memindahkan akun atau membuat resource.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->