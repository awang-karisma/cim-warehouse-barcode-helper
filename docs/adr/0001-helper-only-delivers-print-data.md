# The Helper only delivers print data

The web app generates the complete printer commands (ZPL for now), and the Helper passes them to the Label Printer unchanged. An earlier plan had the web app send structured label data for the Helper to turn into ZPL or TSPL. We rejected it because the web app already generates ZPL, and a second generator would split layout logic across two programs and make the Helper much larger.

## Consequences

- The Helper can't check what a job will print. Protection against other websites comes from accepting jobs only from the web addresses listed in its settings; other programs on the same computer can still print.
- Each job names its printer language. The MVP accepts only `zpl`. To add another, the web app generates it and the Helper learns that language's printer status check, the one language-specific thing it does.
- Label layout changes never need a Helper update.
