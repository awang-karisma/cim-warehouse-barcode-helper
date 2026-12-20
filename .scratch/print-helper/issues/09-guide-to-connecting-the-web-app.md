# 09: Guide to connecting the web app

**What to build:** The web app developer can replace the QZ Tray code using only this guide, without reading the Helper's source. It is a Starlight page in English and Indonesian that can be copied into the web app's docs site. The web app's repo is not changed.

**Blocked by:** 02 (Reach this PC from the hosted web app in Zen), 04 (Refuse to print when the printer isn't ready), 05 (Print one job at a time and report interruptions)

**Status:** resolved

**Spec:** `../spec.md`

- [x] The English and Indonesian pages have the same content and follow the web app docs' folder layout, frontmatter and writing style
- [x] Both requests are documented with example requests and replies taken from the running Helper
- [x] Every failure code is listed with its meaning, whether labels may have printed, and whether a retry is safe
- [x] The guide says never to resend automatically after an interrupted job or a lost connection
- [x] It explains how to tell that the Helper isn't running, and the browser behaviour found in ticket 02
- [x] It explains that success means the printer accepted the data, not that every label came out
- [x] It explains Media Tracking (continuous, gap, black mark) as a Print Preset setting and which ZPL command each one needs
- [x] It says which sidebar entries the docs site needs
- [x] Terms match both this repo's glossary and the web app's

## Comments

**2026-12-21:** The pages are in `docs/guide/`, which mirrors the web app's `docs/` folder; its `README.md` has the copy step, sidebar entry and new glossary terms. Every JSON reply in the pages was captured from the Helper with a fake printer, and the port changed to the default. `shutting_down` has no captured reply, because ticket 07 wasn't in this branch; check its row once it is. The TypeScript client passed a strict type check and ran in Node against the same Helper, but not in a browser. Gap and black mark weren't tried on the KASSEN. Both pages built without errors in a temporary copy of the web app's docs site.
