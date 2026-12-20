# 03: Print a job from an allowed address

**What to build:** The first working print on Linux. With the Helper started from a terminal, a print request carrying ZPL from a listed web address prints a real label on the KASSEN, unchanged. A status request says whether the Label Printer was found. Requests from anywhere else are refused.

The allowed addresses, port and optional printer choice are read from a YAML file at startup; applying changes while running is ticket 06. This ticket also sets up the Go project and the single automated test point from the spec: the real HTTP service with temporary settings and a fake printer.

**Blocked by:** None (can start immediately)

**Status:** resolved

**Spec:** `../spec.md`

- [x] A print request with language `zpl` delivers exactly the bytes sent, including leading zeroes and non-English characters
- [x] The status request returns the Helper version, the printer name if found, and a reason if not
- [x] The Helper finds the one USB printer that identifies itself as ZPL, and looks again for each job so reconnecting needs no restart
- [x] No printer, or several with none chosen in the settings, gives the printer not found error with an explanation
- [x] The service listens only on the loopback address
- [x] Requests with an unlisted or missing origin, or a Host other than the Helper's own loopback address, are refused and nothing reaches the printer
- [x] Preflight checks succeed for listed addresses only
- [x] Invalid, oversized and unsupported-language requests are refused with their own codes
- [x] Every failure has a stable code, an English message, and a field saying whether anything may have been sent
- [x] Automated tests cover all of the above through the HTTP service with the fake printer, except the loopback address and real USB detection
- [x] A test label sent this way prints on the KASSEN. If nobody is at the printer, say so and leave this unticked

## Comments

**2026-12-21:** A label sent through `POST /v1/print` printed on the KASSEN, and the user confirmed it read "Helper 000123 é". The loopback address and finding the KASSEN were also checked by hand on the development PC. A stuck printer was only tried with a named pipe standing in for the printer.
