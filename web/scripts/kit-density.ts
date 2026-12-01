import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join, relative } from "node:path";
import { argv, exit, stdout } from "node:process";
import { fileURLToPath } from "node:url";

// S61 (UI kit migration) W4: retires the Touch density. Each
// `in-data-[density=touch]:` variant in web/src and web/e2e becomes the kit's
// `phone:` variant or goes, as kit-density.tsv says. With --check it rewrites
// nothing and fails while a density variant survives.

const WEB = fileURLToPath(new URL("..", import.meta.url));
const ROOTS = ["src", "e2e"];
const SOURCE = /\.(ts|tsx|css)$/u;
const variant = /(\s?)(?:in-)?data-\[density=touch\]:([^\s"'`]+)/gu;

type Next = "phone" | "drop";

const table = new Map<string, Next>(
  readFileSync(join(WEB, "scripts/kit-density.tsv"), "utf8")
    .split("\n")
    .filter((line) => line !== "" && !line.startsWith("#"))
    .map((line) => {
      const [utility = "", next = ""] = line.split("\t");
      if (next !== "phone" && next !== "drop") {
        throw new Error(`kit-density.tsv: the row "${line}" is neither phone nor drop`);
      }
      return [utility, next];
    }),
);

function* files(dir: string): Generator<string> {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      yield* files(path);
    } else if (SOURCE.test(entry.name)) {
      yield path;
    }
  }
}

const check = argv.includes("--check");
const unmapped = new Set<string>();
const changed: string[] = [];
for (const root of ROOTS) {
  for (const path of files(join(WEB, root))) {
    const before = readFileSync(path, "utf8");
    const after = before.replace(variant, (_, space: string, utility: string) => {
      const next = table.get(utility);
      if (next === undefined) {
        unmapped.add(utility);
        return `${space}${utility}`;
      }
      return next === "phone" ? `${space}phone:${utility}` : "";
    });
    if (after !== before) {
      changed.push(relative(WEB, path));
      if (!check) {
        writeFileSync(path, after);
      }
    }
  }
}
if (unmapped.size > 0) {
  stdout.write(`kit-density.tsv has no row for ${[...unmapped].join(", ")}\n`);
  exit(1);
}
stdout.write(`${check ? "would rewrite" : "rewrote"} ${changed.length} files\n`);
if (check && changed.length > 0) {
  stdout.write(`${changed.join("\n")}\n`);
  exit(1);
}
