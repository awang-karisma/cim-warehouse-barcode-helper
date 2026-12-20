# Print Helper MVP

Status: ready-for-agent

Terms follow `GLOSSARY.md`. The delivery-only design is recorded in ADR-0001.

## Problem Statement

Staff print barcode labels from the Warehouse Barcode web app through the browser's print dialog. The web app already knows the exact Media size and label positions, but the dialog and the operating system each have their own paper settings. Staff must set the size again in several places, and the labels still come out misaligned when any of them disagree.

The web app can already generate ZPL that carries the exact size and positions, but a browser can't hand it to the Label Printer. Existing tools that can, such as QZ Tray, do far more than is needed.

## Solution

A small Helper runs on each Print Station. The web app sends it a finished Print Batch as ZPL, and the Helper passes it to the Label Printer unchanged. No print dialog or operating system paper setting is involved.

Before sending, the Helper asks the Label Printer whether it is ready. If it isn't, nothing is sent and the web app is told why. Staff see a tray icon with the status, and otherwise don't need to think about the Helper.

## User Stories

### Printing

1. As a warehouse clerk, I want to print labels without the browser's print dialog, so that I don't set the paper size twice.
2. As a warehouse clerk, I want labels printed at the size chosen in the web app, so that they line up with the Label Roll.
3. As a warehouse clerk, I want rolls with several labels side by side to print correctly, so that I can use the rolls we stock.
4. As a warehouse clerk, I want the Helper to find the Label Printer by itself, so that I don't choose a printer each time.
5. As a warehouse clerk, I want a second Print Batch to wait for the first, so that labels from two browser tabs never mix.
6. As a warehouse clerk, I want leading zeroes and special characters delivered exactly as the web app sent them, so that barcodes scan correctly.
7. As a warehouse clerk, I want A4 sticker sheets and audit sheets to keep using the browser dialog, so that those jobs work as they do today.

### When something is wrong

8. As a warehouse clerk, I want to be told the printer is out of paper before anything is sent, if the printer reports it, so that I can load a roll and try again.
9. As a warehouse clerk, I want to be told the cover is open, so that I can close it.
10. As a warehouse clerk, I want to be told the printer is paused, if the printer reports it, so that I can resume it.
11. As a warehouse clerk, I want to be told the printer is unplugged or off, so that I know what to check.
12. As a warehouse clerk, I want to know when the Helper isn't running, so that I don't blame the printer.
13. As a warehouse clerk, I want a clear difference between "nothing was sent" and "some labels may have printed", so that I don't print duplicates.
14. As a warehouse clerk, I want the Helper never to resend a job by itself, so that I don't get duplicate labels.
15. As a warehouse clerk, I want to unplug and reconnect the printer without restarting the Helper, so that a loose cable is a quick fix.

### Tray

16. As a warehouse clerk, I want the Helper to start when I log in, so that I never have to open it.
17. As a warehouse clerk, I want the tray menu to show whether the printer is ready, so that I can check without printing.
18. As a warehouse clerk, I want to quit the Helper from the tray, so that I can stop it if needed.
19. As a warehouse clerk, I want only one Helper running even if it's started twice, so that the copies don't compete for the printer.

### Setup

20. As an operations admin, I want to install from one file with one command, so that setting up a Print Station is quick.
21. As an operations admin, I want installation to set up starting at login and create a settings file, so that there are no separate steps.
22. As an operations admin, I want to reinstall a newer version without losing my settings, so that updates are safe.
23. As an operations admin, I want an uninstall command, so that I can cleanly remove the Helper.
24. As an operations admin, I want Settings in the tray to open the YAML file in the default text editor, so that I don't have to find it.
25. As an operations admin, I want comments in the settings file explaining each setting, so that I don't need the docs open.
26. As an operations admin, I want saved settings to apply right away, so that I don't restart the Helper.
27. As an operations admin, I want a mistake in the settings to be reported while the old settings stay active, so that a typo doesn't stop printing.
28. As an operations admin, I want to choose the printer in the settings, so that I can fix a wrong automatic choice.
29. As an operations admin, I want a log of jobs and errors without label contents, so that I can investigate problems without exposing data.
30. As an operations admin, I want the same setup on Windows as on Linux, so that I follow one procedure.

