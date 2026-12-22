<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:20d9673f1aa9934f1f49b777064c1e56a91159c9539de57c63b8d48ae4dde07b -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:88e23247ec573d5d950f57e936f85927592b800eab61eabcf5fe39db72a26358 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:6c89cc72b55449b79f5014831b7c68e4cff1de9254aa0f54cc6267a34928f8b9 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:19523bea329fc0ab1f35edf7771e33abe31ab03067970482ef9f38622e7388b9 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3b92aada2866732a6068becff1622ceb313ac97d2ade5e065015ea6ee62d6fc9 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:21d731e4cc013bd808797e0f107bf424dfb14721ea6d21af04f67e4849f49a01 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:9c8a98cc773bd806d89c8fdd81375562f6424101475cfbd7e94069b976203d40 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:41288d5db2d89367ef5351f833713eb46b1efe475cc32142385de95ebcead554 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7b7f4ad3108f7baea036f5efef6ed61649d04043482bf6d25a49705cff71f148 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e3ea70304b67b0361dfcbcf7ea17d9b046a21b0ca1447f5b23520ce7672c24fd -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:1b6fd58e06a12ea485a3238ad1b4a1bf6e674f8d4b85f397c1e9cba886eaf153 -->

# Skema PostgreSQL

Gunakan scripts/migrate.sh dari akar checkout untuk instalasi baru. Runner memakai satu transaksi, advisory lock, dan zeta.schema_versions berisi SHA-256. Versi terdahulu tidak boleh diedit. Tiap migrasi harus bernama tiga digit dengan baris begin; dan commit; sendiri. Jangan jalankan SQL individual setelah memakai runner.

| Versi | Isi |
|---|---|
| 001 | profiles.id → auth.users.id, levels, products, coupons, orders, payment_events, provisioning_jobs, settings, audit_logs dan support_tickets |
| 002 | 29 paket simulasi, harga IDR yang dapat diubah, tanpa kapasitas nyata |
| 003 | orders.kind, parent, days; wallets dan wallet_transactions, invoices, subscriptions, notifications, provider_accounts. Pesanan lama tanpa durasi masuk antrean review saat dibayar. |
| 004 | profiles.contact, email_queue, email_logs, trigger queue_notification untuk notifikasi setelah aktivasi SMTP2GO |
| 005 | orders.check_after, provider_accounts.check_after dan worker_health untuk polling |
| 006 | email_queue membedakan sending dan uncertain untuk mencegah retry ambigu |
| 007 | merchant_ref acak untuk transaksi baru dan indeks pemulihan mapping hilang |
| 008 | orders.category, games, emulator_sessions, foreign key gabungan game/pemilik, izin publikasi J2ME bila runtime siap. |
| 009 | price_rules, price_history, trigger pencatat harga dan fungsi quote untuk harga pelanggan dan perpanjangan. |
| 010 | profiles referral, orders attribution, commission_rules, commissions, commission_debts and wallet transaction kinds. |
| 011 | Persetujuan harga dan hari pada subscriptions, indeks waktu jatuh tempo. |
| 012 | provider_accounts limits, resource_reservations, allocation_pool (PostgreSQL 15+). |
| 013 | cost_reviews dan profit_report, laba per transaksi yang ditinjau. |
| 014 | vps_instances, console_tickets, console_targets (akses SSH hanya untuk pemetaan aktif). |
| 015 | Hentikan sesi lama. games lama dipertahankan tanpa publikasi. j2me_games, j2me_game_versions, j2me_game_files (referensi objek), j2me_game_scans, j2me_game_approvals, j2me_game_templates, j2me_emulator_instances (sebelumnya emulator_sessions), j2me_instance_games, j2me_network_profiles dan j2me_network_events memakai RLS. Akses backend lewat j2me_allowed dan view kompatibilitas emulator_sessions. |

Skema lama tanpa schema_versions: simpan backup. Cocokkan skema dan riwayat SQL di salinan, jalankan hanya file yang belum diterapkan memakai psql -X -v ON_ERROR_STOP=1 -f migrations/NNN.sql. Runner tidak mengadopsi skema lama otomatis. Jangan mengulang 002.

Kunci unik: satu invoice dan subscription per order, satu peristiwa per ID gateway, satu mutasi per jenis per order. RLS tanpa kebijakan akses klien langsung. Pemilik skema menjalankan backend dan bertanggung jawab atas penyaringan owner_id.

016: integration_controls (RLS) menyimpan jeda Fintar/SMTP2GO terpisah dari versi kredensial agar rotasi tidak mengaktifkan kembali layanan yang dijeda.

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