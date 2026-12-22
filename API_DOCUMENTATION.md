<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:37366e4f7b46ac774c74da6d731ed1cc7fb407ef108710d8a95d8fcd398d0082 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:bfd2b1cad7640c7f7424bb0988b23b00e898c2ac4b22894d8394d854c3d7f9c1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:632a3d5d733e35796540d11ead2e345e6767074328d417b61e59aa744e4f5462 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:b09e720dcf7f487c4c4a769599ced5140dd686a3613ba143bbba16fb0e93def5 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:caac162eed6687410f661be755af706b56dcae61db40df01098aa4325327a592 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:06d7992298e7459f64b20511e8dbcf5899e1d67738197e321b857c368fae1e2a -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:b8cfced8c42ec97b6aac55bef3aa968848112c036869babac49a4d73474fe5fe -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e73723300a546c23c2ad6300fb690e66ff52b99865a0264d97956ef8c15eecd6 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:98247cac09381a1c4ddd3598ccae1ebc59b64c490468f80fc58185f35f31be64 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:dc7db77ae27d533b42af5b20fdec8ee7c6b0742667c91ec29b35947195999b6c -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9d9256f1db5e6405cec00f42e48410f3acbfdf6aa89989ccae35a013489c2f8a -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:36b12899a8128e5c2f03282dcca215985f3e26b828b2ed6d6dd43def3066a29c -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:877b67b2c8718e9b721ebc4308546d033726a5d8d0dea91d4bc29888a0557618 -->

# REST /api

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:049d36007cdbd63d04a2508781e20388f6e60a8c6dbab5a64262bb0ef45c50bb -->

GET /api/admin/environment (superadmin) mengembalikan daftar Service, Status, Checked dan Guide tanpa nilai rahasia. Pengujian DNS dapat memakai cache 60 detik. Fintar, email dan inventaris menggunakan hasil pemeriksaan tersimpan. Tidak ada API setup.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

JSON, maksimum 64 KiB. Token bearer Supabase diperlukan selain rute publik. Kegagalan identitas 401, akses admin 403, input/operasi tidak tersedia 422, pembatasan 429, kesalahan internal 500. Beberapa batasan SQL masih memberi 500. Lakukan GET baru setelah mutasi; banyak operasi sukses mengembalikan null.

