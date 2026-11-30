import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, relative } from "node:path";
import { argv, exit, stdout } from "node:process";
import { fileURLToPath } from "node:url";

// S61 (UI kit migration) W1: rewrites every SlipStream token class and token
// variable in web/src, web/e2e and web/harness to the @jatassi/kit utility or
// token that kit-tokens.tsv names. A rewritten file rewrites to itself, so a
// merge from main only needs another run. With --check it rewrites nothing and
// lists what would change, which make lint runs.

const WEB = fileURLToPath(new URL("..", import.meta.url));
const ROOTS = ["src", "e2e", "harness"];
const SKIPPED = new Set(["src/api/gen", "src/routeTree.gen.ts"]);
const SOURCE = /\.(ts|tsx|css)$/u;

type Kind = "color" | "text" | "weight" | "radius" | "shadow" | "ease" | "class" | "var";

type Row = { readonly kind: Kind; readonly old: string; readonly next: string };

const kinds: readonly Kind[] = [
  "color",
  "text",
  "weight",
  "radius",
  "shadow",
  "ease",
  "class",
  "var",
];

function readMap(): readonly Row[] {
  const table = readFileSync(join(WEB, "scripts/kit-tokens.tsv"), "utf8");
  return table
    .split("\n")
    .filter((line) => line !== "" && !line.startsWith("#"))
    .map((line) => {
      const [kind = "", old = "", next = ""] = line.split("\t");
      const known = kinds.find((k) => k === kind);
      if (known === undefined || old === "") {
        throw new Error(`kit-tokens.tsv: the row "${line}" has no kind or no old name`);
      }
      return { kind: known, old, next };
    });
}

// The colour utilities, longest first, and the ones that are also a style
// keyword ("border-solid" is a border style, not the solid colour).
const colourPrefixes = [
  "inset-shadow",
  "inset-ring",
  "ring-offset",
  "drop-shadow",
  "placeholder",
  "decoration",
  "border-x",
  "border-y",
  "border-s",
  "border-e",
  "border-t",
  "border-r",
  "border-b",
  "border-l",
  "outline",
  "border",
  "divide",
  "accent",
  "shadow",
  "stroke",
  "caret",
  "fill",
  "from",
  "text",
  "ring",
  "via",
  "bg",
  "to",
];
const styleKeywordPrefixes = new Set([
  "outline",
  "border",
  "divide",
  "decoration",
  "border-x",
  "border-y",
  "border-s",
  "border-e",
  "border-t",
  "border-r",
  "border-b",
  "border-l",
]);
const radiusSides = /^rounded(-(?:tl|tr|br|bl|ss|se|es|ee|t|r|b|l|s|e|x|y))?-(.+)$/u;

type Maps = {
  readonly byKind: { readonly [K in Kind]: ReadonlyMap<string, string> };
  /** Every class the map writes, which is the kit's and never rewritten. */
  readonly written: ReadonlySet<string>;
  readonly vars: readonly (readonly [RegExp, string, string])[];
};

function mapsOf(rows: readonly Row[]): Maps {
  const of = (kind: Kind) =>
    new Map(rows.filter((r) => r.kind === kind).map((r) => [r.old, r.next]));
  const byKind = {
    color: of("color"),
    text: of("text"),
    weight: of("weight"),
    radius: of("radius"),
    shadow: of("shadow"),
    ease: of("ease"),
    class: of("class"),
    var: of("var"),
  };
  const colourVars = [...byKind.color].map(([old, next]): [string, string] => [
    `--color-${old}`,
    next === "" ? "" : `--${next.replace(/\/\d+$/u, "")}`,
  ]);
  const vars = [...byKind.var, ...colourVars]
    .filter(([old, next]) => old !== next)
    .map(([old, next]) => [new RegExp(`${old}(?![\\w-])`, "gu"), old, next] as const);
  const written = new Set(
    rows
      .filter((r) => ["text", "weight", "shadow", "class"].includes(r.kind))
      .flatMap((r) => r.next.split(" ")),
  );
  return { byKind, written, vars };
}

/** Splits "hover:!bg-fill/50" into "hover:", "!", "bg-fill", "/50" and "". */
function partsOf(token: string) {
  let depth = 0;
  let cut = 0;
  for (let i = 0; i < token.length; i += 1) {
    const c = token[i];
    if (c === "[" || c === "(") depth += 1;
    else if (c === "]" || c === ")") depth -= 1;
    else if (c === ":" && depth === 0) cut = i + 1;
  }
  const variants = token.slice(0, cut);
  const rest = token.slice(cut);
  const lead = rest.startsWith("!") ? "!" : "";
  const tail = rest.endsWith("!") ? "!" : "";
  const body = rest.slice(lead.length, rest.length - tail.length);
  const slash = /\/(?:\d+|\[[^\]]+\]|\([^)]+\))$/u.exec(body);
  const modifier = slash?.[0] ?? "";
  const utility = body.slice(0, body.length - modifier.length);
  return { variants, lead, utility, modifier, tail };
}

