# 01: See how the KASSEN reports problems

**What to build:** Find out which problems the Label Printer can report, so the ready check only promises warnings it can give. Someone must be at the printer to open the cover, remove the Label Roll and pause it, while a throwaway script sends the `~HS` status request and records each reply.

The ready reply is already known and is in the spec's Further Notes. The script is not part of the Helper.

**Blocked by:** None (can start immediately)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [ ] The exact reply, or lack of one, is recorded in this ticket for: ready, cover open, no Label Roll, paused, and while printing
- [ ] Replies are also recorded after each problem is fixed, to show the status returns to ready
- [ ] This ticket states which of out of paper, cover open and paused can be detected, and from which reply fields
- [ ] If any can't be detected, the spec's stories 8 to 10 and its list of failure codes are updated after checking with the user