| Metode dan path relatif | Kontrak |
|---|---|
| GET health, config, products | Publik: ping DB, URL dan publishable key, paket simulasi/publik tanpa modal |
| POST webhook | Header Fintar-Signature-V1 dan raw body dari Fintar |
| GET offers | Harga khusus pengguna dari fungsi quote, tanpa modal |
| POST admin/prices | changes: array maksimum 500 entri id, price, version; berlaku atomik |
| GET admin/history, admin/rules | 200 perubahan terakhir atau aturan diskon |
| POST admin/rules | product, kind (promo, loyalty, reseller, customer), amount, starts, ends, threshold atau customer. Kirim id saja untuk menonaktifkan |
| GET me, orders, wallet, ledger, notifications, tickets | Profil sendiri, riwayat termasuk invoice dan masa aktif, saldo, mutasi, notifikasi, tiket |
| GET games?order=UUID | Versi PUBLISHED yang lolos pemeriksaan dan sesuai langganan pemilik. Unggah pelanggan ditolak (403). |
| GET admin/library | Superadmin: versi, hash, pemeriksaan, persetujuan, jumlah koneksi lokal dan 10 kejadian jaringan terakhir per versi. |
| POST admin/library | Superadmin: multipart title, version, jar (JAR atau ZIP ≤4 MiB), jad opsional ≤64 KiB untuk JAR, game UUID untuk versi baru, category, cover HTTPS, description, instructions, compatibility, customer, product, level, endpoints dipisah spasi, kib 8–512. Periksa state respons, HTTP 200 dapat berarti karantina. |
| POST admin/library | JSON id versi, action approve (note wajib), publish, disable, reject, edit metadata atau archive seluruh game yang sudah tidak aktif. |
| POST play | order dan action start (tambahkan game), stop, atau connect untuk cookie tiket HttpOnly 20 detik |
| GET display | Upgrade WebSocket noVNC, origin sama dan tiket sekali pakai |
| POST apply, tickets | Objek kosong untuk pengajuan reseller atau body teks tiket |
| POST checkout | id UUID, name, product, version, expected (konfirmasi harga sebelum voucher), coupon opsional; alternatif topup dalam IDR tanpa product. Respons url |
| POST renew | id UUID operasi, order UUID induk, price untuk konfirmasi harga server |
| GET admin/products, customers, levels, orders, analytics, monitor, accounts, settings, tickets, logs | Daftar untuk administrator; tanpa nilai rahasia integrasi |
| POST admin/product | Objek produk lengkap dari editor. id=0 membuat; pembaruan memerlukan version terakhir |
| POST admin/level, admin/coupon | level dan discount, atau id pelanggan dan level. Kupon: code, percent, remaining, expires RFC3339 |
| POST admin/refund, admin/tickets | order untuk kredit saldo sandbox atau ticket dan body untuk jawaban |
| POST admin/settings | Superadmin: service dan key ditambah secret (Fintar), account (DigitalOcean) atau sender (SMTP2GO) |
| POST admin/sync, admin/accounts | Superadmin: service misalnya DigitalOcean:Tim; pengaturan juga memerlukan enabled dan priority |
| GET/POST admin/email | Superadmin: 100 pekerjaan terakhir, POST id untuk retry notifikasi gagal |

Tidak ada endpoint aktivasi pembayaran dari browser, provisioning live atau penarikan saldo.

Checkout accepts optional referral UUID. GET /api/affiliate returns own reporting. GET/POST /api/admin/rates (scope all, product:ID or category:Digital, rate percent, hold days, minimum IDR); GET/POST /api/admin/commissions (order, action approve or pay).

POST /api/automatic {order, enabled, price, days}. Price and duration must match the current eligible quote when enabling. The sandbox worker attempts wallet debit in the final two hours, pausing with notification on changed terms or insufficient funds.

GET /api/admin/domains: six fixed hostnames, DNS resolution, HTTPS verification, certificate expiration, time and database probe. Read only; one minute cache.

GET admin/capacity: DigitalOcean trial capacity and active holds. Superadmin POST admin/accounts adds optional region, limit and safety. POST admin/capacity with id UUID, region, plan and image to hold one slot for five minutes, id alone to release. Internal sandbox reservations only.

GET admin/costs returns transaction economics, reviewed net and margin or null. POST admin/costs (superadmin only) expects order, status, version (0 initially), gateway, operations, tax, extra, recovered. IDR integers. Only refunded orders can recover provider cost. Refund requires renewed confirmation.

POST terminal {order} with authenticated owner returns an ephemeral ticket valid up to 20 seconds. GET console is an HTTPS WebSocket upgrade, same origin. First text frame carries ticket and password. Server sends ready, then binary terminal data; client sends binary input and resize JSON with rows and cols. Never log frames. No live provisioning workflow yet.

POST /api/admin/integration (superadmin): service Fintar atau SMTP2GO, version integer aktif, action pause/resume/test. Jeda hanya berlaku pada checkout baru atau pengiriman reguler. Uji SMTP2GO masuk antrean kandidat dan membuat versi baru bila diterima. GET /api/admin/settings menampilkan latest dan paused tanpa kunci.

POST /api/admin/delivery dengan order UUID dan code simulasi TEST- (9–256 byte) memerlukan superadmin. POST /api/claim dengan order UUID mengembalikan code sekali ke pemilik. Hanya order sandbox berbayar dengan langganan aktif. Kolom fulfillment pada daftar pesanan menampilkan ready/claimed dan bukan isi pengiriman.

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