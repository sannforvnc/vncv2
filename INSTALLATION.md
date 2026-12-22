<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:452712c6c7c894a286bc50a63ea483e60ea984ce95f09b22d45b5a8ff8f57eeb -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:8749a0b3734c3b2678c74b675ced4cf1fa97cddd2e65ac29662a5f5cde591396 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ecc12ec2755c29375c3cc0839323ba275984f3b77ac9f469bc7b6f7c3be813a3 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e4ea53ce24943a9ffaaeb45274bf4c18625183e25f1d45742596b4e73c5bc472 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:886f60393019999ad40004e334de7ad35287d858c7c35678e8228b10e1358caf -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:76f06c09503d654845c4bba5bc3392394923d3cb68f0fea1d1dc4fe8e514eb86 -->

# Instalasi sandbox dari checkout

Prasyarat: pengguna non-root terpisah, Go 1.26.12, Node 24 dengan npm, PostgreSQL CLI kompatibel, Bash, flock, GnuPG, dan Caddy untuk uji proxy. Siapkan variabel di ENVIRONMENT_VARIABLES.md melalui secret manager. Gunakan database Supabase baru dan kredensial khusus. Jangan pakai data produksi.

1. Jalankan scripts/install.sh dari checkout. Skrip membuat build privat, menerapkan migrasi dengan checksum, lalu mengalihkan current secara atomik. Jika skema sudah ada diperlukan BACKUP_KEY_FILE. Tidak mengelola sistem operasi.
2. Jalankan dari direktori rilis dengan pasangan binary dan dist yang sama:

```sh
cd "${ZETA_ROOT:-$HOME/.local/share/zetacloud}/current"
./zetacloud
```

3. Dari checkout lain di terminal kedua jalankan scripts/health-check.sh. Buka http://localhost:8080 melalui akses privat. Setelah mendaftarkan pengguna terverifikasi dan masuk, periksa UUID di Supabase dan jalankan scripts/bootstrap-admin.sh UUID dengan hak istimewa DB yang sesuai. Masuk ulang.
4. Untuk melepas aplikasi, hentikan proses dan jalankan scripts/uninstall.sh. Konfirmasi DETACH hanya menghapus symlink current. Data, rilis dan backup dipertahankan.

Pengujian lokal Ubuntu dengan akses sudo postgres dan autentikasi peer: scripts/test-install.sh membuat database sementara, menjalankan instalasi dan pembaruan, mengecek preservasi data, melakukan rollback dan melepas symlink. scripts/test-db.sh menjalankan suite API terisolasi. Jangan jalankan fixture terhadap basis data pelanggan.

## FreeJ2ME (uji privat)

