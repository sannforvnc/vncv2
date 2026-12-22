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

3. Dari direktori ekstraksi tepercaya jalankan `sudo bash install.sh`. Pada VPS baru tanpa konfigurasi, ikuti First-Time Setup di bawah. Mode privat adalah default.

<!-- /coderabbit-ai-generated:v1 -->
4. Untuk uji domain terkontrol, setelah DNS benar dan firewall SSH diamankan, gunakan `sudo ZETA_MODE=public bash install.sh` di host khusus. Hanya untuk staging yang diizinkan. Membuka aturan TCP 80/443 UFW, tidak mengaktifkan firewall yang sebelumnya nonaktif. Caddy mengelola TLS. Konfigurasi Caddy berbeda harus diselesaikan operator. Kegagalan HTTPS bukan sukses; periksa journalctl -u caddy dan jalankan ulang setelah DNS/sertifikat siap.
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:8c0409b0fe968a4f21d7b798c66f63f1a93e74fe4c1f3166ec5649b0f76044ab -->

5. Salin /etc/zetacloud/backup.key ke penyimpanan rahasia terpisah. Periksa sudo bash health-check.sh. Untuk pembaruan gunakan hanya paket baru tervalidasi dengan migrasi kompatibel, jalankan sudo bash update.sh dari direktori ekstraksi baru. Jika gagal setelah beralih, skrip memilih binary terdahulu dan merestart layanan, bukan mengembalikan database atau konfigurasi sistem. Periksa kesehatan dan log /var/log/zetacloud-install.log. sudo bash uninstall.sh membutuhkan DETACH dan hanya mematikan unit aplikasi. Jika installer telah diunduh langsung dari GitHub, jalankan installer tersebut dengan argumen `--update` dan ZETA_REVISION yang sesuai. Update memeriksa seluruh migrasi lama sebelum backup dan migrasi. Untuk instalasi dengan database belum dikonfigurasi, jalankan update untuk meneruskan setup privat.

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

## First-Time Setup

1. Jalankan installer dari terminal SSH. Installer selesai dengan status NEEDS_CONFIGURATION bila belum ada konfigurasi database. Biarkan layanan setup aktif.
2. Di komputer Anda, buka tunnel yang dicetak installer: `ssh -N -L 8787:127.0.0.1:8787 -L 8080:127.0.0.1:8080 USER@IP_VPS`. Buka http://127.0.0.1:8787 dan masukkan kode pemilik yang dicetak ke terminal privat.
3. Siapkan proyek Supabase baru. Masukkan Project URL, Publishable Key dan, bila perlu Storage J2ME, Secret Key. Klik **Uji Supabase & lanjut**. Pilih **Lewati database untuk sekarang** bila belum siap. Untuk melanjutkan, buka kembali dashboard, masukkan kode pemilik dan klik lanjut dengan kolom Supabase kosong.
<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:8115760ed45d3837bf86446c26192473c42ddbfdd32c345043a9315447efe141 -->

4. Untuk aktivasi, salin host **Connect → Session pooler** (port 5432), gunakan Database Password dari proyek dan masukkan User UID pemilik dengan email terkonfirmasi. Password GitHub dan Supabase Secret Key tidak digunakan sebagai password PostgreSQL. Dashboard memverifikasi koneksi dan menjadwalkan migrasi serta aktivasi systemd. Setelah health check selesai, buka http://127.0.0.1:8080. Jika aktivasi gagal, lihat `journalctl -u zetacloud-activate.service` dan gunakan **Coba aktivasi lagi** setelah masalah diperbaiki. Masukkan password asli tanpa percent-encoding; wizard menangani karakter khusus.

<!-- /coderabbit-ai-generated:v1 -->
5. Tambahkan Fintar, SMTP2GO, Cloudflare atau provider di Admin → Integrasi bila siap. Cloudflare menguji akses baca zona; atur record DNS secara terpisah. Untuk pemulihan gunakan konfigurasi root 0600 dengan master key asli. Jangan membuka port 8787 atau 8080 ke internet.

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->