# 03: Print a job from an allowed address

**What to build:** The first working print on Linux. With the Helper started from a terminal, a print request carrying ZPL from a listed web address prints a real label on the KASSEN, unchanged. A status request says whether the Label Printer was found. Requests from anywhere else are refused.

The allowed addresses, port and optional printer choice are read from a YAML file at startup; applying changes while running is ticket 06. This ticket also sets up the Go project and the single automated test point from the spec: the real HTTP service with temporary settings and a fake printer.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] A print request with language `zpl` delivers exactly the bytes sent, including leading zeroes and non-English characters
- [ ] The status request returns the Helper version, the printer name if found, and a reason if not
- [ ] The Helper finds the one USB printer that identifies itself as ZPL, and looks again for each job so reconnecting needs no restart
- [ ] No printer, or several with none chosen in the settings, gives the printer not found error with an explanation
- [ ] The service listens only on the loopback address
- [ ] Requests with an unlisted or missing origin, or a Host other than the Helper's own loopback address, are refused and nothing reaches the printer
- [ ] Preflight checks succeed for listed addresses only
- [ ] Invalid, oversized and unsupported-language requests are refused with their own codes
- [ ] Every failure has a stable code, an English message, and a field saying whether anything may have been sent
- [ ] Automated tests cover all of the above through the HTTP service with the fake printer, except the loopback address and real USB detection
- [ ] A test label sent this way prints on the KASSEN. If nobody is at the printer, say so and leave this unticked
