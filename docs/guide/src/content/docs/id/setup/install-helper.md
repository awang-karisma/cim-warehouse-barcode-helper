---
title: "Pasang dan perbaiki Helper"
description: "Siapkan Warehouse Barcode Helper di Stasiun Cetak Linux, ubah pengaturannya, dan atasi masalah yang umum."
---

Warehouse Barcode Helper mencetak label dari aplikasi web tanpa jendela cetak browser. Pasang di setiap Stasiun Cetak, yaitu komputer yang terhubung ke Printer Label. Halaman ini ditujukan untuk administrator, dan untuk Linux.

## Pasang

Anda memerlukan desktop Linux dengan systemd, dan Printer Label ZPL yang terhubung lewat USB. Masuk sebagai orang yang akan mencetak, dan jangan gunakan `sudo`.

1. Unduh `warehouse-barcode-helper-linux-x86_64-….tar.gz` dari halaman rilis Helper di GitHub.
2. Di terminal, dalam folder unduhan, jalankan:

   ```sh
   tar -xzf warehouse-barcode-helper-linux-x86_64-*.tar.gz
   ./warehouse-barcode-helper install
   ```

3. [Tambahkan alamat aplikasi web](#ubah-pengaturan) ke berkas pengaturan. Sebelum itu, belum ada situs yang bisa mencetak.
4. Buka cetak langsung di aplikasi web. Jika browser bertanya apakah situs boleh mengakses aplikasi lain di perangkat ini, pilih **Allow** dan centang kotak agar pilihannya diingat.
5. Cetak satu label dan periksa hasilnya.

Helper langsung berjalan, dan berjalan lagi setiap kali Anda masuk. Perintah pemasangan menampilkan lokasi semuanya:

| Apa | Lokasi |
| --- | --- |
| Program | `~/.local/bin/warehouse-barcode-helper` |
| Pengaturan | `~/.config/warehouse-barcode-helper/settings.yaml` |
| Log | `journalctl --user -u warehouse-barcode-helper` |

### Perbarui

Unduh versi yang lebih baru, lalu jalankan dua perintah yang sama. Helper lama menyelesaikan label yang sedang dikirim, dan pengaturan Anda tetap ada. Untuk melihat versi yang terpasang:

```sh
~/.local/bin/warehouse-barcode-helper -version
```

### Copot

```sh
~/.local/bin/warehouse-barcode-helper uninstall
```

Perintah ini menghapus program, dan Helper tidak lagi berjalan saat Anda masuk. Berkas pengaturan tetap disimpan dan lokasinya ditampilkan.

## Ubah pengaturan

Pilih **Settings** di menu baki sistem, atau buka berkas pengaturan dengan editor teks apa pun. Perubahan berlaku setelah disimpan, tanpa menjalankan ulang Helper.

```yaml
allowed_addresses:
  - https://labels.example.com
  - http://localhost:3000
port: 17980
printer: KASSEN E4602
```

| Pengaturan | Arti |
| --- | --- |
| `allowed_addresses` | Alamat web yang boleh mencetak. Tulis hanya skema, host, dan port jika ada: `https://labels.example.com`, bukan `https://labels.example.com/app`. |
| `port` | Port yang dipakai Helper, biasanya `17980`. Aplikasi web harus memakai port yang sama, jadi ubah hanya bersama pengembang aplikasi web. |
| `printer` | Merek dan model printer yang dipakai. Kosongkan jika hanya ada satu printer ZPL yang terhubung. |

Jika berkasnya salah, pengaturan sebelumnya tetap berlaku dan baki sistem menampilkan masalahnya.

## Baca baki sistem

Klik ikon label di baki sistem desktop. Menunya berisi **Status**, **Settings** (pengaturan), dan **Quit** (keluar).

| Status | Yang perlu dilakukan |
| --- | --- |
| `checking the printer` | Tunggu beberapa detik. Helper baru saja berjalan. |
| `ready` | Tidak ada. Tetapi pastikan rol sudah terpasang: KASSEN E4602 tidak melaporkan rol yang kosong. |
| `printing` | Tidak ada. Label baru menunggu giliran. |
| `the cover of … is open` | Tutup penutup printer. |
| `… is out of paper` | Pasang Rol Label. |
| `… is paused` | Lanjutkan printer. |
| `the printer isn't answering` | Lihat [Printer tidak merespons](#printer-tidak-merespons). |
| `no USB printer is connected and switched on`, atau pesan lain tentang printer yang tidak ditemukan | Lihat [Printer tidak ditemukan](#printer-tidak-ditemukan). |
| `settings error: …` | Lihat [Pengaturan salah](#pengaturan-salah). |
| `quitting after the current job` | Tunggu. Helper ditutup setelah label yang sedang dikirim selesai. |

Status bisa terlambat sekitar 10 detik.

**Quit** menyelesaikan label yang sedang dikirim dan membuang yang masih menunggu. Setelah itu Helper tetap tertutup sampai Anda masuk lagi. Untuk menjalankannya lebih cepat:

```sh
systemctl --user start warehouse-barcode-helper
```

Beberapa desktop tidak punya baki sistem. Helper tetap bisa mencetak tanpanya.

## Atasi masalah

### Aplikasi web tidak bisa menghubungi Helper

Aplikasi web tidak bisa membedakan penyebabnya, jadi periksa secara berurutan:

1. **Helper tidak berjalan.** Lihat baki sistem, atau jalankan perintah di bawah. Jika statusnya bukan `active (running)`, jalankan Helper dengan perintah di atas.

   ```sh
   systemctl --user status warehouse-barcode-helper
   ```

2. **Browser memblokirnya.** Buka aplikasi web di tab baru dan pilih **Allow** saat ditanya. Jika browser tidak bertanya, cari izin yang diblokir di pengaturan browser untuk situs itu.
3. **Alamatnya tidak diizinkan.** Bandingkan alamat di browser dengan `allowed_addresses`. `http` dan `https` berbeda, begitu juga alamat dengan dan tanpa `www` atau port.
4. **Port-nya berbeda** dari yang dipakai aplikasi web.
5. **Pengaturan salah saat Helper dijalankan.** Semua situs ditolak sampai pengaturan diperbaiki.

### Printer tidak ditemukan

- Pastikan printer menyala dan kabel USB-nya terpasang. Helper akan menemukannya lagi tanpa dijalankan ulang.
- Jika ada beberapa printer ZPL yang terhubung, isi `printer` di pengaturan dengan nama yang ditampilkan di status.
- Jika `printer` sudah diisi, pastikan sama dengan nama printernya.

### Printer tidak merespons

Matikan lalu nyalakan lagi printernya. Jika belum berhasil, tutup program lain yang mencetak ke printer itu, misalnya QZ Tray, karena hanya satu program yang bisa memakainya.

### Pengaturan salah

Status menampilkan baris dan masalahnya. Perbaiki, lalu simpan. Kesalahan yang umum:

- Alamat web dengan jalur, atau tanpa `https://` atau `http://`.
- Alamat tanpa `- ` di depannya.
- Port yang sedang dipakai program lain. Helper tetap memakai port lama sampai port baru bisa dipakai.

### Aplikasi web menyatakan berhasil, tetapi label tidak keluar

Berhasil hanya berarti printer sudah menerima datanya. Pastikan Rol Label terpasang dan penutupnya tertutup, lalu cetak lagi label yang belum keluar. KASSEN E4602 tetap menerima label meskipun tanpa rol.

### Posisi cetak makin bergeser di setiap baris

Deteksi Media di Preset Cetak tidak sesuai dengan rolnya: kontinu, celah, atau tanda hitam. Minta administrator aplikasi web mengubahnya. Setelah mengganti jenis rol, sensor printer mungkin juga perlu dikalibrasi. Lihat buku panduan printer.

### Sebagian label mungkin tercetak dua kali atau tidak tercetak

Jika aplikasi web menyatakan sebagian label mungkin sudah tercetak, periksa label yang sudah keluar sebelum mencetak lagi. Helper tidak pernah mengirim ulang secara otomatis.

## Baca log

```sh
journalctl --user -u warehouse-barcode-helper
```

Log berisi waktu, ukuran, dan hasil setiap pencetakan, serta kesalahan yang terjadi. Isi label tidak pernah dicatat, jadi log aman dibagikan saat meminta bantuan.
