<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3a29b95c1abff6a3cfcf2d2ce0d77bc18eb99d3e7d0e8c563026c30a4556e87f -->

# Integrasi penyedia

DigitalOcean: superadmin membuka Integrasi, memilih DigitalOcean dan memasukkan nama akun unik serta kredensial yang berwenang membaca account dan droplets. Nama yang sama berarti rotasi. Backend menguji GET /v2/account dan GET /v2/droplets?per_page=1. Akun harus aktif. Total dari meta.total dibandingkan dengan droplet_limit. Angka slot bukan jaminan CPU, disk, wilayah, harga, atau kapasitas jual.

Panel Provider menampilkan snapshot, waktu sinkronisasi, jeda, prioritas dan sinkronisasi manual. Worker mengambil satu akun jatuh tempo setiap 10 detik dan menjadwalkannya kembali setelah lima menit. Versi mencegah hasil lama menimpa rotasi. Jeda mencegah sinkronisasi manual; tidak ada provisioning. Akun dari sebelum migrasi 003 perlu disimpan ulang agar memiliki snapshot.

Uji: scripts/test-db.sh menggunakan transport tiruan, dua akun, penonaktifan dan pembacaan kuota. Civo, Linode, Vultr, UpCloud, AWS, Alibaba dan Azure belum tersedia. Jangan menjual akses akun atau menggunakan data tiruan sebagai inventaris.

<!-- /coderabbit-ai-generated:v1 -->