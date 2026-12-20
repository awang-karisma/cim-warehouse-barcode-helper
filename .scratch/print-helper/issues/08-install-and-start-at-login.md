# 08: Install, start at login and uninstall

**What to build:** An operations admin copies one file to a Linux Print Station and runs its install command. The Helper starts right away and at every login. Running the command from a newer file updates it, and an uninstall command removes it.

**Blocked by:** 06 (Apply settings when the file is saved)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [x] Install needs no administrator rights and copies the program into the user's own folders
- [x] Install sets up starting at login, creates the settings file if missing, and starts the Helper
- [x] Reinstalling replaces the running version and keeps the settings
- [x] Uninstall stops the Helper, removes the program and starting at login, keeps the settings file and says where it is
- [x] Starting a second copy exits with a clear message and leaves the first running
- [ ] Starting at login works in a desktop session where the tray and the printer are available to the user, including Hyprland on the development PC
- [ ] Install steps are added to the manual checklist and have been run. Any step needing a new login is left unticked and reported

## Comments

**2026-12-21:** The ticked criteria were checked with the built program, a fake printer and a separate systemd user manager in a sandbox with its own home folder, not with a real install. That included updating during a job, a crash, a Helper started from a terminal, and starting and stopping with `graphical-session.target`.

Nothing has been installed on the development PC yet, so every step in `docs/checklists/linux.md` is still open, including the new login.

- **Starting at login:** a systemd user service wanted by `graphical-session.target`. On the development PC, Hyprland is started through UWSM, which reaches that target, and udiskie's tray icon already starts this way. A Hyprland session started without UWSM may not reach it; install says so if the target isn't active. For other desktops that don't use the target, an autostart entry starts the same service, so a double start does nothing.
- **Log:** `journalctl --user -u warehouse-barcode-helper`.
- **Second copy:** one Helper per user, whatever its settings file or port, because they would share one printer. The kernel releases the lock when the process ends.
- **Stopping:** update and uninstall wait up to 10 minutes for the running Helper to finish.
