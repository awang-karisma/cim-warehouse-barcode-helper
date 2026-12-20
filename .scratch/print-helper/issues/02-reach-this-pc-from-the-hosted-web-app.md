# 02: Reach this PC from the hosted web app in Zen

**What to build:** Find out whether the hosted web app, on its HTTPS address, can contact a program on the same computer from Zen. Use a throwaway local program that answers the browser's preflight check and a JSON POST, then call it from the web app's page using the browser console. Someone must be signed in to the web app in Zen.

The test program is not part of the Helper, and the web app isn't changed.

**Blocked by:** None (can start immediately)

**Status:** resolved

**Spec:** `../spec.md`

- [x] This ticket records whether a GET and a JSON POST succeed from the hosted web app's page in Zen, with the Zen version
- [x] Any permission prompt is described, including its wording, when it appears and whether the choice is remembered
- [x] The preflight headers the browser sends and the reply headers it needs are recorded
- [x] The result of refusing the prompt, if there is one, is recorded
- [x] If the request can't be made to work, the spec is marked as blocked and the user is asked how to proceed

## Answer

**Yes, the hosted web app can reach a program on this computer from Zen, once the user allows it.** Tested on 2026-12-21 with Zen 1.27.1b (Firefox 162.0) on Linux, from `https://dev-cim-barcode.devsrv.my.id` to a throwaway program on `http://127.0.0.1:17999`. A GET and a JSON POST both returned 200, and the POST body arrived unchanged. The spec isn't blocked.

### Permission prompt

Zen asks `"dev-cim-barcode.devsrv.my.id" wants to access other apps and services on this device`, with a checkbox to remember the choice. It appears at the first request, before anything reaches the local program. One answer covered both requests.

| Choice | Result |
| --- | --- |
| Allow, not remembered | Works in that tab, and still worked after a reload about 80 seconds later. A new tab asks again |
| Allow, remembered | Works without asking again, including after restarting Zen |
| Block, not remembered | Nothing reaches the local program, not even the preflight check |

After Block, the web app only gets `TypeError: NetworkError when attempting to fetch resource.` That is a general network error, so it probably can't tell a blocked permission from a Helper that isn't running, and its message should cover both. Zen gives the real reason only in the developer console: `Local Network Access permission required`, then `prompt action: prompt_deny`.

Not tested: Block with the choice remembered, how long an unremembered Allow lasts, and whether a remembered Allow still applies if the Helper's port changes.

### Headers

The GET had no preflight check. The POST had one, with:

```
Origin: https://dev-cim-barcode.devsrv.my.id
Access-Control-Request-Method: POST
Access-Control-Request-Headers: content-type
```

Zen sent `Origin` on all three requests, and no `Access-Control-Request-Private-Network`.

The test program always sent these reply headers, and they were enough. Leaving any out wasn't tried; by the CORS standard, the first is needed on every reply and `Access-Control-Allow-Headers` on the preflight reply, while `POST` is allowed without being listed.

```
Access-Control-Allow-Origin: https://dev-cim-barcode.devsrv.my.id
Access-Control-Allow-Methods: GET, POST
Access-Control-Allow-Headers: Content-Type
```

### Caching

In the run after the restart, the GET succeeded in the browser but never reached the test program, which sent no caching headers. Zen probably reused an earlier reply. The Helper therefore sends `Cache-Control: no-store`, so the web app never shows an old status.