Gunakan host pengujian khusus dengan Docker Linux, cgroup v2 dan kapasitas disk terbatas. Akses daemon setara hak administratif; jangan bagikan dengan beban kerja lain. scripts/build-emulator.sh membangun image builder dan runtime dari FreeJ2ME eb4ac87e9a0b212ba701691eb67ee4892b2b1173 (sumber dan lisensi upstream di https://github.com/hex007/freej2me). Jaringan host dipakai saat build saja. Uji scripts/test-session.sh sebelum membuat ZETA_EMULATOR_ENABLED=1. Startup memeriksa pids=96, memori 384 MiB dan 0,5 CPU. Mode dinonaktifkan jika probe gagal. Jangan menerima JAR pihak luar di sandbox ini.

Untuk fixture tampilan dan transport HTTP/HTTPS/TCP lokal: ZETA_FIXED_PROBE=1 ZETA_TOUCH=1 scripts/test-session.sh dengan Preview aktif. Ini mengompilasi Probe.java dan memeriksa perubahan piksel via RFB. Tidak memvalidasi startup berkuota. Volume RMS Docker tidak dicakup oleh pg_dump.

## Paket systemd — kandidat staging, belum tersertifikasi

1. Gunakan checkout tepercaya dan bersih pada builder Linux x86_64 dengan Go 1.26.12, Node 24 dan npm. Jalankan scripts/package.sh. Verifikasi SHA256SUMS melalui kanal tepercaya secara terpisah; checksum sendiri bukan bukti asal. Di direktori release jalankan `sha256sum -c SHA256SUMS`, lalu ekstrak tar.gz dalam direktori privat kosong. Installer root tidak dijalankan dari checkout mentah.
2. Sediakan Ubuntu 22.04/24.04 khusus, systemd, minimal 1 GB RAM dan ruang bebas /opt 2 GiB, akses apt, PostgreSQL >=15, pg_dump dan pg_restore dengan versi mayor yang sama dengan server. Installer mencoba memasang client sesuai versi server, memakai repositori resmi PGDG dengan fingerprint terikat bila paket distro tidak tersedia. Gunakan database staging kosong dengan auth.users dan izin skema. Tidak memasang Supabase di VPS.
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ebc8ccdee1ba530e245db4ed1d824ce323e98a1ea27885a8e97d0032e845c152 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7aad5e3bd19d96cab0250d77679f55529417b1ca98b7f4c3fe0578bfaf88ce8c -->

3. Jalankan sudo bash install.sh dari paket tepercaya. Instalasi baru interaktif memakai domain publik. Gunakan ZETA_MODE=staging untuk pengujian privat.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->
4. Untuk uji domain terkontrol, setelah DNS benar dan firewall SSH diamankan, gunakan `sudo ZETA_MODE=public bash install.sh` di host khusus. Hanya untuk staging yang diizinkan. Membuka aturan TCP 80/443 UFW, tidak mengaktifkan firewall yang sebelumnya nonaktif. Caddy mengelola TLS. Konfigurasi Caddy berbeda harus diselesaikan operator. Kegagalan HTTPS bukan sukses; periksa journalctl -u caddy dan jalankan ulang setelah DNS/sertifikat siap.
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:8c0409b0fe968a4f21d7b798c66f63f1a93e74fe4c1f3166ec5649b0f76044ab -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:d7fe1ca453846ec3b05d7f82ce8a3434336a75d7a3ed07d117058c88ca725c7b -->

5. Salin /etc/zetacloud/backup.key ke penyimpanan rahasia terpisah. Periksa sudo bash health-check.sh. Untuk pembaruan gunakan hanya paket baru tervalidasi dengan migrasi kompatibel, jalankan sudo bash update.sh dari direktori ekstraksi baru. Jika gagal setelah beralih, skrip memilih binary terdahulu dan merestart layanan, bukan mengembalikan database atau konfigurasi sistem. Periksa kesehatan dan log /var/log/zetacloud-install.log. sudo bash uninstall.sh membutuhkan DETACH dan hanya mematikan unit aplikasi. Jika installer telah diunduh langsung dari GitHub, jalankan installer tersebut dengan argumen `--update` dan ZETA_REVISION yang sesuai. Update memeriksa seluruh migrasi lama sebelum backup dan migrasi. Untuk instalasi dengan database belum dikonfigurasi, jalankan update untuk meneruskan konfigurasi terminal.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->
6. Belum tersedia unduhan rilis resmi. Jangan gunakan curl | sudo bash. Docker tidak diberikan kepada proses systemd, emulator nonaktif.

### Library 015 (hanya host uji khusus)

Hentikan sesi sebelum migrasi. Bangun ulang kedua image dari checkout memakai scripts/build-emulator.sh. Siapkan bucket Supabase Storage privat j2me, tanpa akses anon atau pelanggan. Sediakan J2ME_STORAGE_KEY hanya di proses API dari secret store, J2ME_CLAMD_SOCKET ke socket Unix clamd dengan signature terkini dan pemindaian arsip, J2ME_EGRESS_ALLOW berupa daftar nama DNS:port huruf kecil dipisah spasi, hanya layanan game yang diizinkan. Kosong berarti offline. Jangan tambahkan ini ke konfigurasi installer systemd staging. Uji cgroup dan pembatasan host dahulu.

Superadmin → Game Library: unggah paket legal, isi profil dengan subset tujuan tersebut, periksa hasil, tinjau dengan catatan, lalu publikasikan. Pakai Nonaktifkan segera untuk mencabut versi. Startup Java dan RFB saja tidak membuktikan kompatibilitas game. Uji tujuan milik sendiri, penyimpanan privat dan isolasi pada host khusus sebelum penggunaan lain.

## Bootstrap GitHub dari direktori privat kosong

Jalur staging (Ubuntu 22.04/24.04 x86_64, systemd, 2 GB RAM, 8 GiB kosong, Docker). Ambil SHA 40 digit dari push yang telah ditinjau dan lulus CI. Pastikan direktori unduhan hanya bisa ditulis administrator. Jalankan:

```bash
curl -fsSL "https://raw.githubusercontent.com/sannforvnc/vncv2/${REV:?set REV}/install.sh" -o install.sh && sudo ZETA_REVISION="$REV" bash install.sh
```

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:dafd077d513f9429b2c03c7d9e4c55d8ecc66a9b8a79145a7d4f2e03efc9bb36 -->

Installer mengambil revisi yang sama, membandingkan skrip, membangun React dan Go dalam Docker lalu memasang layanan systemd. Gunakan SHA yang sudah diverifikasi untuk ZETA_REVISION selama main belum dirilis.

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:e42d642eda75025e95651b74715da53f2943b193a1aad8d1275b3286b4113d8a -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:c6b138a0fb22a3b5a5d4e7a342357a58f85916fd0819f4f0c1da145ac4ff9fd3 -->

## Konfigurasi terminal

<!-- /coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:818f97554d5c272e2e590e544c91645808da324ab3309886710c038918dbbfe7 -->

1. Jalankan perintah di atas pada VPS 49.128.188.216. Jika versi lama terdeteksi, konfirmasi pembaruan. Jangan hapus konfigurasi lama. Installer menonaktifkan unit setup web lama.

<!-- /coderabbit-ai-generated:v1 -->
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7df9ec8e02af26bcb5ffac3e304f398bac74986fdf23f005b6c033cf8d344cf3 -->

2. Pastikan record A DNS only untuk zetacloud, admin, login, console, vnc dan api-zetav1 di zeetasi.cloud mengarah ke VPS tanpa AAAA. Caddy menangani TLS dan WebSocket. Pastikan Civo mengizinkan 80/443, port SSH khusus administrator serta DNS dan koneksi keluar 5432/443. UFW nonaktif tidak diaktifkan paksa.

<!-- /coderabbit-ai-generated:v1 -->
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:96f1cd91003dfb743427f987ae70b98cb5119fcd9b709ddfa0f7199ee0f7ca1f -->

3. Proyek vdyhtavaolqzseitflpz, Session Pooler aws-0-ap-northeast-2.pooler.supabase.com:5432, database postgres dan role pooler sudah ditentukan. Masukkan Publishable Key, Secret Key opsional, Database Password asli tanpa percent-encoding dan UID dari Authentication → Users dengan email terverifikasi. Jangan gunakan password GitHub. Tidak ada halaman setup.

<!-- /coderabbit-ai-generated:v1 -->
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:8115760ed45d3837bf86446c26192473c42ddbfdd32c345043a9315447efe141 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:048379239acaff0611150b45bf33a106a0b8f059b9c08368f3bf0d2a38853328 -->

4. Installer memeriksa Auth, DNS, TCP, TLS verify-full, role dan query, lalu membuat /opt/zetacloud/.env root 0600. Untuk database lama gunakan konfigurasi dan master key asli. Migrasi dan bootstrap pemilik otomatis. Enter melewati Fintar sandbox, SMTP2GO, Cloudflare dan provider. Untuk Civo isi region agar installer dapat membaca aturan firewall akun untuk IP VPS (100 instance pertama).

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:7fa2b93392c50d190c0cccbb1400695bf1edf42755013272da46c7fca53aa17c -->

5. Setelah pemeriksaan HTTPS, API, frontend, worker dan WSS console berhasil, buka https://admin.zeetasi.cloud. Lengkapi integrasi opsional di Admin → Integrasi. Status Storage memeriksa metadata bucket privat j2me, bukan unggah. WSS tidak menguji sesi pelanggan. Jangan buka port internal.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->