<!-- coderabbit-ai-generated:v1 -->

# Arsitektur ZetaCloud

Satu proses Go melayani dist dan /api pada 127.0.0.1:8080. React memakai Supabase JS untuk sesi PKCE dan token bearer. Chi meneruskan permintaan ke main.go; identitas diverifikasi lewat Auth dan peran diambil dari profiles. pgxpool menggunakan search_path zeta,public. Halaman admin dimuat dalam dialog khusus peran; keenam host masih menuju SPA yang sama.

- payment.go mengunci harga dan stok sebelum panggilan Fintar, lalu memproses webhook di transaksi kedua. Worker melepas satu reservasi tanpa tautan yang berusia lebih dari sepuluh menit per siklus 15 detik.
- business.go menerbitkan invoice, masa aktif sandbox, kredit saldo, refund, notifikasi dan tiket. Tidak ada panggilan untuk membuat VPS riil.
- integrations.go membatasi tujuan HTTP, mengelola versi rahasia dan membaca DigitalOcean. mail.go memproses satu pekerjaan tiap dua detik dengan SKIP LOCKED. Notifikasi setelah konfigurasi aktif ikut masuk antrean.
- browser_test.go hanya dikompilasi saat go test. Server lokal sementara melayani SPA produksi dengan fixture Auth dan HTTP tiruan di proses tes.

Batas arsitektur: status langganan sandbox lokal tidak menjamin kapasitas penyedia. Belum ada deployment agent, pengelola WebSocket, emulator, realtime atau layanan lintas region.