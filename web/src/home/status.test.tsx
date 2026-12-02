import { afterEach, expect, onTestFinished, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import { watchTint } from "../test/field";
import { downloading, waitingForSeedbox } from "../test/grabs";
import { fillingVolume, healthServer, reportOf } from "../test/health";
import {
  bareWork,
  countsAre,
  failedGrab,
  harvestWork,
  homeSentence,
  homeWork,
  job,
  jobRow,
  need,
  orchardWork,
  renderHome,
  summaryOf,
  waitOf,
} from "../test/home";
import { actionsServer, torrent } from "../test/torrents";
import { resize, restoreViewport } from "../test/viewport";
import { backdropArt } from "../ui/artwork";

afterEach(restoreViewport);

const relayFra = "5e000000-0000-4000-8000-000000000001";

test("the status sentence counts what moves, fails and waits, Pending Requests among it, a Relay Node outage and Health's worst, each linked", async () => {
  const failed = need(failedGrab("2026-10-12T09:02:00Z"), harvestWork, null);
  renderHome(
    {
      ...summaryOf({
        jobs: [job(downloading, orchardWork)],
        needs: [failed, need(waitingForSeedbox, bareWork, waitOf("node_away"))],
        today: { imported: 5, upgraded: 1 },
      }),
      relay: { nodeId: relayFra, name: "relay-fra", routes: ["The UI and portal", "Living room"] },
    },
    [
      countsAre({ pendingImports: 1, pendingRequests: 2 }),
      ...healthServer(reportOf({ storage: [fillingVolume] })).handlers,
    ],
  );
  await expect
    .element(homeSentence())
    .toHaveTextContent(
      "1 job running · 1 failure · 4 waiting for you · Relay Node offline · Storage warning",
    );
  await expect
    .element(homeSentence().getByRole("link", { name: "1 failure" }))
    .toHaveAttribute("href", `#failed-${failed.grab.id}`);
  await expect
    .element(page.getByRole("link", { name: "4 waiting for you" }))
    .toHaveAttribute("href", "#needs-you");
  await expect
    .element(page.getByRole("link", { name: "Relay Node offline" }))
    .toHaveAttribute("href", "/nodes/remote-access");
  await expect
    .element(page.getByRole("region", { name: "Needs you" }).getByText(/Living room/u))
    .toBeVisible();
  await expect
    .element(page.getByRole("link", { name: "Storage warning" }))
    .toHaveAttribute("href", "#health");
  await expect.element(page.getByText("Today: 5 imported · 1 upgraded")).toBeVisible();
  await resize(1360, 900);
  await expect.element(page.getByText("Today: 5 imported · 1 upgraded")).not.toBeInTheDocument();
});

test("a quiet Home reads Nothing running with no totals line, and 100 failures read 100+", async () => {
  const { server } = renderHome(summaryOf());
  await expect.element(homeSentence()).toMatchTextContent(/^Nothing running$/u);
  await expect.element(page.getByText(/^Today:/u)).not.toBeInTheDocument();
  await expect.element(page.getByRole("heading", { name: "Needs you" })).not.toBeInTheDocument();
  server.become(
    summaryOf({
      needs: [need(failedGrab("2026-10-12T09:02:00Z"), harvestWork, null)],
      failed: 100,
    }),
  );
  server.clients[0]?.send({
    event: "grabs.changed",
    data: { grabId: downloading.id, workId: harvestWork.id, progress: false },
  });
  await expect.element(homeSentence()).toHaveTextContent("Nothing running · 100+ failures");
  await expect.element(page.getByRole("link", { name: "See all 100+ in Activity" })).toBeVisible();
});

test("while Reconciling, the jobs part says they are paused for it, with its definition", async () => {
  renderHome(summaryOf({ jobs: [job(downloading, orchardWork), job(downloading, harvestWork)] }), [
    countsAre({ reconciling: { nodes: [], rehome: false, roots: 0 } }),
  ]);
  await expect.element(homeSentence()).toMatchTextContent(/^2 jobs paused while Reconciling$/u);
  await userEvent.hover(homeSentence().getByRole("button", { name: "Reconciling" }));
  await expect
    .element(page.getByText(/^After a restore, SlipStream matches the library/u))
    .toBeVisible();
});

const red = backdropArt("/artwork/red.png");
const twoTone = backdropArt("/artwork/two-tone.png");

/** Runs the page's timers ms on, then lets them run on their own again. */
async function after(ms: number) {
  await vi.advanceTimersByTimeAsync(ms);
  vi.useRealTimers();
}

test("the top Job whose Work hasn't failed tints Home, and a hovered row tints after a pause", async () => {
  const fallen = homeWork("Fallen Orchard", { backdrop: "white", failed: true });
  const tintNow = watchTint();
  renderHome(
    summaryOf({
      jobs: [
        job(downloading, fallen),
        job(downloading, orchardWork),
        job(downloading, harvestWork),
      ],
    }),
  );
  await expect.element(jobRow("Orchard Harvest")).toBeVisible();
  await expect.poll(tintNow).toBe(red);
  onTestFinished(() => {
    vi.useRealTimers();
  });
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  await userEvent.hover(jobRow("Orchard Harvest"));
  await vi.advanceTimersByTimeAsync(89);
  expect(tintNow()).toBe(red);
  await after(1);
  await expect.poll(tintNow).toBe(twoTone);
  vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
  await userEvent.hover(page.getByRole("heading", { name: "Home", level: 1 }));
  await vi.advanceTimersByTimeAsync(449);
  expect(tintNow()).toBe(twoTone);
  await after(1);
  await expect.poll(tintNow).toBe(red);
});

test("Home stays neutral while the top Work has no backdrop, and with no Jobs", async () => {
  const tintNow = watchTint();
  const { server } = renderHome(
    summaryOf({ jobs: [job(downloading, bareWork), job(downloading, orchardWork)] }),
  );
  await expect.element(jobRow("Bare Branches")).toBeVisible();
  await expect.poll(tintNow).toBe("neutral");
  server.become(summaryOf());
  server.clients[0]?.send({ event: "imports.changed", data: { rootIds: [] } });
  await expect.element(page.getByText(/^No jobs are moving/u)).toBeVisible();
  expect(tintNow()).toBe("neutral");
});

const unknownA = "3b000000-0000-4000-8000-000000000001";
const unknownB = "3b000000-0000-4000-8000-000000000002";

const orchardJob = job(
  downloading,
  orchardWork,
  torrent({
    state: "downloading",
    tabs: ["downloading", "all"],
    workId: orchardWork.id,
    name: "The.Quiet.Orchard.2021.1080p.WEB-DL",
  }),
);

async function removeFromJobs() {
  await userEvent.click(page.getByRole("button", { name: "The Quiet Orchard actions" }));
  await userEvent.click(page.getByRole("menuitem", { name: "Remove" }));
  return page.getByRole("dialog", { name: "Remove The Quiet Orchard?" });
}

test("a remove from Jobs calls Works Home doesn't show Another Work, once in a sentence", async () => {
  const actions = actionsServer({
    preview: {
      cancels: [{ grabId: downloading.id, workId: unknownA, release: "Other.Release.1080p" }],
      stopSeeding: [unknownA, orchardWork.id, unknownB],
      frees: 0,
      linked: false,
      hitAndRun: [],
    },
  });
  renderHome(summaryOf({ jobs: [orchardJob] }), [actions.handler]);
  const dialog = await removeFromJobs();
  await expect
    .element(dialog)
    .toMatchTextContent(
      /Another WorkOther\.Release\.1080pAnother Work and The Quiet Orchard stop seeding\./u,
    );
});

test("a remove from Jobs refused for an import names the torrent's Work", async () => {
  const actions = actionsServer({ refuse: () => ({ code: "importing", workId: unknownA }) });
  renderHome(summaryOf({ jobs: [orchardJob] }), [actions.handler]);
  const dialog = await removeFromJobs();
  await expect
    .element(dialog)
    .toMatchTextContent(
      "SlipStream is finishing the import of The Quiet Orchard. Try again once it's done.",
    );
});
