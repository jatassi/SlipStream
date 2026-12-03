#!/usr/bin/env bun
// check-map checks verify-slipstream's feature map: each file's shape, the
// parity rows it cites, and that every API route, app path and Scenario it
// names exists. It reads files and writes nothing. Pass a features folder
// to check another map against this repo.
import { readFileSync, readdirSync } from "node:fs";
import { join, relative, resolve } from "node:path";
import { argv, exit, stdout } from "node:process";

const skill = resolve(import.meta.dirname, "..");
const repo = resolve(skill, "../../..");
const features = resolve(argv[2] ?? join(skill, "features"));
const matrix = join(repo, "docs/parity-matrix.md");

const sections = [
  "Sub-features",
  "How to get to it (user POV)",
  "Driving it with ",
  "Gotchas",
] as const;

const shape = "Sub-features, How to get to it (user POV), Driving it with <harness>, Gotchas";

type Row = { disposition: string; status: string; line: number };

const problems: string[] = [];
const problem = (path: string, line: number, message: string) => {
  problems.push(`${relative(repo, path)}:${line}: ${message}`);
};

const linesOf = (path: string) => readFileSync(path, "utf8").split("\n");

function parityRows(): Map<string, Row> {
  const rows = new Map<string, Row>();
  for (const [i, line] of linesOf(matrix).entries()) {
    const cells = line.split(" | ");
    const id = /^\| (P-\d+)$/u.exec(cells[0] ?? "")?.[1];
    if (id !== undefined) {
      rows.set(id, {
        disposition: cells[4] ?? "",
        status: (cells[6] ?? "").replace(/ \|$/u, ""),
        line: i + 1,
      });
    }
  }
  return rows;
}

