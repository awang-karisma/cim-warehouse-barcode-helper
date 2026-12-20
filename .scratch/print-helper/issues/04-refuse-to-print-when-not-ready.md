# 04: Refuse to print when the printer isn't ready

**What to build:** Before each job, the Helper asks the Label Printer for its status. If there is a problem it can detect, nothing is sent and the caller is told which problem it is. The status request reports the same information, so the web app can warn staff before they print.

Read all three problems from the standard ZPL fields given in the spec's Further Notes. Ticket 01 found that the KASSEN only reports cover open. Out of paper and paused are kept for other printers that report them, so a KASSEN with no Label Roll is still reported as ready.

**Blocked by:** 01 (See how the KASSEN reports problems), 03 (Print a job from an allowed address)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] Each problem the printer reports (out of paper, cover open, paused) has its own failure code, and only the `~HS` request reaches the printer
- [ ] A printer that doesn't answer within the time limit gives the printer not answering error
- [ ] The status request reports ready, or the reason it isn't
- [ ] All of these failures say nothing was sent
- [ ] A garbled or partial reply is treated as not answering and never as ready
- [ ] Automated tests use the KASSEN's recorded ready and cover open replies in the fake printer, and the ready reply with the standard field set to `1` for out of paper and paused
