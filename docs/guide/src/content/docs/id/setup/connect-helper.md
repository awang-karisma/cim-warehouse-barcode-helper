---
title: "Hubungkan ke Helper"
description: "Ganti QZ Tray dengan Warehouse Barcode Helper: periksa printer, kirim batch cetak, dan tangani setiap kegagalan dengan aman."
---

Warehouse Barcode Helper adalah program kecil di setiap Stasiun Cetak, yaitu komputer yang terhubung ke Printer Label. Aplikasi web mengirim ZPL yang sudah jadi, lalu Helper meneruskannya ke printer tanpa diubah dan tanpa jendela cetak. Halaman ini ditujukan untuk pengembang aplikasi web.

Helper hanya untuk Rol Label. Lembar stiker A4 dan lembar audit tetap dicetak lewat jendela cetak browser.

## Sebelum mulai

- Helper berjalan di `http://127.0.0.1:17980`. Hanya program di komputer yang sama yang bisa menghubunginya. Port dapat diganti di berkas pengaturan Helper, dan aplikasi web harus memakai port yang sama.
- Alamat aplikasi web harus terdaftar di `allowed_addresses` dalam berkas tersebut. Skema, host, dan port harus sama persis, jadi daftarkan alamat produksi, pengembangan, dan lokal satu per satu:

```yaml
allowed_addresses:
  - https://labels.example.com
  - http://localhost:3000
port: 17980
```

Perubahan langsung berlaku setelah disimpan.

## Yang perlu diganti

