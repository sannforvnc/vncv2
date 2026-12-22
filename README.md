<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e67e73a0d631a5b9a420b4a32bf44b30db8a257e7c05c084db85ae5be0b67822 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c58eebbefe03c1f79a8f11761c6ea222a3aec1b9b4eb8f46ab781c505e20d1cf -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:88ecc1814939eb7e572996af3264f01ea08607567ce4d0bbe23e6e3bc0597253 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:289ee6ec2573e8bfdbb880d27287a415e35d1358695c706cf9eb6b60cc27a6c8 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:efd61f3c18e2b9dc4361843e49ff3e49ecc7e5e827c24d92f91ea35bb695a3e5 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:cd4cc1b187b0b4cd001019c16f268b2c66a97a9deddbb9de22a07e9ae30c0377 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:f46eac6b1ec4733ba8abae590e3b467800b90b29ff8d3d2fe91e37e17d3ddf56 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ab47a7a15b2a983d4609999df025d3d04de936a3a1c6ee5ba398fda43b257e46 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:b937f47a084d26154da39ca05f26039887802e4617fd86d8b2c059b1babc70a7 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:cbc0c381b407984aa82a92c22f8a3ec3ea16103cb087e2c129f3a2306cf62cd3 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:d198de3cfe8c06ea96564b5441ee5e8e4a27c47169cc41b5b52eac598c98b607 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:213c044cbf27d7f06c8b905f553f6ae31effb6c2fadaab6ce01a20b2cf59659e -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:385766c9fde0b831e2e9d1e53d873bfea2e5428a8dbad21047f64cace64f198a -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:dc3c3ed4c154c32c3e25a7e914dcc062ded9f9769d9d5472dd582be99127d253 -->

# ZetaCloud — marketplace sandbox

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:2df6209a7089fb882df790c637c13b5666662b36dc9580e12c61262190d23354 -->

