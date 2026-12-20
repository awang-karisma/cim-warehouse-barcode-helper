# 08: Install, start at login and uninstall

**What to build:** An operations admin copies one file to a Linux Print Station and runs its install command. The Helper starts right away and at every login. Running the command from a newer file updates it, and an uninstall command removes it.

**Blocked by:** 06 (Apply settings when the file is saved)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] Install needs no administrator rights and copies the program into the user's own folders
- [ ] Install sets up starting at login, creates the settings file if missing, and starts the Helper
- [ ] Reinstalling replaces the running version and keeps the settings
- [ ] Uninstall stops the Helper, removes the program and starting at login, keeps the settings file and says where it is
- [ ] Starting a second copy exits with a clear message and leaves the first running
- [ ] Starting at login works in a desktop session where the tray and the printer are available to the user, including Hyprland on the development PC
- [ ] Install steps are added to the manual checklist and have been run. Any step needing a new login is left unticked and reported
