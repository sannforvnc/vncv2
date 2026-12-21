<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:2e8bf7ddc3205824efd77609c6bd7c253517cc81ff67f31b1cb08a1e7bac7a51 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:fb66a9341cd4bb162d44ffe497d59a6c8c1e6d5b7d820eaebabb298304e0b142 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:89e8ed6a64dad950f21af09b483d9f15bc30f045eb6853910f27660b2aa04e9f -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ff768e4195be8326479baeb1ceba6ba50f1ccfae5e39635fa7da156020980b89 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e2d337b1edfa2141503ef65aab4eacf48d53d2968fd8331a2e3ec39bcc47b73d -->

# Pembayaran dan saldo uji

Hanya kunci ft_test_ diterima. Superadmin menyimpan kunci dan rahasia webhook di Integrasi. Pemeriksaan daftar transaksi bukan verifikasi webhook. Daftarkan HTTPS /api/webhook pada lingkungan uji. Referensi: [transaksi](https://fintar.id/docs/api/transactions/create), [webhook](https://fintar.id/docs/api/webhook).

Server memilih harga terendah dari diskon level dan aturan aktif yang memenuhi syarat (promo, pelanggan, reseller, pembelian berulang), lalu menghitung kupon dengan pembulatan diskon ke bawah dalam IDR. Harga di bawah floor_price ditolak. UUID checkout adalah kunci idempotensi. Tautan checkout QRIS berasal dari POST /v1/transactions. Verifikasi raw body dengan HMAC SHA-256, toleransi 300 detik dan dukungan beberapa v1. Cocokkan ID order, payment request, nominal, mata uang, mode dan status. Pesanan kedaluwarsa/gagal melepaskan stok dan kupon; pembayaran terlambat memerlukan review.

Top-up uji Rp10.000–10.000.000. Pembayaran menghasilkan satu invoice cetak. Saldo dapat memperpanjang simulasi aktif dengan harga paket terkini setelah diskon level. Refund internal pembelian tanpa renewal mencabut simulasi dan mengkredit wallet uji sekali; tidak mengembalikan dana melalui gateway. Admin → Laba transaksi: superadmin mengonfirmasi biaya gateway, pajak, operasional, tambahan dan pengembalian modal. Laba sandbox = nominal setelah diskon − refund − modal + modal dipulihkan − komisi aktif − seluruh biaya tersebut. Belum dikonfirmasi berarti laba belum diketahui. Konfirmasi ulang setelah refund. Biaya top-up dan beban di luar transaksi belum dialokasikan.

Worker mengambil satu pesanan pending dengan payment_id setiap 15 detik setelah jendela dua menit, lalu membandingkan [respons Fintar](https://fintar.id/docs/api/transactions/retrieve) dengan snapshot. Jika ID gateway hilang, worker mencari kecocokan unik dengan external_id dan merchant_ref dari server melalui [daftar transaksi](https://fintar.id/docs/api/transactions/list). Order lama tanpa referensi tidak dicari. Belum ada settlement riil, refund ke sumber dana, atau validasi merchant sandbox resmi. Jangan rotasi secret saat masih ada pesanan pending.

Sandbox commission is recorded after confirmation, limited by cost headroom. Admin approval and wallet payout are separate. Refunds reverse credits; insufficient balance creates a debt offset against later payouts.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->