**VPS baru:** ikuti [konfigurasi terminal](INSTALLATION.md#konfigurasi-terminal). Siapkan Supabase, UID pemilik terverifikasi dan DNS langsung ke VPS.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

This is an incomplete development build. Keep it private. No live payments or automatic service delivery. Product simulations are visible and cannot be purchased.

## Candidate packaging

Read [AGENTS.md](AGENTS.md), [current gates](PROJECT_STATUS.md) and [host setup](INSTALLATION.md). No stable release is available. Linux builders run `scripts/package.sh` and verify the SHA256SUMS inside release/. The root command `sudo bash install.sh` is for a verified, extracted bundle with protected runtime.env only. Host certification is outstanding. The four Actions workflows test changes and build candidates; none publishes a release.

## Setup

Use Go 1.26.12, Node 24, npm and PostgreSQL (tested on 18.7). The Go binary serves dist and the same-origin API on loopback port 8080. Run commands from the checkout.

1. Use a fresh Supabase project. Keep zeta out of exposed schemas. Set standard PostgreSQL connection variables (PGHOST, PGPORT, PGDATABASE, PGUSER, PGSSLMODE=verify-full, PGSSLROOTCERT, protected PGPASSFILE). Use a dedicated owner of zeta with permission to reference auth.users. Policies deny direct client access; the backend runs as schema owner, so API ownership checks are essential. For a disposable catalog preview only, create a local database and run `create schema auth; create table auth.users(id uuid primary key);` instead of using Supabase.
2. Back up existing databases before changes. For a new installation run `scripts/migrate.sh` (001–016). Only apply pending migrations to an existing database after backup. The runner refuses legacy schemas without a checksum ledger; see DATABASE_SCHEMA.md. All launch prices are simulations.
3. Inject variables named in .env.example through your secret manager (no automatic dotenv loading). DATABASE_URL is a pgx connection to the same database. Use an HTTPS SUPABASE_URL and sb_publishable_ key only. Never provide a service key to the browser. MASTER_KEY_BASE64 is a separate random 32-byte key encoded as standard base64. Preserve this key separately; changing it without re-encryption makes prior settings unreadable. Without Supabase settings only public catalog browsing works.
4. Run `npm ci`, `npm run build`, `go build .`, then `./zetacloud`. Run `scripts/health-check.sh`. Caddyfile is a locally tested reverse proxy example. All hosts currently serve the same app. Do not point production DNS at this build.
5. For private testing, enable confirmed email and the Google/GitHub providers in Supabase, restrict allowed redirects to the exact test origin and use the Supabase project callback with each OAuth provider. Sign in once to initialize the profile. Verify the intended owner independently, then use a privileged database connection and run `scripts/bootstrap-admin.sh VERIFIED_USER_UUID`. Sign in again. Dashboard → Admin Control Center exposes products, prices, reseller approvals, vouchers, orders, audit and settings.
6. Under Integrasi use only synthetic or authorized test accounts. DigitalOcean reads account status and droplet counts on save; see Audit for the snapshot. These are not saleable resources. Fintar only accepts test keys. Set the test webhook to the HTTPS test origin plus /api/webhook. Saving checks list access, not the webhook secret. Configure payment.paid, payment.expired and payment.failed events. Keep the matching signing secret until all pending test orders settle. Test with a draft Digital product, positive price, cost, price floor and stock, then publish. Do not upload or transfer provider login details. Paid events issue sandbox invoices and either test subscriptions or wallet credits. SMTP2GO sends a real test message when configured; only use a dedicated test inbox and test users. Late payments after release require investigation. Missing checkout links release after ten minutes; orders with payment IDs are polled for missing webhooks.
7. Run `scripts/test-db.sh` on a local Ubuntu development host with postgres sudo access. Set `ZETA_BROWSER=1` only with a registered, available cloud Preview and a current dist build. See PROJECT_STATUS.md for test scope.

## Backup and recovery

Use a trusted host with GnuPG and pg_dump matching the server. Set PG connection variables as above and BACKUP_KEY_FILE to a protected passphrase file outside the checkout. Use `scripts/backup.sh /protected/new.dump.gpg`. Back up the Supabase project, auth users and any object storage independently. The dump covers only zeta. Keep encryption keys independent of the backup. Stop writes and restore matching auth identities first in a new isolated database. Set PGDATABASE to the new target and run `scripts/restore.sh /protected/new.dump.gpg` on encrypted temporary storage. Verify order totals, profiles, audit history, encrypted settings and worker state before cutover. Preserve the old database and binary for rollback. Only local catalog recovery has been exercised.

## Release blockers

- [ ] Real Supabase login, recovery, MFA, cross-origin session handoff, authorization review, storage and Realtime.
- [ ] Full admin settings lifecycle, secure rotation and rollback, roles, monitoring, threaded ticket conversations and notification preferences.
- [ ] Full lifecycle for eight inventory adapters, catalog synchronization, transactional resource allocator, VPS lifecycle and live SSH mapping validation.
- [ ] Validate production Docker resource limits, RMS restore and noVNC including physical Android and iOS input and disconnect tests.
- [ ] Authorized resource inventory, automated hosting, license distributor integration and fulfillment recovery.
- [ ] Live gateway validation, reconciliation, live invoice/settlement and refund reconciliation, SMTP2GO delivery verification.
- [ ] Full pricing rules, reseller stores, commissions, referrals, costs and financial reporting.
- [ ] Security, concurrency, load, end-to-end and disaster recovery acceptance suites.
- [ ] Ubuntu installer, updates, rollback, uninstall, all six domain routes, TLS, production backup drills.

### J2ME sandbox

Stop active sessions before migration 015. Customer uploads have been retired. Only superadmins may submit versions, review scan results and publish games in Game Library. See INSTALLATION.md for the isolated test host and PROJECT_STATUS.md for validation limits.

See [GitHub bootstrap](INSTALLATION.md), [operator controls](ADMIN_GUIDE.md) and [release gates](RELEASE_CHECKLIST.md). Install only on a private staging host.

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

<!-- /coderabbit-ai-generated:v1 -->
