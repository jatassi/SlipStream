# Design System: SlipStream

SlipStream's screens look and move like `@jatassi/kit` ([ADR 0034](docs/adr/0034-slipstreams-screens-are-built-from-jatassi-kit-on-ui-sdk.md)). AGENTS.md's UI section says how to read the kit's docs and compose it through `web/src/ui`. Where this file and the kit disagree, the kit wins. The logo and the startup sequence are in [brand/README.md](brand/README.md).

SlipStream adds these rules, which no lint can check:

- **Copy or Compare.** Geist Mono, through `Data` in `web/src/ui/data.tsx`, sets only a single value someone copies or compares down a column, such as a size, a path, a hash or a release name. A name, a sentence or a count in prose stays in the body font.
- **Colour never carries a state alone.** Every status colour sits beside a word, an icon or a shape that says the same thing.
- **Motion follows only real work.** A thing moves on screen only while the work it stands for is running, and under reduced motion everything is at rest.
- **The Roster says everything the Diagram draws.** The Node canvas is a picture of the Roster's rows, and a screen reader reads the Roster.
- **Nothing untested looks like an alarm.** A check that hasn't run reads neutral, never as a failure.
- **Emails are the one light surface.** Mail clients force light, so emails don't use the kit. They are table layouts in `internal/mail` with no images, and each has a plain-text part built from the same blocks.
