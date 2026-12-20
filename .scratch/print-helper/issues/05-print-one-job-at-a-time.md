# 05: Print one job at a time and report interruptions

**What to build:** Jobs sent from two browser tabs print one after the other and never mix. If the Label Printer stops accepting data partway, the caller learns that some labels may have printed, and later jobs still get their turn. Each job leaves a log entry without its contents.

**Blocked by:** 03 (Print a job from an allowed address)

**Status:** resolved

**Spec:** `../spec.md`

- [x] Simultaneous jobs are delivered whole, in arrival order
- [x] A status request during a job gets an answer and doesn't disturb the job's data
- [x] A printer that disconnects or stops accepting data mid-job gives the interrupted error, which says labels may have printed
- [x] A stuck job ends after a time limit and the next job proceeds
- [x] The Helper never resends a job
- [x] A waiting job whose caller has gone away before sending starts is dropped, and nothing is sent
- [x] The log records time, size, result and error code, never the print data
- [x] Automated tests cover all of the above through the HTTP service

## Comments

**2026-12-21:** Tested only with a fake printer. The 60-second limit on a stuck printer is the one in `internal/printer/usb_linux.go` from ticket 03; the tests here use a fake whose write gives up, not a real wait. The limit is on accepting nothing, not on the whole job, so a long job that is still moving isn't cut off. If the kernel still holds the stuck job's last chunk, the next job ends with `printer_not_answering` and nothing sent. Refused requests aren't logged, because they never became jobs and their messages can quote the request.
