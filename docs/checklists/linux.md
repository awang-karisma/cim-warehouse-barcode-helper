# Linux checklist

Steps to check by hand on a Print Station, because the automated tests only cover the HTTP service. Tick a step only after seeing it work.

## Install

Build the one file to copy, and run the commands as the user who prints, in a terminal on the desktop:

```sh
CGO_ENABLED=0 go build -o bin/warehouse-barcode-helper ./cmd/warehouse-barcode-helper
```

Without the printer:

- [ ] `sudo bin/warehouse-barcode-helper install` refuses and changes nothing.
- [ ] `bin/warehouse-barcode-helper install` finishes without asking for a password and prints where the program, settings and log are.
- [ ] `systemctl --user status warehouse-barcode-helper` says `active (running)` and `enabled`.
- [ ] The settings file it printed exists and has comments.
- [ ] `journalctl --user -u warehouse-barcode-helper` shows the address the Helper listens on.
- [ ] `~/.local/bin/warehouse-barcode-helper` exits with "another Helper is already running", and the first stays `active` with the same Main PID.
- [ ] Change a comment in the settings file, then run `bin/warehouse-barcode-helper install` again. The Main PID is new and the change is still there.
- [ ] `~/.local/bin/warehouse-barcode-helper install`, run from the installed file itself, also works.
- [ ] Log out and in, or restart the computer. `systemctl --user status warehouse-barcode-helper` says `active (running)` without starting it.
- [ ] `~/.local/bin/warehouse-barcode-helper uninstall` prints where the settings file is kept. The program is gone, the settings file is still there, and the service isn't found.
- [ ] After another login, the Helper isn't running. Install it again to go on.

With the printer:

- [ ] After a login, with nothing started by hand, a label sent from the web app prints.
- [ ] While several labels print, run `install`. It waits, all labels come out once, and the new Helper starts.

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