// A segment holding a placeholder (<id>, {nodes.x.nodeId}, $ID) stands
// for any one segment.
const placeholder = /[<{$]/u;
const segments = (path: string) =>
  path
    .replace(/[?#].*$/u, "")
    .split("/")
    .filter((s) => s !== "");

type Pattern = (string | null)[];

function matches(pattern: Pattern, path: string[]): boolean {
  return (
    pattern.length === path.length &&
    pattern.every((p, i) => p === null || placeholder.test(path[i] ?? "") || p === path[i])
  );
}

function operations(): Map<string, Pattern[]> {
  const doc = JSON.parse(readFileSync(join(repo, "web/openapi.json"), "utf8")) as {
    paths: Record<string, Record<string, unknown>>;
  };
  const ops = new Map<string, Pattern[]>();
  for (const [path, item] of Object.entries(doc.paths)) {
    const pattern = segments(path).map((s) => (s.startsWith("{") ? null : s));
    for (const method of Object.keys(item)) {
      const key = method.toUpperCase();
      ops.set(key, [...(ops.get(key) ?? []), pattern]);
    }
  }
  return ops;
}

// appRoutes leaves out the splat routes, which only answer Not found.
function appRoutes(): Pattern[] {
  const tree = readFileSync(join(repo, "web/src/routeTree.gen.ts"), "utf8");
  const block = /export interface FileRoutesByFullPath \{([^}]*)\}/u.exec(tree)?.[1] ?? "";
  return [...block.matchAll(/^\s*"([^"]+)": typeof/gmu)]
    .map(([, path]) => segments(path ?? ""))
    .filter((path) => path.at(-1) !== "$")
    .map((path) => path.map((s) => (s.startsWith("$") ? null : s)));
}

function scenarios(): Set<string> {
  return new Set(
    readdirSync(join(repo, "fakes/scenario/catalog"))
      .filter((name) => name.endsWith(".yaml"))
      .map((name) => name.slice(0, -".yaml".length)),
  );
}

// deadLinks are the addresses a recipe opens to prove the Not found page.
const deadLinks = new Set(["/nowhere"]);

const ops = operations();
const routes = appRoutes();
const catalog = scenarios();

const pathEnd = String.raw`(?:<[^>]*>|\$\([^)]*\)|[^\s'"\x60,;)\]\\])*`;
const prose = new RegExp(String.raw`\b(GET|POST|PUT|PATCH|DELETE) (/api/v1/${pathEnd})`, "gu");
const curlURL = new RegExp(String.raw`url\}(/api/v1/${pathEnd})`, "gu");
const bareAPI = new RegExp(String.raw`\x60(/api/v1/${pathEnd})\x60`, "gu");
const appURL = new RegExp(String.raw`browserUrl\}(/${pathEnd})`, "gu");

// curlMethod is the method of the curl whose URL starts at end: its -X, or
// POST when it sends data, else GET. A URL outside a curl takes any method.
function curlMethod(line: string, end: number): string | null {
  const start = line.lastIndexOf("curl ", end);
  if (start === -1) {
    return null;
  }
  const call = line.slice(start, end);
  const method = /-X (\w+)/u.exec(call)?.[1];
  if (method !== undefined) {
    return method;
  }
  return /\s(-d|--data\S*|-F|--form)\s/u.test(call) ? "POST" : "GET";
}

function checkRoute(path: string, line: number, method: string | null, route: string): void {
  if (route.includes("...") || route.includes("…")) {
    return;
  }
  const want = segments(route.replace(/^\/api\/v1/u, ""));
  const methods = method === null ? [...ops.keys()] : [method];
  if (!methods.some((m) => ops.get(m)?.some((p) => matches(p, want)) === true)) {
    problem(path, line, `names ${method ?? "the route"} ${route}, which web/openapi.json does not list`);
  }
}

function checkContent(path: string, lines: readonly string[]): void {
  lines.forEach((text, i) => {
    const line = i + 1;
    for (const m of text.matchAll(prose)) {
      checkRoute(path, line, m[1] ?? null, m[2] ?? "");
    }
    for (const m of text.matchAll(curlURL)) {
      checkRoute(path, line, curlMethod(text, m.index), m[1] ?? "");
    }
    for (const m of text.matchAll(bareAPI)) {
      checkRoute(path, line, null, m[1] ?? "");
    }
    for (const m of text.matchAll(appURL)) {
      const want = segments(m[1] ?? "");
      if (!deadLinks.has(m[1] ?? "") && !routes.some((p) => matches(p, want))) {
        problem(path, line, `opens ${m[1]}, which web/src/routeTree.gen.ts does not route`);
      }
    }
    for (const m of text.matchAll(/--scenario[ =]([a-z0-9-]+)/gu)) {
      if (!catalog.has(m[1] ?? "")) {
        problem(path, line, `launches Scenario ${m[1]}, which fakes/scenario/catalog/ does not hold`);
      }
    }
  });
}

function checkFeature(path: string): { id: string; cites: string[]; line: number }[] {
  const lines = linesOf(path);
  checkContent(path, lines);
  if (lines[0]?.startsWith("# ") !== true) {
    problem(path, 1, "does not start with an H1");
  }
  const paragraph = lines.slice(1).find((line) => line.trim() !== "");
  if (paragraph === undefined || /^(#|-|\||```)/u.test(paragraph)) {
    problem(path, 2, "has no paragraph after its H1");
  }
  const h2s = lines.flatMap((line, i) =>
    line.startsWith("## ") ? [{ title: line.slice(3), i }] : [],
  );
  const titles = h2s.map((h) => h.title);
  const shaped =
    titles.length === sections.length &&
    sections.every((section, i) =>
      section.endsWith(" ") ? titles[i]?.startsWith(section) === true : titles[i] === section,
    );
  if (!shaped) {
    problem(path, (h2s[0]?.i ?? 0) + 1, `has H2s ${titles.join(", ")}; want ${shape}`);
  }
  const driving = h2s.find((h) => h.title.startsWith("Driving it with "))?.i;
  if (driving !== undefined) {
    const first = lines.slice(driving + 1).find((line) => line.trim() !== "");
    if (first !== "Preconditions:") {
      problem(path, driving + 1, "has a Driving section that does not start with Preconditions:");
    }
  }
  const subStart = h2s.find((h) => h.title === "Sub-features")?.i;
  if (subStart === undefined) {
    return [];
  }
  const subEnd = h2s.find((h) => h.i > subStart)?.i ?? lines.length;
  const subs = lines.slice(subStart + 1, subEnd).flatMap((line, i) => {
    if (!line.startsWith("- ")) {
      return [];
    }
    const id = /^- `([a-z0-9][a-z0-9-]*)` /u.exec(line)?.[1];
    if (id === undefined) {
      problem(path, subStart + 2 + i, "is a sub-feature bullet without a `kebab-case-id`");
      return [];
    }
    return [
      { id, cites: [...line.matchAll(/P-\d{3}/gu)].map(([cite]) => cite), line: subStart + 2 + i },
    ];
  });
  if (subs.length === 0) {
    problem(path, subStart + 1, "lists no sub-features");
  }
  return subs;
}

const files = readdirSync(features)
  .filter((name) => name.endsWith(".md") && name !== "README.md")
  .toSorted();

const rows = parityRows();
const seen = new Map<string, string>();
const cited = new Set<string>();
let count = 0;
for (const file of files) {
  const path = join(features, file);
  for (const sub of checkFeature(path)) {
    count++;
    const first = seen.get(sub.id);
    if (first !== undefined) {
      problem(path, sub.line, `repeats sub-feature id ${sub.id} from ${first}`);
    }
    seen.set(sub.id, file);
    for (const id of sub.cites) {
      const row = rows.get(id);
      if (row === undefined) {
        problem(path, sub.line, `cites ${id}, which docs/parity-matrix.md does not list`);
      } else if (/^(out of scope|excepted)/u.test(row.disposition)) {
        problem(path, sub.line, `cites ${id}, which is ${row.disposition}`);
      }
      cited.add(id);
    }
  }
}

for (const [id, row] of rows) {
  if (row.status === "shipped" && !cited.has(id)) {
    problem(matrix, row.line, `${id} is shipped, and no sub-feature cites it`);
  }
}
if (problems.length > 0) {
  stdout.write(`${problems.join("\n")}\n`);
  exit(1);
}
stdout.write(
  `check-map: ${files.length} feature files, ${count} sub-features, ${cited.size} parity rows cited\n`,
);
