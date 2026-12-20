# 01: See how the KASSEN reports problems

**What to build:** Find out which problems the Label Printer can report, so the ready check only promises warnings it can give. Someone must be at the printer to open the cover, remove the Label Roll and pause it, while a throwaway script sends the `~HS` status request and records each reply.

The ready reply is already known and is in the spec's Further Notes. The script is not part of the Helper.

**Blocked by:** None (can start immediately)

**Status:** resolved

**Spec:** `../spec.md`

- [x] The exact reply, or lack of one, is recorded in this ticket for: ready, cover open, no Label Roll, paused, and while printing
- [x] Replies are also recorded after each problem is fixed, to show the status returns to ready
- [x] This ticket states which of out of paper, cover open and paused can be detected, and from which reply fields
- [x] If any can't be detected, the spec's stories 8 to 10 and its list of failure codes are updated after checking with the user

## Answer

Recorded on 2026-12-21 from the KASSEN E4602 over USB (`/dev/usb/lp0`), with someone at the printer.

**Only cover open was seen to change the reply.** Out of paper can't be detected. Paused was only tried by command, because the printer has no pause button.

| Problem | Detectable | Reply field |
| --- | --- | --- |
| Cover open | Yes | Second line, third field is `1` |
| Out of paper | No | None: the reply is the ready reply, even after sending a label with no Label Roll |
| Paused | Not seen | None: the reply is the ready reply after `~PP`. It wasn't checked whether `~PP` pauses the printer or is ignored |

### Replies

Every reply has three lines, each wrapped in STX (`0x02`) and ETX (`0x03`) and followed by CR LF. No request went unanswered.

**Ready:**

```
412,0,0,0121,000,0,1,1,000,0,0,0
033,0,0,0,1,1,1,1,00000000,1,000
1234,1
```

**Cover open** (only the second line differs, in its third and eighth fields):

```
412,0,0,0121,000,0,1,1,000,0,0,0
033,0,1,0,1,1,1,0,00000000,1,000
1234,1
```

**While printing** (four single-label prints, all of which came out): mostly the ready reply. In two of the prints, one reading had `0` in the second line's eighth field. In the first print that came with `0118` in the first line, which then stayed for the rest of the readings:

```
412,0,0,0118,000,0,1,1,000,0,0,0
033,0,0,0,1,1,1,0,00000000,1,000
1234,1
```

In the order they were taken:

| State | Reply |
| --- | --- |
| Cover closed again | Ready |
| No Label Roll, idle | Ready (8 of 8 readings) |
| No Label Roll, feed pressed twice | Ready (3 of 3); only the power light was on |
| Label Roll put back | Ready |
| After `~PP` (pause command) | Ready (5 of 5) |
| After `~PS` (resume command) | Ready (4 of 4) |
| No Label Roll again, one label sent | Ready (49 of 49 over 10 seconds) |

### Notes for the ready check

- Don't use the second line's eighth field. It is `0` with the cover open and sometimes briefly while printing.
- Don't compare the whole reply with the ready reply. The first line's fourth field changed from `0121` to `0118` during one print and was `0121` again later.
- The first line's second and third fields (out of paper and paused in standard ZPL) stayed `0` throughout, so on the KASSEN a `0` there doesn't mean a Label Roll is loaded.
- It isn't known what happens to a label sent with no Label Roll, such as whether it prints once a roll is loaded. No reading was taken after that test.
- The kernel's USB port status request (`LPGETSTATUS`) fails with an I/O error on this printer, so it can't be used instead.

### Decision

The user chose to keep the out of paper and paused failure codes for other printers that report them. The list of failure codes is unchanged.
