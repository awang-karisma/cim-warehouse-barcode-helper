# 07: Tray icon with Status, Settings and Quit

**What to build:** While the Helper runs on Linux, staff see a tray icon. Its menu shows whether the Label Printer is ready or what's wrong, opens the settings file in the default text editor, and quits the Helper.

**Blocked by:** 04 (Refuse to print when the printer isn't ready), 06 (Apply settings when the file is saved)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] Status shows ready, or the specific problem, and updates without reopening the Helper
- [ ] Updating the status never interferes with a job being printed
- [ ] A settings error is shown in the tray until it's fixed
- [ ] Settings opens the YAML file in the system's default text editor
- [ ] Quit lets a job being sent finish or reach its time limit, then stops the Helper
- [ ] With no tray available, the Helper still prints and logs that the tray is missing
- [ ] A short manual checklist for the tray is added to the repo and has been run on the development PC. Any step needing a person is left unticked and reported
