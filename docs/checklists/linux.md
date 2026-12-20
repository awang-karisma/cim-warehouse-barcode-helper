# Linux checklist

Steps to check by hand, because the automated tests stop at the HTTP service. Tick a step only after seeing it work.

## Tray

### Checked without a person

Run on 2026-12-21 on the development PC (Hyprland with Quickshell), using the real tray code with a fake printer. The menu was read and clicked over D-Bus, as a tray does it, and a stand-in script replaced the text editor.

- [x] The icon appears in the panel and is legible on a dark background
- [x] The menu has exactly three items: Status, Settings and Quit. Status can't be clicked
- [x] Status shows ready, and within about 10 seconds changes to cover open, out of paper, not connected or not answering, and back to ready
- [x] A mistake in the settings file shows as a settings error within a few seconds, and goes away once fixed
- [x] Settings asks for the default text editor and starts it with the path of the settings file. A failure is logged, and no finished process is left behind
- [x] Quit during a job: the job finishes, a waiting job gets `shutting_down`, Status says it is quitting, then the Helper stops
- [x] SIGTERM and Ctrl+C (SIGINT) stop the Helper without an error
- [x] Without a tray, and without a desktop session, a job still prints and the log says once that the tray is missing
- [x] The icon registers when a tray starts later, and again when the tray restarts

### Needs a person

- [ ] Clicking the icon opens the menu, and the Status text is readable, not cut off and shows underscores (try `allowed_addresses: wrong` in the settings file)
- [ ] Clicking Settings opens the settings file in the default text editor, and saving it there applies the change
- [ ] Clicking Quit removes the icon and stops the Helper
- [ ] The icon is legible on a light panel
- [ ] During a job longer than 10 seconds, Status shows printing
- [ ] With the real Label Printer, Status shows ready, then cover open while the cover is open, then ready again
- [ ] With the real Label Printer, a long print comes out whole while the tray is running
