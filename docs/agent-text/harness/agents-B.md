## Writing

Every string a person reads follows [WRITING.md](WRITING.md). GLOSSARY.md names concepts for code and docs, and a glossary term reaches a screen only through its `_In UI_` line.

## UI

Screens compose `@jatassi/kit` through SlipStream's wrappers in `web/src/ui` ([ADR 0034](docs/adr/0034-slipstreams-screens-are-built-from-jatassi-kit-on-ui-sdk.md)). Before you build or change a screen, read the kit's `guide.md`, then `components.md` for the export you use and `recipes.md` for a whole screen, all in `web/node_modules/@jatassi/kit/docs/`. [DESIGN.md](DESIGN.md) holds only what SlipStream adds on top of the kit.

A part only SlipStream needs, built from kit exports and tokens, goes in `web/src/ui` in the feature's PR. A general control, icon or behaviour the kit lacks goes into the kit: open a PR in jatassi/frontend-design, merge it, release a `kit-v*` tag with its "Release kit" workflow, and move `web/package.json` to it. Any agent may do this without asking, and the feature PR waits for that release. Never draw an icon or hand-roll a general primitive in SlipStream.

## Settings

A new Settings section goes in a group by the rules in [docs/settings-groups.md](docs/settings-groups.md).

## Third-party code

Adopt a library for standards, file formats and accessibility, and build the durable core and external clients ([ADR 0021](docs/adr/0021-slipstream-builds-its-durable-core-and-clients-and-adopts-libraries-for-standards.md)). Never port code from Jackett, which is GPL-2.0-only. Port Cardigann behaviour from Prowlarr instead.
