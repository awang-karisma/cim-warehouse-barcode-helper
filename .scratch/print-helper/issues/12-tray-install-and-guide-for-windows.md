# 12: Tray, install and guide for Windows

**What to build:** An operations admin sets up a Windows Print Station the same way as a Linux one: copy one file, run the install command, and use the same tray menu. The install guide covers both systems. The final checks need a Windows PC.

**Blocked by:** 07 (Tray icon with Status, Settings and Quit), 08 (Install, start at login and uninstall), 10 (Guide to installing and fixing the Helper), 11 (Print from Windows)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] The tray menu works on Windows with the same three items, and Settings opens the default text editor
- [ ] Install, update, uninstall, starting at login and the single-copy check behave as on Linux, without administrator rights
- [ ] No console window stays open while the Helper runs
- [ ] Any driver step found in ticket 11 is in the guide
- [ ] The guide covers Windows in English and Indonesian, including any security warning Windows shows for the downloaded file
- [ ] The manual checklist has a Windows version and has been run. Any step nobody could run is left unticked and reported
