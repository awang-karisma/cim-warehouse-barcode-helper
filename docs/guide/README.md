# Guide pages for the web app's docs

These Starlight pages belong in the docs site of the Warehouse Barcode web app. `src/` mirrors that site's `docs/src/`, with each Indonesian page at the same path under `id/`.

## Copy them in

From this folder, with the path to the web app's repository:

```sh
cp -r src/. /path/to/web-app/docs/src/
```

Then add each page to the `sidebar` in the web app's `docs/astro.config.mjs`. The label comes from the page's title in each language.

| Page | Sidebar group | Entry |
| --- | --- | --- |
| `setup/connect-helper.md` | Development & deployment | `'setup/connect-helper'` |
| `setup/install-helper.md` | Administration | `'setup/install-helper'` |

## Add the terms to the glossary

The pages use terms that the web app's glossary doesn't have yet. Add them to its `GLOSSARY.md`, and to `docs/src/data/glossary/en.json` and `id.json` so that the docs explain them:

| English | Indonesian | Indonesian definition |
| --- | --- | --- |
| Helper | Helper | Program pendamping di Stasiun Cetak yang meneruskan Batch Cetak dari aplikasi web ke Printer Label tanpa mengubahnya. |
| Print Station | Stasiun Cetak | Komputer yang membuka aplikasi web dan terhubung ke satu Printer Label. |
| Label Printer | Printer Label | Printer USB di Stasiun Cetak yang mencetak label dari Rol Label. |
| Label Roll | Rol Label | Media berbentuk gulungan, dengan satu label atau lebih berdampingan. Lembar stiker A4 dan lembar audit bukan Rol Label. |
| Media Tracking | Deteksi Media | Cara Printer Label menemukan awal setiap baris label pada Rol Label: kontinu, celah, atau tanda hitam. Bagian dari Preset Cetak. |

The English definitions are in this repository's [`GLOSSARY.md`](../../GLOSSARY.md).