| Saat ini | Dengan Helper |
| --- | --- |
| `src/lib/qz-tray.ts` | Ganti dengan [klien di bawah](#tambahkan-klien). Tidak ada langkah menyambung atau memutus koneksi. |
| `src/lib/barcode-print-client.ts` | Pakai kode kegagalan, bukan menebak masalah dari teks kesalahan. |
| Daftar printer di `PrintPreview.tsx` | Hapus, beserta pilihan `warehouse-barcode-qz-printer` yang tersimpan. Helper mencari printernya sendiri, dan namanya ada di status. |
| `printerName` di `generateZpl` | Hapus isian ini dan pemeriksaannya. Helper tidak memerlukan nama printer. |
| Teks `barcode.qzTray…` | Ganti dengan pesan untuk kode dari Helper. |
| Tombol cetak langsung | Tampilkan hanya jika kertas pada preset adalah `Roll`. |

Tetap gunakan `generateZpl`. Kirim seluruh hasilnya untuk satu Batch Cetak dalam satu permintaan.

## Periksa status

Minta status saat staf membuka cetak langsung, dan sekali lagi tepat sebelum mencetak.

```http
GET /v1/status HTTP/1.1
Host: 127.0.0.1:17980
Origin: https://labels.example.com
```

Browser menambahkan `Origin` secara otomatis. Jika printer siap, balasannya:

```json
{"version":"0.1.0","printer":"KASSEN E4602","ready":true,"busy":false}
```

Saat sebuah batch sedang dicetak:

```json
{"version":"0.1.0","printer":"KASSEN E4602","ready":true,"busy":true}
```

Saat penutup printer terbuka:

```json wrap
{"version":"0.1.0","printer":"KASSEN E4602","ready":false,"busy":false,"error":{"code":"cover_open","message":"the cover of KASSEN E4602 is open","mayHaveSent":false}}
```

Saat printer tidak ditemukan:

```json wrap
{"version":"0.1.0","printer":null,"ready":false,"busy":false,"error":{"code":"printer_not_found","message":"no USB printer is connected and switched on","mayHaveSent":false}}
```

| Isian | Arti |
| --- | --- |
| `version` | Versi Helper. |
| `printer` | Merek dan model printer, atau `null` jika tidak ditemukan. |
| `ready` | `true` jika batch bisa dikirim sekarang. |
| `busy` | `true` jika ada batch yang sedang dicetak atau menunggu. Batch baru akan menunggu giliran, jadi tetap boleh dikirim. |
| `error` | Alasan printer belum siap. Tidak disertakan jika `ready` bernilai `true`. |

Status HTTP tetap 200 meskipun printer belum siap, jadi periksa `ready`. Selama sibuk, Helper menjawab siap tanpa bertanya ke printer, sehingga masalah seperti penutup terbuka baru ketahuan kemudian. Jika printer tidak menjawab, balasan datang setelah sekitar 2 detik.

## Cetak satu batch

Kirim bahasa printer dan ZPL sebagai JSON. Bahasa yang didukung hanya `zpl`.

```http
POST /v1/print HTTP/1.1
Host: 127.0.0.1:17980
Origin: https://labels.example.com
Content-Type: application/json

{"language":"zpl","data":"^XA^MNN^FO20,20^A0N,30,30^FDHelper 000123^FS^XZ"}
```

Balasan datang setelah printer menerima semua data:

```json
{"printer":"KASSEN E4602"}
```

Jika gagal, status HTTP-nya berupa kesalahan dan isinya seperti ini:

```json wrap
{"error":{"code":"interrupted","message":"KASSEN E4602 stopped accepting data, so some labels may have printed: it accepted nothing for 1m0s","mayHaveSent":true}}
```

- **Jangan pasang batas waktu yang pendek.** Batch dicetak satu per satu, jadi batch Anda mungkin menunggu tab lain. Setelah itu, printer bisa memerlukan hingga 60 detik untuk menerima setiap potongan data.
- **Jaga setiap permintaan di bawah 10 MiB** (10.485.760 byte JSON).
- **Untuk karakter di luar huruf Latin dasar,** misalnya `é`, tambahkan `^CI28` setelah `^XA`. Helper mengirim teks sebagai UTF-8, dan [`^CI28`](https://docs.zebra.com/us/en/printers/software/zpl-pg/c-zpl-zpl-commands/r-zpl-ci.html) membuat printer membacanya dengan benar. Saat ini `generateZpl` belum menambahkannya.

:::caution[Berhasil bukan berarti label sudah keluar]
Artinya hanya printer sudah menerima datanya. KASSEN E4602 melaporkan penutup yang terbuka, tetapi tidak melaporkan Rol Label yang kosong: tanpa rol pun printer ini tetap menjawab siap dan menerima batch. Setiap selesai mencetak, minta staf memastikan semua label sudah keluar.
:::

## Kode kegagalan

Tentukan pesan berdasarkan `code`. Kodenya tidak berubah, tetapi kalimat di `message` bisa berubah. Isinya berbahasa Inggris dan ditujukan untuk log, bukan untuk staf.

| Kode | HTTP | Arti | Label mungkin sudah tercetak? | Aman dicoba lagi? |
| --- | --- | --- | --- | --- |
| `printer_not_found` | 503 | Tidak ada printer ZPL yang terhubung, ada beberapa sekaligus, atau printer di pengaturan tidak terhubung. Rinciannya ada di `message`. | Tidak | Ya, setelah printer terhubung atau dipilih di pengaturan |
| `cover_open` | 503 | Penutup printer terbuka. | Tidak | Ya, setelah ditutup |
| `out_of_paper` | 503 | Label di printer habis. KASSEN tidak melaporkan ini. | Tidak | Ya, setelah rol dipasang |
| `paused` | 503 | Printer sedang dijeda. KASSEN belum pernah terlihat melaporkan ini. | Tidak | Ya, setelah dilanjutkan |
| `printer_not_answering` | 503 | Printer tidak bisa dibuka, atau balasan statusnya tidak ada atau tidak terbaca. | Tidak | Ya, setelah printer diperiksa |
| `shutting_down` | 503 | Helper ditutup saat batch masih menunggu. | Tidak | Ya, setelah Helper dijalankan |
| `interrupted` | 502 | Printer terputus atau berhenti menerima data di tengah jalan. | **Ya** | **Tidak**, periksa labelnya dulu |
| `invalid_request` | 400 atau 404 | JSON salah, `language` atau `data` kosong, atau jalurnya tidak ada (404). | Tidak | Hanya setelah aplikasi web diperbaiki |
| `unsupported_language` | 400 | `language` bukan `zpl`. | Tidak | Hanya setelah aplikasi web diperbaiki |
| `request_too_large` | 413 | Permintaan lebih dari 10 MiB. | Tidak | Ya, dengan batch yang lebih kecil |
| `address_not_allowed` | 403 | Alamat web tidak ada di pengaturan, atau berkas pengaturan salah sejak Helper dijalankan. | Tidak | Ya, setelah pengaturan diperbaiki |

Browser menyembunyikan `address_not_allowed` dari halaman, yang hanya melihat [kesalahan jaringan](#jika-helper-tidak-bisa-dihubungi). Jika menerima kode yang tidak dikenal, ikuti nilai `mayHaveSent`.

## Jangan kirim ulang otomatis

:::danger[Pengiriman ulang otomatis bisa menghasilkan label ganda]
Setelah `interrupted`, atau jika koneksi terputus saat permintaan cetak berlangsung, jangan pernah mengirim ulang batch secara otomatis. Sebagian atau semua labelnya mungkin sudah tercetak.
:::

Arti kesalahan jaringan berbeda untuk setiap permintaan:

- **Permintaan status:** tidak ada yang dikirim untuk dicetak, jadi selalu aman diulang.
- **Permintaan cetak:** hasilnya tidak bisa dipastikan. Mungkin Helper tidak pernah menerima batch itu, atau mungkin semuanya sudah tercetak sebelum balasannya hilang. Perlakukan seperti `interrupted`.

Dalam kedua kasus itu, minta staf memeriksa label yang sudah keluar. Setelah itu, mereka bisa mengatur **Lembar pertama** dan **Lembar terakhir** untuk [mencetak yang belum keluar saja](../../labels/printing/).

Jika `mayHaveSent` bernilai `false`, tidak ada yang tercetak, jadi tombol **Coba lagi** boleh ditampilkan. Helper sendiri tidak pernah mencoba ulang.

Membatalkan permintaan atau menutup tab belum tentu membatalkan batch. Batch yang masih menunggu akan dibuang, tetapi batch yang sudah mulai akan terus dicetak. Nonaktifkan tombol cetak sampai balasan diterima.

## Jika Helper tidak bisa dihubungi

Jika `fetch` gagal pada permintaan status, halaman hanya mendapat kesalahan jaringan umum, misalnya `TypeError: NetworkError when attempting to fetch resource.` Penyebabnya bisa salah satu dari ini:

- Helper tidak berjalan, atau memakai port lain.
- Izin di browser diblokir.
- Alamat web tidak terdaftar di pengaturan Helper.
- Berkas pengaturan salah saat Helper dijalankan. Semua alamat ditolak sampai berkas itu diperbaiki.

Halaman tidak bisa membedakannya. Jadi, sebutkan dua penyebab pertama di pesan, dan arahkan staf ke administrator jika belum berhasil. Contohnya: "Helper tidak bisa dihubungi. Pastikan Helper berjalan dan browser mengizinkan situs ini mengakses aplikasi di perangkat ini."

### Permintaan izin dari browser

Pada permintaan pertama, browser mungkin bertanya apakah aplikasi web boleh menghubungi program di komputer ini. Di Zen, teksnya: "*(alamat web)* wants to access other apps and services on this device".

| Pilihan | Yang terjadi |
| --- | --- |
| Izinkan dan ingat | Seterusnya berfungsi, termasuk setelah browser dijalankan ulang. |
| Izinkan tanpa diingat | Berfungsi di tab ini. Tab baru akan bertanya lagi. |
| Blokir | Tidak ada yang sampai ke Helper, dan halaman mendapat kesalahan jaringan. |

Kirim permintaan status pertama setelah staf mengeklik sesuatu, misalnya saat membuka cetak langsung. Sebelumnya, beri tahu staf untuk memilih **Allow** dan mencentang kotak agar pilihannya diingat. Jangan pasang batas waktu yang pendek pada permintaan ini, karena staf mungkin masih membaca pertanyaannya. Jika staf telanjur memblokir, minta mereka membuka tab baru, atau memeriksa izin situs di browser jika pertanyaannya tidak muncul lagi.

Ini hanya diuji dengan Zen 1.27.1b (Firefox 162) di Linux. Browser lain mungkin berbeda.

### Cari penyebabnya

Di Stasiun Cetak, kirim permintaan status dari terminal dengan alamat aplikasi web:

```sh
curl -i -H "Origin: https://labels.example.com" http://127.0.0.1:17980/v1/status
```

Jika koneksi ditolak, Helper tidak berjalan di port tersebut. Jika alamatnya tidak terdaftar, alasannya bisa dibaca di sini:

```json wrap
{"error":{"code":"address_not_allowed","message":"the web address \"https://other.example.com\" isn't listed in the settings","mayHaveSent":false}}
```

Jika cara ini berhasil tetapi halaman tetap gagal, periksa izin di browser.

## Tambahkan klien

Simpan kode ini sebagai `src/lib/print-helper.ts`. Pesannya disertakan agar kode ini lengkap; Anda bisa memindahkannya ke `src/i18n/`.

```ts title="src/lib/print-helper.ts"
// The port must match the one in the Helper's settings file.
const HELPER_URL = 'http://127.0.0.1:17980';

interface Failure {
  code: string;
  message: string; // English, for logs only
  mayHaveSent: boolean;
}

export interface HelperStatus {
  version: string;
  printer: string | null;
  ready: boolean;
  busy: boolean;
  error?: Failure; // only when ready is false
}

export type PrintResult =
  | { ok: true; printer: string }
  | { ok: false; code: string; mayHaveSent: boolean };

/** Returns undefined if the Helper can't be reached. */
export async function getHelperStatus(): Promise<HelperStatus | undefined> {
  try {
    const response = await fetch(`${HELPER_URL}/v1/status`);
    return response.ok ? ((await response.json()) as HelperStatus) : undefined;
  } catch {
    return undefined;
  }
}

/** Sends one Print Batch. Never call it again by itself after a failure. */
export async function printZpl(zpl: string): Promise<PrintResult> {
  try {
    // No timeout: the request may wait for others, and printers can be slow.
    const response = await fetch(`${HELPER_URL}/v1/print`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ language: 'zpl', data: zpl }),
    });
    if (response.ok) {
      const { printer } = (await response.json()) as { printer: string };
      return { ok: true, printer };
    }
    const { error } = (await response.json()) as { error: Failure };
    console.warn('Helper:', error.code, error.message);
    return { ok: false, code: error.code, mayHaveSent: error.mayHaveSent };
  } catch {
    // The reply never arrived, so nobody knows whether labels printed.
    return { ok: false, code: 'connection_lost', mayHaveSent: true };
  }
}

type Locale = 'en' | 'id';
type Message = Record<Locale, string>;

// For getHelperStatus() returning undefined. Nothing was sent.
export const HELPER_UNREACHABLE: Message = {
  en: "Can't reach the Helper. Check that it is running and that the browser allows this site to access apps on this device.",
  id: 'Helper tidak bisa dihubungi. Pastikan Helper berjalan dan browser mengizinkan situs ini mengakses aplikasi di perangkat ini.',
};

// For failures with a code that isn't listed below.
const NOT_SENT: Message = {
  en: 'Nothing was printed. Try again, or ask an administrator for help.',
  id: 'Tidak ada yang dicetak. Coba lagi, atau minta bantuan administrator.',
};
const MAY_HAVE_PRINTED: Message = {
  en: 'Some labels may have printed. Check the printer, then print only the missing sheets.',
  id: 'Sebagian label mungkin sudah tercetak. Periksa printer, lalu cetak lembar yang belum keluar saja.',
};

const MESSAGES = new Map<string, Message>([
  ['printer_not_found', {
    en: 'No label printer found. Check that it is switched on and plugged in.',
    id: 'Printer label tidak ditemukan. Pastikan printer menyala dan kabelnya terpasang.',
  }],
  ['cover_open', {
    en: 'The printer cover is open. Close it, then try again.',
    id: 'Penutup printer terbuka. Tutup, lalu coba lagi.',
  }],
  ['out_of_paper', {
    en: 'The printer has no label roll. Load one, then try again.',
    id: 'Rol label di printer habis. Pasang rol baru, lalu coba lagi.',
  }],
  ['paused', {
    en: 'The printer is paused. Resume it, then try again.',
    id: 'Printer sedang dijeda. Lanjutkan printer, lalu coba lagi.',
  }],
  ['printer_not_answering', {
    en: "The printer isn't answering. Switch it off and on, then try again.",
    id: 'Printer tidak merespons. Matikan lalu nyalakan lagi, kemudian coba lagi.',
  }],
  ['shutting_down', {
    en: 'The Helper was closed before printing. Start it, then try again.',
    id: 'Helper ditutup sebelum sempat mencetak. Jalankan Helper, lalu coba lagi.',
  }],
  ['interrupted', MAY_HAVE_PRINTED],
  ['connection_lost', MAY_HAVE_PRINTED],
]);

export function helperMessage(failure: { code: string; mayHaveSent: boolean }, locale: Locale): string {
  const message = MESSAGES.get(failure.code) ?? (failure.mayHaveSent ? MAY_HAVE_PRINTED : NOT_SENT);
  return message[locale];
}
```

Panggil dari tombol cetak. Tampilkan **Coba lagi** hanya jika `canRetry` bernilai `true`:

```ts title="src/lib/print-batch.ts"
import { getHelperStatus, helperMessage, HELPER_UNREACHABLE, printZpl } from './print-helper';

export async function printBatch(zpl: string, locale: 'en' | 'id'): Promise<{ text: string; canRetry: boolean }> {
  const status = await getHelperStatus();
  if (!status) return { text: HELPER_UNREACHABLE[locale], canRetry: true };
  if (status.error) return { text: helperMessage(status.error, locale), canRetry: true };

  const result = await printZpl(zpl);
  if (!result.ok) return { text: helperMessage(result, locale), canRetry: !result.mayHaveSent };

  const sent = {
    en: `Sent to ${result.printer}. Check that every label came out.`,
    id: `Sudah dikirim ke ${result.printer}. Pastikan semua label keluar.`,
  };
  return { text: sent[locale], canRetry: false };
}
```

## Atur Deteksi Media

Deteksi Media (Media Tracking) adalah cara printer menemukan awal setiap baris label. Jika tidak sesuai dengan Rol Label, posisi cetak makin bergeser di setiap baris. Pengaturan ini bergantung pada rolnya, jadi simpan di Preset Cetak:

| Deteksi Media | Rol Label | ZPL | Nilai di kode |
| --- | --- | --- | --- |
| Kontinu | Tanpa celah atau tanda. Printer maju tepat setinggi baris yang diatur dengan `^LL`. | `^MNN` | `continuous` |
| Celah | Ada celah atau takik di antara baris. | `^MNY` (`^MNW` sama saja) | `web` |
| Tanda hitam | Ada tanda hitam tercetak di rol untuk setiap baris. | `^MNM` | `mark` |

Perintah ini berasal dari [referensi `^MN`](https://docs.zebra.com/us/en/printers/software/zpl-pg/c-zpl-zpl-commands/r-zpl-mn.html) Zebra. Celah dan tanda hitam belum diuji di KASSEN E4602, jadi cetak beberapa baris dan pastikan posisinya tidak bergeser.

`generateZpl` sudah menulis perintah yang tepat untuk setiap nilai, tetapi `PrintPreview.tsx` selalu mengirim `continuous` jika kertasnya `Roll`. Untuk memperbaikinya:

1. Tambahkan isian Deteksi Media ke Preset Cetak, beserta [migrasi database](../migrations/). Gunakan `continuous` untuk preset yang sudah ada, agar hasil cetaknya tetap seperti sekarang.
2. Tampilkan pilihannya di **Desainer Label** untuk Rol Label.
3. Kirim nilai dari preset ke `buildBarcodePrintRequest`, menggantikan nilai tetap tadi.
4. Minta staf memeriksa pengaturan ini pada preset untuk rol dengan celah atau tanda.

Setelah mengganti jenis rol, sensor printer mungkin perlu dikalibrasi. Lihat buku panduan printer.