/** The classes a token becomes, or undefined when the map doesn't name it. */
function rewrite(token: string, maps: Maps): readonly string[] | undefined {
  const { byKind } = maps;
  const { variants, lead, utility, modifier, tail } = partsOf(token);
  const wrap = (classes: string, keepModifier: boolean) =>
    classes
      .split(" ")
      .filter((c) => c !== "")
      .map((c) => `${variants}${lead}${c}${keepModifier ? modifier : ""}${tail}`);
  if (maps.written.has(utility)) {
    return undefined;
  }
  const exact = byKind.class.get(token.slice(variants.length));
  if (exact !== undefined) {
    return wrap(exact, false);
  }
  const named = (kind: Kind, pattern: RegExp, write: (next: string) => string) => {
    const name = pattern.exec(utility)?.[1];
    const next = name === undefined ? undefined : byKind[kind].get(name);
    return next === undefined ? undefined : wrap(next === "" ? "" : write(next), false);
  };
  const typed =
    named("shadow", /^shadow-(.+)$/u, (next) => next) ??
    named("text", /^text-(.+)$/u, (next) => next) ??
    named("weight", /^font-(.+)$/u, (next) => next) ??
    named("ease", /^ease-(.+)$/u, (next) => `ease-${next}`);
  if (typed !== undefined) {
    return typed;
  }
  const radius = radiusSides.exec(utility);
  const corner = radius === null ? undefined : byKind.radius.get(radius[2] ?? "");
  if (radius !== null && corner !== undefined) {
    return wrap(`rounded${radius[1] ?? ""}-${corner}`, false);
  }
  const prefix = colourPrefixes.find(
    (p) => utility.startsWith(`${p}-`) && byKind.color.has(utility.slice(p.length + 1)),
  );
  if (prefix === undefined) {
    return undefined;
  }
  const name = utility.slice(prefix.length + 1);
  if (name === "solid" && styleKeywordPrefixes.has(prefix)) {
    return undefined;
  }
  const next = byKind.color.get(name) ?? "";
  if (next === "") {
    return [];
  }
  return wrap(`${prefix}-${next}`, !(next.includes("/") && modifier === ""));
}

const weights = /^font-(?:body|strong|title|normal|medium|semibold|bold)$/u;
const isWeight = (token: string) => weights.test(partsOf(token).utility);

/** Whether a run already sets a weight under these variants, so a type class adds none. */
const weighted = (pieces: readonly string[], variants: string) =>
  pieces.some((p) => isWeight(p) && partsOf(p).variants === variants);

// A run is the text between two quotes, backticks or braces: one class string,
// or one piece of a template literal.
const runs = /[^"'`{}]+/gu;

/** Rewrites each class in a run, dropping a class the map deletes with the space after it. */
function rewriteRun(run: string, maps: Maps, found: string[]): string {
  const pieces = run.split(/(\s+)/u);
  const present = new Set(pieces);
  const out: (string | null)[] = pieces.map((piece, i) => {
    const next = i % 2 === 1 || piece === "" ? undefined : rewrite(piece, maps);
    if (next === undefined || (next.length === 1 && next[0] === piece)) {
      return piece;
    }
    found.push(piece);
    const fresh = next.filter(
      (c) =>
        c === piece ||
        (!present.has(c) &&
          !(isWeight(c) && !isWeight(piece) && weighted(pieces, partsOf(c).variants))),
    );
    for (const c of fresh) present.add(c);
    return fresh.length === 0 ? null : fresh.join(" ");
  });
  for (let i = 0; i < out.length; i += 2) {
    if (out[i] !== null) {
      continue;
    }
    if (i + 1 < out.length && (out[i + 2] ?? "") !== "") {
      out[i + 1] = "";
    } else if (i > 0) {
      out[i - 1] = "";
    }
  }
  return out.join("");
}

function rewriteSource(path: string, text: string, maps: Maps, found: string[]): string {
  let next = text;
  if (!path.endsWith(".css")) {
    next = next.replace(runs, (run) =>
      /[a-z]-[a-z0-9]/u.test(run) ? rewriteRun(run, maps, found) : run,
    );
  }
  for (const [pattern, old, to] of maps.vars) {
    if (to === "") {
      continue;
    }
    next = next.replace(pattern, () => {
      found.push(old);
      return to;
    });
  }
  return next;
}

function* sources(dir: string): Generator<string> {
  for (const entry of readdirSync(join(WEB, dir), { withFileTypes: true })) {
    const path = `${dir}/${entry.name}`;
    if (SKIPPED.has(path) || entry.name === "node_modules") {
      continue;
    }
    if (entry.isDirectory()) {
      yield* sources(path);
    } else if (SOURCE.test(entry.name)) {
      yield path;
    }
  }
}

/** Every old name that the map deletes outright, with nothing to rewrite it to. */
function unmapped(path: string, text: string, maps: Maps): string[] {
  return maps.vars
    .filter(([pattern, , to]) => to === "" && new RegExp(pattern.source, "u").test(text))
    .map(([, old]) => `${path}: ${old} has no kit token; replace it by hand`);
}

const check = argv.includes("--check");
const maps = mapsOf(readMap());
const problems: string[] = [];
let changed = 0;
for (const root of ROOTS) {
  for (const path of sources(root)) {
    const full = join(WEB, path);
    const text = readFileSync(full, "utf8");
    const found: string[] = [];
    const next = rewriteSource(path, text, maps, found);
    problems.push(...unmapped(path, next, maps));
    if (next === text) {
      continue;
    }
    changed += 1;
    if (check) {
      problems.push(`${path}: ${[...new Set(found)].join(", ")}`);
    } else {
      writeFileSync(full, next);
    }
  }
}
if (check) {
  if (problems.length > 0) {
    stdout.write(
      `${problems.join("\n")}\nOld SlipStream tokens remain. Run bun scripts/kit-tokens.ts from web/ to rewrite them to the kit's.\n`,
    );
    exit(1);
  }
} else {
  stdout.write(
    `Rewrote ${String(changed)} files under ${ROOTS.map((r) => relative(WEB, join(WEB, r))).join(", ")}.\n`,
  );
  if (problems.length > 0) {
    stdout.write(`${problems.join("\n")}\n`);
    exit(1);
  }
}
