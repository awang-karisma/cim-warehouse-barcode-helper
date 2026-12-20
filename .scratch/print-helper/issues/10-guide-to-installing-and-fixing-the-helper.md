# 10: Guide to installing and fixing the Helper

**What to build:** An operations admin can set up a Linux Print Station, change its settings and solve common problems using this guide. It is a Starlight page in English and Indonesian, in the same format as the guide in ticket 09.

**Blocked by:** 02 (Reach this PC from the hosted web app in Zen), 07 (Tray icon with Status, Settings and Quit), 08 (Install, start at login and uninstall)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [x] The pages cover installing, updating, uninstalling, and every setting with an example
- [x] They explain the tray menu and each status it can show
- [x] Troubleshooting covers: Helper not running, printer not found, printer not ready, address not allowed, settings error, browser permission prompt, and labels drifting because of the wrong Media Tracking
- [x] They say where to find the log and that it contains no label contents
- [x] The English and Indonesian pages have the same content
- [ ] Every command in the guide has been run as written

## Comments

**2026-12-21:** The pages are `docs/guide/src/content/docs/setup/install-helper.md` and its Indonesian version under `id/`. The commands haven't been run as written, because that installs the Helper on the development PC. Do it together with the steps in `docs/checklists/linux.md`.
