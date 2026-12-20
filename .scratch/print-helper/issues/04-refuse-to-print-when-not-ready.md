# 04: Refuse to print when the printer isn't ready

**What to build:** Before each job, the Helper asks the Label Printer for its status. If there is a problem it can detect, nothing is sent and the caller is told which problem it is. The status request reports the same information, so the web app can warn staff before they print.

Read all three problems from the standard ZPL fields given in the spec's Further Notes. In ticket 01 the KASSEN only reported cover open. Out of paper and paused are kept for other printers that report them, so a KASSEN with no Label Roll is still reported as ready. Check only those three fields: others change while printing.

**Blocked by:** 01 (See how the KASSEN reports problems), 03 (Print a job from an allowed address)

**Status:** resolved

**Spec:** `../spec.md`

- [x] Each problem the printer reports (out of paper, cover open, paused) has its own failure code, and only the `~HS` request reaches the printer
- [x] A printer that doesn't answer within the time limit gives the printer not answering error
- [x] The status request reports ready, or the reason it isn't
- [x] All of these failures say nothing was sent
- [x] A garbled or partial reply is treated as not answering and never as ready
- [x] Automated tests use the KASSEN's recorded ready and cover open replies in the fake printer, and the ready reply with the standard field set to `1` for out of paper and paused

## Comments

**2026-12-21:** Reading the status reply from the real KASSEN is untested: this was checked only with the fake printer and, for the Linux read, a pseudo-terminal standing in for the printer. Still to check by hand: `GET /v1/status` with the cover closed and open, and one print. If several problems are reported, the Helper gives cover open first, then out of paper, then paused.

**2026-12-21:** Checked on the real KASSEN through the web app at `http://localhost:3000` in Zen, with the Helper run from a terminal. The status read through `~HS` said ready. With the cover open, the web app showed the cover open message and nothing was sent. With the cover closed, nine batches were sent and the user confirmed that the labels printed correctly.
