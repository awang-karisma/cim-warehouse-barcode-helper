# 06: Apply settings when the file is saved

**What to build:** An operations admin edits the YAML settings file in any text editor and saves it, and the change works right away. A typo doesn't stop printing: the previous settings stay active and the error is reported. If there is no settings file, the Helper creates one with a comment explaining each setting.

**Blocked by:** 03 (Print a job from an allowed address)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] A commented settings file is created in the user's configuration folder if missing; an existing one is never overwritten
- [ ] Saved changes to the allowed addresses, port and printer choice apply without a restart
- [ ] Changes are noticed from editors that replace the file on save, as well as those that write to it directly
- [ ] An invalid file leaves the previous settings active and logs an error naming the problem and, where possible, the line
- [ ] If the file is invalid at startup, the Helper runs but refuses print requests until it's fixed
- [ ] If a new port is already in use, the old port keeps working and the error is reported
- [ ] A job in progress finishes normally when settings change
- [ ] Automated tests check these behaviours through the HTTP service, except the file comments
