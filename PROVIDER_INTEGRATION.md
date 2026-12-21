<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:3a29b95c1abff6a3cfcf2d2ce0d77bc18eb99d3e7d0e8c563026c30a4556e87f -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:ec75c8e7108374a96138262c8a48f668a2abcf31efb2fa6be6d4073fe319f4ac -->

<!-- coderabbit-ai-generated:v1 -->

<!-- coderabbit-ai-generated-section:v1:a3c075570c3c66b23954ab85b6a03f2ef5c3d78c14dee3ab15e0d3d7f9c842d5 -->

# Integrasi penyedia

DigitalOcean: superadmin membuka Integrasi, memilih DigitalOcean dan memasukkan nama akun unik serta kredensial yang berwenang membaca account dan droplets. Nama yang sama berarti rotasi. Backend menguji GET /v2/account dan GET /v2/droplets?per_page=1. Akun harus aktif. Total dari meta.total dibandingkan dengan droplet_limit. Angka slot bukan jaminan CPU, disk, wilayah, harga, atau kapasitas jual.

Panel Provider menampilkan snapshot, waktu sinkronisasi, jeda, prioritas dan sinkronisasi manual. Worker mengambil satu akun jatuh tempo setiap 10 detik dan menjadwalkannya kembali setelah lima menit. Versi mencegah hasil lama menimpa rotasi. Jeda mencegah sinkronisasi manual; tidak ada provisioning. Akun dari sebelum migrasi 003 perlu disimpan ulang agar memiliki snapshot.

| Integrasi | Data terbaca | Konfigurasi selain nama akun |
|---|---|---|
| DigitalOcean | Limit, jumlah dan selisih droplet | Token |
| Civo | Instance serta sisa CPU, RAM, disk jika terukur | Token akses quota |
| Linode / Vultr | Hanya jumlah instance | Token lihat instance |
| UpCloud | Kredit dan batas akun jika tersedia | Bearer token |
| AWS | EC2 per region, kecuali terminated, maksimal 50 halaman | Access key ID dan secret, region komersial |
| Alibaba Cloud | Total ECS per region | Access key ID, secret, region |
| Microsoft Azure | Jumlah VM langganan, maksimal 50 halaman | Tenant dan subscription UUID, client ID dan secret |

scripts/test-db.sh menggunakan fixture HTTP untuk kedelapan layanan. scripts/test-aws.sh memerlukan [AWS Emulator](https://docs.aws.amazon.com/emulator/latest/userguide/getting-started-linux.html) 1.0.1348 dan AWS CLI 2.44.5 di PATH. CLI dan aplikasi tes mengarah ke emulator localhost dengan CA dan identitas sementara. Hasil ini hanya membuktikan DescribeInstances tanpa VM dan tanda tangan lokal; bukan operasi berbayar. Fitur pembuatan VM, penghapusan, reboot dan perubahan kapasitas belum tersedia.

DigitalOcean dengan UUID akun/tim: baca /v2/sizes dan /v2/images?type=distribution (maks. 20 halaman masing-masing). Bila pembacaan gagal, snapshot tetap menunjukkan kuota tanpa paket untuk alokasi. Provider → simpan wilayah, batas reservasi dan cadangan; Alokasi → pilih ukuran dan image. Reservasi internal berlaku 5 menit tanpa membuat VM. Pilihan dari akun aktif dengan snapshot <10 menit, identitas unik, prioritas numerik terendah lalu harga bulanan dan slot. Angka USD adalah biaya API, bukan harga pelanggan. Respons fixture mengacu ke [size](https://github.com/digitalocean/openapi/blob/main/specification/resources/sizes/models/size.yml) dan [image](https://github.com/digitalocean/openapi/blob/main/specification/resources/images/models/image.yml).

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->

<!-- /coderabbit-ai-generated:v1 -->