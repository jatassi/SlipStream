import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { exit, stdout } from "node:process";
import { fileURLToPath } from "node:url";

// S61 (UI kit migration) W3: rewrites every Hugeicons icon in web/src, web/e2e
// and web/harness to the @jatassi/kit IconName that kit-icons.tsv names, and
// every IconSvgElement type to IconName from src/ui/icon. An icon that rendered
// at 20 px keeps 20 only on a navigation row; every other icon takes the kit's
// 16. It ends by failing if any Hugeicons name or import survives.

const WEB = fileURLToPath(new URL("..", import.meta.url));
const ROOTS = ["src", "e2e", "harness"];
const SOURCE = /\.(ts|tsx)$/u;
const WRAPPER = "src/ui/icon";
const NAV_ROWS = new Set([
  "src/media-servers/page/section-rows.tsx",
  "src/trackers/section-rows.tsx",
  "src/routes/_app/nodes/-section-list.tsx",
]);

function readMap(): ReadonlyMap<string, string> {
  const table = readFileSync(join(WEB, "scripts/kit-icons.tsv"), "utf8");
  const rows = table
    .split("\n")
    .slice(1)
    .filter((line) => line !== "")
    .map((line): [string, string] => {
      const [old = "", next = ""] = line.split("\t");
      if (old === "" || next === "") {
        throw new Error(`kit-icons.tsv: the row "${line}" has no Hugeicons name or no kit icon`);
      }
      return [old, next];
    });
  return new Map(rows);
}

function* sources(dir: string): Generator<string> {
  for (const entry of readdirSync(join(WEB, dir), { withFileTypes: true })) {
    const path = `${dir}/${entry.name}`;
    if (entry.isDirectory()) {
      yield* sources(path);
    } else if (SOURCE.test(entry.name)) {
      yield path;
    }
  }
}

const iconImport = /import\s*\{([^}]*)\}\s*from\s*"@hugeicons\/core-free-icons";\n/gu;
const typeImport = /import type \{ IconSvgElement \} from "@hugeicons\/react";\n/u;

function wrapperPath(path: string): string {
  const rel = relative(dirname(path), WRAPPER);
  return rel.startsWith(".") ? rel : `./${rel}`;
}

/** The size an `<Icon …/>` element had in px, from its size class or the old 20 px default. */
const sizeClass = /(?<![\w-])size-(4|4\.5|5)(?![\w.[-])/u;
const anySize = /(?<![\w-])size-/u;

function resize(path: string, element: string): string {
  const found = sizeClass.exec(element);
  if ((found === null && anySize.test(element)) || element.includes("size={")) {
    return element;
  }
  const was20 = found === null || found[1] === "5";
  let next = found === null ? element : element.replace(sizeClass, "");
  next = next
    .replace(/className="\s*([^"]*?)\s*"/u, (_, inner: string) =>
      inner === "" ? "" : `className="${inner.replaceAll(/\s{2,}/gu, " ")}"`,
    )
    .replace(
      /className=\{`\s*([^`]*?)\s*`\}/u,
      (_, inner: string) => `className={\`${inner.replaceAll(/ {2,}/gu, " ")}\`}`,
    )
    .replace(/ +(\/>)$/u, " $1");
  if (was20 && NAV_ROWS.has(path)) {
    next = next.replace(/\s*\/>$/u, " size={20} />");
  }
  return next;
}

function rewrite(path: string, text: string, map: ReadonlyMap<string, string>): string {
  const names: string[] = [];
  let next = text.replace(iconImport, (_, list: string) => {
    names.push(
      ...list
        .split(",")
        .map((name) => name.trim())
        .filter((name) => name !== ""),
    );
    return "";
  });
  for (const name of names) {
    const kit = map.get(name);
    if (kit === undefined) {
      throw new Error(`${path}: ${name} is not in kit-icons.tsv`);
    }
    next = next
      .replaceAll(new RegExp(`=\\{${name}\\}`, "gu"), `="${kit}"`)
      .replaceAll(new RegExp(`(?<![\\w"])${name}(?![\\w"])`, "gu"), `"${kit}"`);
  }
  if (typeImport.test(next)) {
    const from = wrapperPath(path);
    const valueImport = new RegExp(`import \\{([^}]*)\\} from "${from}";`, "u");
    next = next.replace(typeImport, "");
    next = valueImport.test(next)
      ? next.replace(
          valueImport,
          (_, list: string) => `import {${list.trimEnd()}, type IconName } from "${from}";`,
        )
      : `import type { IconName } from "${from}";\n${next.replace(/^\n+/u, "")}`;
    next = next.replaceAll("IconSvgElement", "IconName");
  }
  return next.replaceAll(/<Icon\b[^<>]*?\/>/gu, (element) => resize(path, element));
}

const map = readMap();
const oldNames = new RegExp(
  `@hugeicons|IconSvgElement|HugeiconsIcon|\\b(?:${[...map.keys()].join("|")})\\b`,
  "u",
);
const survivors: string[] = [];
let changed = 0;
for (const root of ROOTS) {
  for (const path of sources(root)) {
    const full = join(WEB, path);
    const text = readFileSync(full, "utf8");
    const next = rewrite(path, text, map);
    if (next !== text) {
      changed += 1;
      writeFileSync(full, next);
    }
    if (oldNames.test(next)) {
      survivors.push(path);
    }
  }
}
stdout.write(`Rewrote ${String(changed)} files under ${ROOTS.join(", ")}.\n`);
if (survivors.length > 0) {
  stdout.write(`${survivors.join("\n")}\nA Hugeicons name or import remains in these files.\n`);
  exit(1);
}
