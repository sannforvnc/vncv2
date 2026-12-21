<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:37366e4f7b46ac774c74da6d731ed1cc7fb407ef108710d8a95d8fcd398d0082 -->

# REST /api

JSON, maksimum 64 KiB. Token bearer Supabase diperlukan selain rute publik. Kegagalan identitas 401, akses admin 403, input/operasi tidak tersedia 422, pembatasan 429, kesalahan internal 500. Beberapa batasan SQL masih memberi 500. Lakukan GET baru setelah mutasi; banyak operasi sukses mengembalikan null.

| Metode dan path relatif | Kontrak |
|---|---|
| GET health, config, products | Publik: ping DB, URL dan publishable key, paket simulasi/publik tanpa modal |
| POST webhook | Header Fintar-Signature-V1 dan raw body dari Fintar |
| GET me, orders, wallet, ledger, notifications, tickets | Profil sendiri, riwayat termasuk invoice dan masa aktif, saldo, mutasi, notifikasi, tiket |
| POST apply, tickets | Objek kosong untuk pengajuan reseller atau body teks tiket |
| POST checkout | id UUID, name, product, version, coupon opsional; alternatif topup dalam IDR tanpa product. Respons url |
| POST renew | id UUID operasi, order UUID induk, price untuk konfirmasi harga server |
| GET admin/products, customers, levels, orders, analytics, monitor, accounts, settings, tickets, logs | Daftar untuk administrator; tanpa nilai rahasia integrasi |
| POST admin/product | Objek produk lengkap dari editor. id=0 membuat; pembaruan memerlukan version terakhir |
| POST admin/level, admin/coupon | level dan discount, atau id pelanggan dan level. Kupon: code, percent, remaining, expires RFC3339 |
| POST admin/refund, admin/tickets | order untuk kredit saldo sandbox atau ticket dan body untuk jawaban |
| POST admin/settings | Superadmin: service dan key ditambah secret (Fintar), account (DigitalOcean) atau sender (SMTP2GO) |
| POST admin/sync, admin/accounts | Superadmin: service misalnya DigitalOcean:Tim; pengaturan juga memerlukan enabled dan priority |
| GET/POST admin/email | Superadmin: 100 pekerjaan terakhir, POST id untuk retry notifikasi gagal |

Tidak ada endpoint aktivasi pembayaran dari browser, provisioning live atau penarikan saldo.

<!-- /coderabbit-ai-generated:v1 -->