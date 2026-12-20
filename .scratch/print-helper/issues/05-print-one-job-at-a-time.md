# 05: Print one job at a time and report interruptions

**What to build:** Jobs sent from two browser tabs print one after the other and never mix. If the Label Printer stops accepting data partway, the caller learns that some labels may have printed, and later jobs still get their turn. Each job leaves a log entry without its contents.

**Blocked by:** 03 (Print a job from an allowed address)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] Simultaneous jobs are delivered whole, in arrival order
- [ ] A status request during a job gets an answer and doesn't disturb the job's data
- [ ] A printer that disconnects or stops accepting data mid-job gives the interrupted error, which says labels may have printed
- [ ] A stuck job ends after a time limit and the next job proceeds
- [ ] The Helper never resends a job
- [ ] A waiting job whose caller has gone away before sending starts is dropped, and nothing is sent
- [ ] The log records time, size, result and error code, never the print data
- [ ] Automated tests cover all of the above through the HTTP service
