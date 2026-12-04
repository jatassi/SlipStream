# SlipStream brand

The mark is Two Nodes: a stream S whose two ends are dots, one for each kind of Node, the Controller and the Relay. The SVG files here are the masters, and the app draws the same shape as `Mark` in `web/src/ui/mark.tsx`.

- `mark.svg` is the mark on dark ground and the web app's favicon. `mark-light.svg` is the mark on light ground.
- `app-icon.svg` puts the mark at 70% on a dark tile. `go run ./cmd/release gen icons` renders it to the app's touch and manifest icons, and `release lint` checks them against `icons.sha256`.
- `startup/` holds the startup sequence. `sequence.js` is its master, which the web app imports, and `render.mjs` renders `startup.mp4` from `startup.html`.

## Using the mark

- **The Two Dots Rule.** The dots are always the neutral blue. They never take a status colour, and the mark never stands in for a status.
- **Wordmark.** The mark sits left of "SlipStream" in Geist, "Slip" at the title weight and "Stream" at the body weight, with the title tracking. The mark's 64-unit box is twice the cap height, and the gap between them is a third of that box.
- **Size and space.** The smallest size is 16px, where the stroke lands on 2px. Keep clear space of one dot's width on every side.
