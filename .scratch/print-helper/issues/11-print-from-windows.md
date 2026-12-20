# 11: Print from Windows

**What to build:** The same print and status requests work on a Windows Print Station with the KASSEN connected by USB. Start with a trial of how to send data unmodified and read the status reply on Windows, because the method is still undecided. Someone must be at a Windows PC with the printer.

**Blocked by:** 04 (Refuse to print when the printer isn't ready), 05 (Print one job at a time and report interruptions)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [ ] The trial's findings are recorded in this ticket: methods tried, any driver needed, and whether the status reply can be read
- [ ] If the status reply can't be read, the user decides how to proceed before more is built
- [ ] The Windows printer connection works behind the same small interface, with no Windows-specific behaviour elsewhere in the delivery logic
- [ ] The existing automated tests pass on Windows
- [ ] A test label prints correctly on the KASSEN from Windows
- [ ] Each detectable problem, and unplugging the printer, gives the same failure code as on Linux