### Access

31. As an operations admin, I want only the web addresses I list to print, so that other websites can't use the printer.
32. As an operations admin, I want to list more than one address, so that the live, test and local web apps can all print.
33. As an operations admin, I want the Helper to be unreachable from other computers, so that nobody on the network can print through it.
34. As an operations admin, I want very large requests refused, so that a faulty page can't overload the Helper.

### Connecting the web app

35. As the web app developer, I want a status request, so that I can show whether direct printing is available before staff try it.
36. As the web app developer, I want one print request that returns a clear result, so that the connection stays simple.
37. As the web app developer, I want stable error codes, so that I can show messages in English and Indonesian.
38. As the web app developer, I want every failure to say whether anything may have reached the printer, so that I know when it's safe to offer a retry.
39. As the web app developer, I want each job to name its printer language, so that adding TSPL later doesn't break existing requests.
40. As the web app developer, I want integration docs with examples, so that I can replace the QZ Tray code without reading the Helper's source.
41. As the web app developer, I want the docs in English and Indonesian in the docs site's format, so that I can copy them in.
42. As the web app developer, I want the docs to explain Media Tracking per Print Preset, so that rolls with gaps don't drift.

## Implementation Decisions

### Shape

- The Helper is a single Go program. Linux comes first, then Windows.
- It delivers print data unchanged (ADR-0001). It doesn't know about labels, fonts or Media.
- It has four parts: the local HTTP service, the delivery logic (ready check, one job at a time, outcomes), the printer connection, and the desktop parts (tray, install, starting at login).
- The printer connection is a small interface: find the printer, send bytes, read a reply. Each operating system has its own implementation, and tests use a fake one. Nothing else may depend on the operating system's printing details.

### Local HTTP service

- It listens only on the loopback address, on a fixed default port that can be changed in the settings. Paths are versioned.
- **Status request:** returns the Helper's version, the printer's name if found, whether it is ready, and the reason if not. While a job is printing it says busy and ready without asking the printer, because a new job would wait its turn.
- **Print request:** JSON with the printer language and the print data as text. The MVP accepts only `zpl`. It replies once the printer has accepted all the data or the attempt has failed.
- A successful reply means the printer accepted the data, not that every label came out. The KASSEN accepts a job and still reports ready with no Label Roll loaded, so staff must check that the labels came out.
- Every failure has a stable code, a plain English message for logs, and a field saying whether anything may have been sent.
- Failures before sending: address not allowed, invalid request, unsupported language, request too large, printer not found, out of paper, cover open, paused, printer not answering, and shutting down (the Helper was quit while the job was waiting).
- Failure after sending has started: interrupted. Some labels may have printed, so the caller must not resend automatically.

### Access

- Every request must come from a web address listed in the settings, matched exactly on scheme, host and port. Requests with a missing or unlisted origin are refused.
- Requests whose Host isn't the Helper's own loopback address are refused, which blocks websites that point their own domain at this computer.
- The Helper answers the browser's preflight checks for listed addresses only, including the check for a public site contacting a local address.
- There is no pairing code. Other programs on the same computer can imitate a listed address; this was accepted in ADR-0001.

### Printer

- The Helper finds the one connected USB printer that identifies itself as a ZPL printer. If it finds none or several and the settings don't name one, it reports printer not found with an explanation.
- The printer is looked up for each job, so reconnecting it needs no restart.
- Before each job the Helper sends ZPL's host status request, `~HS`, and reads out of paper, cover open and paused from the reply's standard ZPL fields (see Further Notes). Out of paper and paused are kept for printers that report them. The read has a short time limit.
- Jobs are delivered one at a time in arrival order. Sending has a time limit, so a stuck printer can't block later jobs forever.
- The Helper never retries a job.
- On Linux it uses the kernel's USB printer device directly, without CUPS. The logged-in desktop user already has access on the development PC.
- On Windows the method is still open: it must send the data unmodified and be able to read the status reply. Choose it after a trial with the KASSEN on Windows.

### Settings

