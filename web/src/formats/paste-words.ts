import type { FormatsPasted, FormatsPastedApp, FormatsPastedFormat } from "../api/gen/model";

export type App = FormatsPastedApp;

export const appWords: Readonly<Record<App, string>> = { radarr: "Radarr", sonarr: "Sonarr" };

type Named = { readonly name: string; readonly dialect: string };

const folded = (name: string) => name.toLocaleLowerCase();

/**
 * The app to show beside a Custom Format's name: only where a format of the
 * other app has the same name, as the paste dialog labels them.
 */
export function appBeside(formats: readonly Named[]): (format: Named) => string | undefined {
  const dialects = new Map<string, Set<string>>();
  for (const { name, dialect } of formats) {
    dialects.set(folded(name), (dialects.get(folded(name)) ?? new Set()).add(dialect));
  }
  return ({ name, dialect }) =>
    (dialects.get(folded(name))?.size ?? 0) > 1 && (dialect === "radarr" || dialect === "sonarr")
      ? appWords[dialect]
      : undefined;
}

/**
 * What a paste replaces at first: each Custom Format of a pasted one's
 * name that holds the same app's values. One of the other app's keeps
 * beside it, because a Radarr and a Sonarr format of one name are two
 * formats.
 */
export const replacedAtFirst = ({ app, formats }: FormatsPasted): string[] =>
  formats.flatMap(({ sameName }) => (sameName?.dialect === app ? [sameName.id] : []));

export function outcomeWords({ outcome, savedAs, sameName }: FormatsPastedFormat): string {
  switch (outcome) {
    case "add":
      return "Adds it.";
    case "replace":
      return `Replaces the ${sameName?.name ?? savedAs} you have.`;
    case "keep_both":
      return `Adds it as ${savedAs}, beside the ${sameName?.name ?? ""} you have.`;
    default:
      return outcome satisfies never;
  }
}

const many = (count: number) => (count === 1 ? "Custom Format" : "Custom Formats");

/** The paste's save button, such as "Add 3 Custom Formats" or "Replace 1 and add 2". */
export function pasteLabel(formats: readonly FormatsPastedFormat[]): string {
  const replaced = formats.filter((format) => format.outcome === "replace").length;
  const added = formats.length - replaced;
  if (replaced === 0) {
    return `Add ${String(added)} ${many(added)}`;
  }
  if (added === 0) {
    return `Replace ${String(replaced)} ${many(replaced)}`;
  }
  return `Replace ${String(replaced)} and add ${String(added)}`;
}
