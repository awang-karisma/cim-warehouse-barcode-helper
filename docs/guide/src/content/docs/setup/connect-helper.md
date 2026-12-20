---
title: "Connect to the Helper"
description: "Replace QZ Tray with the Warehouse Barcode Helper: check the printer, send a print batch and handle every failure safely."
---

The Warehouse Barcode Helper is a small program on each Print Station, the computer with the Label Printer plugged in. The web app sends it finished ZPL, and the Helper passes it to the printer unchanged, without a print dialog. This page is for the web app developer.

It is for Label Rolls only. A4 sticker sheets and audit sheets still use the browser's print window.

## Before you start

- The Helper listens on `http://127.0.0.1:17980`. Only programs on the same computer can reach it. The port can be changed in the Helper's settings file, and the web app must use the same one.
- The web app's address must be listed under `allowed_addresses` in that file. The scheme, host and port must all match, so list the production, development and local addresses separately:

```yaml
allowed_addresses:
  - https://labels.example.com
  - http://localhost:3000
port: 17980
```

Saved changes apply right away.

## What to replace

| Today | With the Helper |
| --- | --- |
| `src/lib/qz-tray.ts` | Replace it with [the client below](#add-the-client). There is no connect or disconnect step. |
| `src/lib/barcode-print-client.ts` | Use the failure codes instead of guessing the problem from the error text. |
| Printer list in `PrintPreview.tsx` | Remove it, with the saved `warehouse-barcode-qz-printer` choice. The Helper finds the printer, and the status gives its name. |
| `printerName` in `generateZpl` | Remove the field and its check. The Helper doesn't need a printer name. |
| `barcode.qzTray…` texts | Replace them with messages for the Helper's codes. |
| Direct print button | Show it only when the preset's paper is `Roll`. |

Keep `generateZpl`. Send everything it returns for one Print Batch in one request.

## Check the status

Ask for the status when staff open direct printing, and again just before each print.

```http
GET /v1/status HTTP/1.1
Host: 127.0.0.1:17980
Origin: https://labels.example.com
```

The browser adds `Origin` by itself. When the printer is ready, the reply is:

```json
{"version":"0.1.0","printer":"KASSEN E4602","ready":true,"busy":false}
```

While a batch is printing:

```json
{"version":"0.1.0","printer":"KASSEN E4602","ready":true,"busy":true}
```

When the cover is open:

```json wrap
{"version":"0.1.0","printer":"KASSEN E4602","ready":false,"busy":false,"error":{"code":"cover_open","message":"the cover of KASSEN E4602 is open","mayHaveSent":false}}
```

When no printer is found:

```json wrap
{"version":"0.1.0","printer":null,"ready":false,"busy":false,"error":{"code":"printer_not_found","message":"no USB printer is connected and switched on","mayHaveSent":false}}
```

| Field | Meaning |
| --- | --- |
| `version` | Version of the Helper. |
| `printer` | Manufacturer and model, or `null` if no printer was found. |
| `ready` | `true` if you can send a batch now. |
| `busy` | `true` if a batch is printing or waiting. A new one waits its turn, so you can still send it. |
| `error` | Why the printer isn't ready. Left out when `ready` is `true`. |

The HTTP status is 200 even when the printer isn't ready, so check `ready`. While the Helper is busy it says ready without asking the printer, so a problem such as an open cover only shows up later. If the printer doesn't answer, the reply takes about 2 seconds.

## Print a batch

Send the printer language and the ZPL as JSON. The only supported language is `zpl`.

```http
POST /v1/print HTTP/1.1
Host: 127.0.0.1:17980
Origin: https://labels.example.com
Content-Type: application/json

{"language":"zpl","data":"^XA^MNN^FO20,20^A0N,30,30^FDHelper 000123^FS^XZ"}
```

The reply comes once the printer has accepted all the data:

```json
{"printer":"KASSEN E4602"}
```

A failure has an HTTP error status and this body:

```json wrap
{"error":{"code":"interrupted","message":"KASSEN E4602 stopped accepting data, so some labels may have printed: it accepted nothing for 1m0s","mayHaveSent":true}}
```

- **Don't set a short timeout.** Batches print one at a time, so yours may wait for another tab. The printer may then take up to 60 seconds to accept each piece of data.
- **Keep each request under 10 MiB** (10,485,760 bytes of JSON).
- **For characters outside plain English,** such as `é`, put `^CI28` after `^XA`. The Helper sends the text as UTF-8, and [`^CI28`](https://docs.zebra.com/us/en/printers/software/zpl-pg/c-zpl-zpl-commands/r-zpl-ci.html) tells the printer to read it that way. `generateZpl` doesn't add it today.

:::caution[Success doesn't mean the labels came out]
It only means the printer accepted the data. The KASSEN E4602 reports an open cover but not a missing Label Roll: without a roll it still says ready and accepts the batch. After each print, ask staff to check that every label came out.
:::

## Failure codes

Choose what to show by `code`. The codes don't change, but the wording of `message` can. It is in English and meant for logs, not for staff.

| Code | HTTP | Meaning | Labels may have printed? | Safe to retry? |
| --- | --- | --- | --- | --- |
| `printer_not_found` | 503 | No ZPL printer is connected, several are, or the one named in the settings isn't. `message` says which. | No | Yes, once the printer is connected or chosen in the settings |
| `cover_open` | 503 | The printer's cover is open. | No | Yes, after closing it |
| `out_of_paper` | 503 | The printer has no labels left. The KASSEN doesn't report this. | No | Yes, after loading a roll |
| `paused` | 503 | The printer is paused. The KASSEN wasn't seen to report this. | No | Yes, after resuming it |
| `printer_not_answering` | 503 | The printer can't be opened, or its status reply is missing or unreadable. | No | Yes, after checking the printer |
| `shutting_down` | 503 | The Helper was closed while the batch was waiting. | No | Yes, after starting the Helper |
| `interrupted` | 502 | The printer was disconnected or stopped accepting data partway. | **Yes** | **No**, check the labels first |
| `invalid_request` | 400 or 404 | The JSON is wrong, `language` or `data` is empty, or the path doesn't exist (404). | No | Only after fixing the web app |
| `unsupported_language` | 400 | `language` isn't `zpl`. | No | Only after fixing the web app |
| `request_too_large` | 413 | The request is over 10 MiB. | No | Yes, with a smaller batch |
| `address_not_allowed` | 403 | The web address isn't in the settings, or the settings file has had an error since the Helper started. | No | Yes, after fixing the settings |

The browser hides `address_not_allowed` from the page, which only sees a [network error](#when-the-helper-cant-be-reached). If you get a code you don't know, go by `mayHaveSent`.

## Never resend automatically

:::danger[Automatic retries can print duplicate labels]
After `interrupted`, or if the connection is lost during a print request, never send the batch again by itself. Some or all of its labels may have printed.
:::

A network error means something different for each request:

- **Status request:** nothing was sent to print, so asking again is always safe.
- **Print request:** you can't tell. The Helper may never have received the batch, or it may have printed it all before the reply got lost. Treat it like `interrupted`.

In both cases, ask staff to check the labels that came out. They can then set **First sheet** and **Last sheet** to [print only the missing ones](../../labels/printing/).

When `mayHaveSent` is `false`, nothing was printed, so you can offer a **Try again** button. The Helper itself never retries.

Aborting the request or closing the tab doesn't reliably cancel a batch. It is dropped if it was still waiting, but a batch that has started keeps printing. Disable the print button until the reply arrives.

## When the Helper can't be reached

If `fetch` fails on a status request, the page only gets a general network error, such as `TypeError: NetworkError when attempting to fetch resource.` The cause can be any of these:

- The Helper isn't running, or it uses another port.
- The browser's permission was blocked.
- The web address isn't listed in the Helper's settings.
- The settings file had an error when the Helper started. Every address is refused until it is fixed.

The page can't tell them apart, so cover the first two in the message and send staff to an administrator if that doesn't help. For example: "Can't reach the Helper. Check that it is running and that the browser allows this site to access apps on this device."

### The browser's permission prompt

At the first request, the browser may ask whether the web app can reach programs on this computer. Zen asks: "*(web address)* wants to access other apps and services on this device".

| Choice | What happens |
| --- | --- |
| Allow, and remember | Works from then on, even after restarting the browser. |
| Allow, don't remember | Works in this tab. A new tab asks again. |
| Block | Nothing reaches the Helper, and the page gets a network error. |

Make the first status request after a click, such as opening direct printing. Tell staff beforehand to choose **Allow** and tick the box to remember it. Don't put a short timeout on this request, because staff may still be reading the prompt. If they chose Block, ask them to open a new tab, or to check the browser's permissions for the site if it doesn't ask again.

This was tested only with Zen 1.27.1b (Firefox 162) on Linux. Other browsers may behave differently.

### Find the cause

On the Print Station, send the status request from a terminal with the web app's address:

```sh
curl -i -H "Origin: https://labels.example.com" http://127.0.0.1:17980/v1/status
```

If the connection is refused, the Helper isn't running on that port. If the address isn't listed, you can read the reason here:

```json wrap
{"error":{"code":"address_not_allowed","message":"the web address \"https://other.example.com\" isn't listed in the settings","mayHaveSent":false}}
```

If this works but the page still fails, check the browser's permission.

## Add the client

Save this as `src/lib/print-helper.ts`. The messages are included to make it complete; you can move them to `src/i18n/`.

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

Use it from the print button. Show **Try again** only when `canRetry` is `true`:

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

## Set Media Tracking

Media Tracking is how the printer finds where each row of labels starts. If it doesn't match the Label Roll, labels drift further with every row. It depends on the roll, so save it in the Print Preset:

| Media Tracking | Label Roll | ZPL | Value in the code |
| --- | --- | --- | --- |
| Continuous | No gaps or marks. The printer feeds exactly the row height set with `^LL`. | `^MNN` | `continuous` |
| Gap | A gap or notch between rows. | `^MNY` (`^MNW` does the same) | `web` |
| Black mark | A black mark printed on the roll for each row. | `^MNM` | `mark` |

The commands come from Zebra's [`^MN` reference](https://docs.zebra.com/us/en/printers/software/zpl-pg/c-zpl-zpl-commands/r-zpl-mn.html). Gap and black mark haven't been tested on the KASSEN E4602, so print several rows and check that they don't drift.

`generateZpl` already writes the right command for each value, but `PrintPreview.tsx` always passes `continuous` when the paper is `Roll`. To fix this:

1. Add a Media Tracking field to the Print Preset, with a [database migration](../migrations/). Use `continuous` for existing presets, so they print as they do now.
2. Show the choice in **Label Designer** for Label Rolls.
3. Pass the preset's value to `buildBarcodePrintRequest` instead of the fixed one.
4. Ask staff to check the setting on presets for rolls with gaps or marks.

After changing to a different type of roll, the printer may need its sensor calibrated. Check the printer's manual.
