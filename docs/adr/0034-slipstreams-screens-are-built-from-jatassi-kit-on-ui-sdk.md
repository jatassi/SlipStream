# SlipStream's screens are built from @jatassi/kit on UI SDK

Every screen composes `@jatassi/kit` through SlipStream's wrappers in `web/src/ui`. The kit is installed from its git tag, `github:jatassi/frontend-design#kit-v0.2.14`, and `bun.lock` pins the commit the tag names, so a kit release reaches SlipStream only by a PR that moves the tag. The kit pins UI SDK (`@ui-sdk/core` and `@ui-sdk/react`) exactly at `0.1.0-beta.19`, and SlipStream takes that pin through the kit rather than naming UI SDK itself. The kit is MIT, UI SDK is Apache-2.0 and skullet, the kit's skeleton loader, is MIT, so all three pass the license allow-list (ADR 0010) and appear in the notices. Every string a kit component shows comes from SlipStream through the component's view or props, with no English default in the kit, so WRITING.md and the copy lints govern it like any other string. Decided in [S61 (UI kit migration)](https://github.com/jatassi/SlipStream/issues/780).

The spec settles seven calls that shape every screen:

- **Surfaces are neutral and colour is for status.** The kit's colour field and its page panel replace the hue SlipStream ran through every surface. A Work's poster tints the field on its page, and `src/shell/ambient` is gone.
- **A Callout is a mark, the fact and the fix.** A condition with a fix sits on the panel with its status mark, and no coloured card. A status colour appears only on a mark, a chip or a progress tone.
- **Dark only.** SlipStream ships one dark theme, as it did before. A light theme is a one-wave follow-up, since every local style uses kit tokens.
- **Device replaces density.** The phone layout starts at 720 px, decided once on `<html>`, and the Console and Touch densities retire.
- **No springs.** The kit's motion tokens, such as `--t-state` at 220 ms, set every transition, and a skill's spring values don't apply.
- **Tailwind 4 stays, themed by the kit.** `styles.css` imports `@jatassi/kit/tailwind.css`, which sets the layer order, the theme and the `phone:` variant. SlipStream writes no `@theme`, and its own CSS sits in the `app` layer on kit tokens. The kit's components stay plain CSS.
- **Missing icons are drawn into the kit**, not kept as a local set.

## Considered Options

- **Keep Base UI, Hugeicons and DESIGN.md's generated theme.** Rejected. Two design sources teach agents two systems, and every screen SlipStream adds would need porting later.
- **Install the kit from a registry.** Rejected for now. The kit isn't published, and a git tag pins it as firmly.
- **Replace Tailwind with plain CSS.** Rejected. About 2,000 class strings would need rewriting by hand, where a token map rewrites them by codemod.
- **Keep SlipStream's own theme over the kit's.** Rejected. A kit token rename would then need a matching SlipStream change, where the kit's entry carries it in the same release.

## Consequences

- ADR 0021's picks of Base UI for accessible primitives and Hugeicons for icons are superseded. UI SDK, through the kit, supplies the primitives, and the kit supplies the icons.
- `cmd/release gen tokens` and its "tokens generated" and "contrast" checks are deleted. The kit's own test proves contrast, and SlipStream keeps its `prefers-contrast: more` overrides as kit-token rules in `app`.
- AGENTS.md's `## UI` section points agents at the kit's docs in `web/node_modules/@jatassi/kit/docs/`, and DESIGN.md shrinks to what SlipStream adds.
- A kit string that breaks WRITING.md is fixed in the kit, because SlipStream passes its own copy through props.
