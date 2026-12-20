# 07: Tray icon with Status, Settings and Quit

**What to build:** While the Helper runs on Linux, staff see a tray icon. Its menu shows whether the Label Printer is ready or what's wrong, opens the settings file in the default text editor, and quits the Helper.

**Blocked by:** 04 (Refuse to print when the printer isn't ready), 06 (Apply settings when the file is saved)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [x] Status shows ready, or the specific problem, and updates without reopening the Helper
- [x] Updating the status never interferes with a job being printed
- [x] A settings error is shown in the tray until it's fixed
- [ ] Settings opens the YAML file in the system's default text editor
- [x] Quit lets a job being sent finish or reach its time limit, then stops the Helper
- [x] With no tray available, the Helper still prints and logs that the tray is missing
- [x] A short manual checklist for the tray is added to the repo and has been run on the development PC. Any step needing a person is left unticked and reported

## Comments

**2026-12-21:** Tested with a fake printer only. Opening the settings was tested with a stand-in script, so that criterion stays open. The steps left for a person are under "Needs a person" in `docs/checklists/linux.md`.

- Quitting drops the jobs still waiting with the new failure code `shutting_down` (HTTP 503, nothing sent). The job being sent finishes first.
- The tray asks the printer every 10 seconds, because not every tray says when its menu opens. A job that meets a check waits about 0.1 seconds for it, or up to 2 if the printer is silent. "Printing" can therefore appear up to 10 seconds late, and a short job may never show it.
- Settings opens the default program for plain text (`gtk-launch` with the one `xdg-mime` names), not the one for YAML. The development PC has no program for YAML, so `xdg-open` would have tried the web browser.
