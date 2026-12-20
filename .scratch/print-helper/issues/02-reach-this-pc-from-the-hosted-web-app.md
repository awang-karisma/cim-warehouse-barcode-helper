# 02: Reach this PC from the hosted web app in Zen

**What to build:** Find out whether the hosted web app, on its HTTPS address, can contact a program on the same computer from Zen. Use a throwaway local program that answers the browser's preflight check and a JSON POST, then call it from the web app's page using the browser console. Someone must be signed in to the web app in Zen.

The test program is not part of the Helper, and the web app isn't changed.

**Blocked by:** None (can start immediately)

**Status:** ready-for-human

**Spec:** `../spec.md`

- [ ] This ticket records whether a GET and a JSON POST succeed from the hosted web app's page in Zen, with the Zen version
- [ ] Any permission prompt is described, including its wording, when it appears and whether the choice is remembered
- [ ] The preflight headers the browser sends and the reply headers it needs are recorded
- [ ] The result of refusing the prompt, if there is one, is recorded
- [ ] If the request can't be made to work, the spec is marked as blocked and the user is asked how to proceed