- One commented YAML file in the user's normal configuration folder: allowed web addresses, port, and an optional printer choice.
- Changes apply when the file is saved. An invalid file leaves the previous settings active, and the tray and log show the error. If the file is invalid at startup, the Helper runs but refuses all print requests until it's fixed.
- A changed port takes effect without a manual restart.

### Desktop

- The tray menu has three items: Status, Settings and Quit. Settings opens the file in the system's default text editor.
- The Helper must keep working if the desktop has no tray.
- The install command copies the program into the user's own folders, sets up starting at login, creates the settings file if there isn't one, and starts the Helper. It needs no administrator rights. Running it again updates the program and keeps the settings.
- The uninstall command removes the program and starting at login, and leaves the settings file.
- Starting a second copy exits with a message.

### Logging

- The log records the time, size, result and error code of each job, never its contents.

### Integration docs

- Starlight Markdown pages are kept in this repo using the web app docs' folder layout and frontmatter, with matching English and Indonesian versions.
- One page covers connecting the web app: both requests, every error code, when a retry is safe, and Media Tracking per Print Preset. The web app currently treats every Label Roll as continuous.
- One page covers installing, configuring and troubleshooting the Helper, including possible browser permission prompts.

## Testing Decisions

- Good tests check only what a caller can observe: the reply to a request and the bytes the printer received. They don't check internal functions or call order.
- There is one automated test point: the local HTTP service. Tests run the real service with a temporary settings file and a fake printer that can be ready, out of paper, open, paused, silent, missing, or fail partway through.
- Tests at that point cover:
  - bytes delivered exactly as sent, including leading zeroes and non-English characters
  - nothing but the status request reaching the printer when it isn't ready
  - every failure code and its "may have been sent" value
  - two simultaneous jobs never mixing
  - allowed, unlisted and missing web addresses, a wrong Host, and preflight checks
  - size limit and unsupported language
  - settings applied on save, and invalid settings leaving the old ones active
  - the printer disappearing and returning between jobs
- The fake printer's ready and cover open replies should use the KASSEN's real replies, recorded in ticket 01. Its out of paper and paused replies are the ready reply with the standard ZPL field set to `1`, because the KASSEN wasn't seen to give them.
- The real USB connection, tray, install, uninstall and starting at login are checked by hand with a short checklist per operating system.
- This repo has no earlier tests to follow. The web app's ZPL tests already cover label positions and escaping, so they aren't repeated here.

## Out of Scope

- Any change to the web app, including replacing QZ Tray, the Media Tracking setting and test prints.
- Generating or checking ZPL, or converting between printer languages.
- TSPL and other printer languages. Only the language field is included now.
- Network printers, several printers per Print Station, and saved printer profiles.
- A4 sticker sheets, audit sheets and PDFs.
- Tracking a job until its labels are printed, job history, cancelling and reprinting.
- A settings window, a test print in the tray, automatic updates and packaged installers.
- Compatibility with QZ Tray.
- macOS.

## Further Notes

**Seen on the development PC (KASSEN E4602, connected by USB, ready, cover closed):**

- It identifies itself as `MANUFACTURER:KASSEN;MODEL:E4602;ACTIVE COMMAND:ZPL07`.
- It answered `~HS` with three lines, each wrapped in STX and ETX and followed by CR LF:

  ```
  412,0,0,0121,000,0,1,1,000,0,0,0
  033,0,0,0,1,1,1,1,00000000,1,000
  1234,1
  ```

- In standard ZPL, the first line's second and third fields are out of paper and paused, and the second line's third field is head (cover) open. Each is `1` when there is a problem.
- Cover open is the only one of these the KASSEN was seen to report. With no Label Roll, even after a label was sent, it still gave the ready reply. It also did after the pause command `~PP`, but it may have ignored that command, and it has no pause button. Ticket 01 has every reply.

**Reaching the Helper from Zen:** the hosted web app can reach a program on the development PC from Zen, after the user allows it in a permission prompt. Without the remember box ticked, every new tab asks again. If the user blocks it, the web app only sees a general network error, probably the same as when the Helper isn't running. Ticket 02 has the details.

**Earlier plan:** the README in the `ricing/warehouse-print-helper` project is superseded by this spec wherever they differ.
