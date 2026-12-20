# 09: Guide to connecting the web app

**What to build:** The web app developer can replace the QZ Tray code using only this guide, without reading the Helper's source. It is a Starlight page in English and Indonesian that can be copied into the web app's docs site. The web app's repo is not changed.

**Blocked by:** 02 (Reach this PC from the hosted web app in Zen), 04 (Refuse to print when the printer isn't ready), 05 (Print one job at a time and report interruptions)

**Status:** ready-for-agent

**Spec:** `../spec.md`

- [ ] The English and Indonesian pages have the same content and follow the web app docs' folder layout, frontmatter and writing style
- [ ] Both requests are documented with example requests and replies taken from the running Helper
- [ ] Every failure code is listed with its meaning, whether labels may have printed, and whether a retry is safe
- [ ] The guide says never to resend automatically after an interrupted job or a lost connection
- [ ] It explains how to tell that the Helper isn't running, and the browser behaviour found in ticket 02
- [ ] It explains that success means the printer accepted the data, not that every label came out
- [ ] It explains Media Tracking (continuous, gap, black mark) as a Print Preset setting and which ZPL command each one needs
- [ ] It says which sidebar entries the docs site needs
- [ ] Terms match both this repo's glossary and the web app's
