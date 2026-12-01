import { join } from "node:path";
import { arch, env, platform } from "node:process";

import { type Project, defineConfig } from "@playwright/test";

import presets from "../harness/presets.json" with { type: "json" };

type Engine = "chromium" | "firefox" | "webkit";

// Playwright refuses isMobile on Firefox, so there is no firefox-phone.
const projects = {
  "chromium-desktop": ["chromium", "desktop"],
  "chromium-phone": ["chromium", "phone"],
  "firefox-desktop": ["firefox", "desktop"],
  "webkit-desktop": ["webkit", "desktop"],
  "webkit-phone": ["webkit", "phone"],
} as const satisfies Record<string, readonly [Engine, keyof typeof presets]>;

type ProjectName = keyof typeof projects;

export const targets = {
  "linux-amd64": ["chromium-desktop", "chromium-phone", "firefox-desktop", "webkit-phone"],
  "linux-arm64": ["chromium-desktop"],
  "darwin-arm64": ["webkit-desktop", "webkit-phone"],
  "windows-amd64": ["chromium-desktop", "firefox-desktop"],
} as const satisfies Record<string, readonly ProjectName[]>;

const goos: Partial<Record<NodeJS.Platform, string>> = {
  linux: "linux",
  darwin: "darwin",
  win32: "windows",
};
const goarch: Partial<Record<NodeJS.Architecture, string>> = { x64: "amd64", arm64: "arm64" };

const isTarget = (target: string): target is keyof typeof targets => Object.hasOwn(targets, target);

export function targetProjects(): readonly ProjectName[] {
  const target = `${goos[platform]}-${goarch[arch]}`;
  if (!isTarget(target)) {
    throw new Error(`the browser tier has no projects for ${platform}-${arch}`);
  }
  return targets[target];
}

export const engineOf = (name: ProjectName): Engine => projects[name][0];

// Specs of the desktop shell's own controls, such as the account menu, and
// of the Diagram's drags, which a phone doesn't take. The Library's scale
// measure seeds 20,000 Works once, against the desktop grid, and the Work
// page's measures a 1,200-episode series on the desktop rows.
const desktopOnly = [
  "restart.spec.ts",
  "diagram.spec.ts",
  "library-scale.spec.ts",
  "work-scale.spec.ts",
];

// fake-releasefeed publishes no app bundle, so no update reaches a macOS
// Node, and update-now's Scenario has a Docker Node, which runs only on
// Linux.
const offPlatform: Partial<Record<NodeJS.Platform, string[]>> = {
  darwin: ["update-now.spec.ts", "rollback.spec.ts"],
  win32: ["update-now.spec.ts"],
};

// Linux WebKit paints on the page's main thread in software, because CI's
// runners have no GPU. At the phone's 3x scale a frame of a closing sheet
// blocks the page for seconds, and a view transition waits for that frame
// before the next page commits. macOS keeps the phone's scale.
const softwarePainted = (engine: Engine): boolean => engine === "webkit" && platform === "linux";

function project(name: ProjectName): Project {
  const [engine, preset] = projects[name];
  const { width, height, ...device } = presets[preset];
  const scale = softwarePainted(engine) ? { deviceScaleFactor: 1 } : {};
  return {
    name,
    use: {
      browserName: engine,
      contextOptions: { viewport: { width, height }, ...device, ...scale },
    },
    testIgnore: [...(preset === "phone" ? desktopOnly : []), ...(offPlatform[platform] ?? [])],
    grepInvert: [
      // A test tagged @cdp drives Chromium's DevTools Protocol, as its virtual
      // authenticator does, which no other engine has.
      ...(engine === "chromium" ? [] : [/@cdp/u]),
      // A test tagged @named-origin follows links SlipStream builds on the
      // Node's name, which only Chromium's host resolver rules reach.
      ...(engine === "chromium" ? [] : [/@named-origin/u]),
      // A test tagged @phone drives a control only the phone shell has.
      ...(preset === "phone" ? [] : [/@phone/u]),
    ],
  };
}

const runs = env["TEST_FAKEWORLD_RUNS"];

export default defineConfig({
  testDir: ".",
  forbidOnly: true,
  retries: 0,
  fullyParallel: true,
  use: { trace: "retain-on-failure" },
  // Playwright empties its outputDir at start, and the Go tier leaves its
  // failed run dirs directly under TEST_FAKEWORLD_RUNS.
  ...(runs === undefined ? {} : { outputDir: join(runs, "playwright") }),
  projects: targetProjects().map((name) => project(name)),
});
