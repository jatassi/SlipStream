import { HttpResponse, type RequestHandler, http, sse } from "msw";
import { onTestFinished } from "vitest";

import type { IdentityAccount, SystemPasskeys } from "../api/gen/model";
import {
  getCountMovingMockHandler,
  getCountUnmatchedMockHandler,
  getListWorkFilesMockHandler,
  getPlanRenamesMockHandler,
} from "../api/gen/query/files/files.msw";
import { getGetTorrentCountsMockHandler } from "../api/gen/query/downloadclients/downloadclients.msw";
import { getGetWorkSearchingMockHandler } from "../api/gen/query/grabs/grabs.msw";
import { getListHistoryMockHandler } from "../api/gen/query/history/history.msw";
import { getGetHomeMockHandler } from "../api/gen/query/home/home.msw";
import { getGetSessionMockHandler } from "../api/gen/query/identity/identity.msw";
import {
  getListMyConnectionsMockHandler,
  getListMyNotificationProvidersMockHandler,
  getListNotificationConnectionsMockHandler,
  getListNotificationsMockHandler,
} from "../api/gen/query/notifications/notifications.msw";
// oxlint-disable-next-line import/max-dependencies -- the base handlers answer every read the shell and Settings make
import { getGetCountsMockHandler } from "../api/gen/query/shell/shell.msw";
import {
  getGetMyRequestsStatusMockHandler,
  getListMemberLibraryMockHandler,
  getListMyRequestsMockHandler,
} from "../api/gen/query/requests/requests.msw";
import {
  getGetMemberSubtitlesMockHandler,
  getGetWorkSubtitlesMockHandler,
  getListSubtitleProvidersMockHandler,
} from "../api/gen/query/subtitles/subtitles.msw";
import { getGetStatusMockHandler } from "../api/gen/query/system/system.msw";
import { getListQualitiesMockHandler } from "../api/gen/query/targets/targets.msw";
import { getListOpenTaskRunsMockHandler } from "../api/gen/query/tasks/tasks.msw";
import { getListLibraryMockHandler } from "../api/gen/query/works/works.msw";
import type { LiveEventName, PayloadOf } from "../live/types";
import {
  getGetMoveSettingsMockHandler,
  getListMovesMockHandler,
} from "../api/gen/query/moves/moves.msw";
import { quietHealth } from "./health";
import { home, homeId, nodesAre, topologyIs, topologyOf } from "./nodes";
import { housekeepingHandler } from "./notifications";
import { nothingSetUp } from "./remote-access";
import { board, boardIs, homeSeat } from "./roles";
import { qualityList } from "./targets";

const generated = import.meta.glob<Record<string, () => RequestHandler[]>>(
  "../api/gen/query/**/*.msw.ts",
  { eager: true },
);

const tagMocks = Object.entries(generated).flatMap(([path, module]) => {
  const tag = path
    .replaceAll(/^.*\/|\.msw\.ts$/gu, "")
    .split(/[^a-z0-9]+/iu)
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join("");
  const handlers = module[`get${tag}Mock`];
  if (!handlers) {
    throw new Error(`${path} exports no get${tag}Mock`);
  }
  return handlers();
});

export const ada: IdentityAccount = {
  id: "0b6f3a8e-2c4d-4e1f-9a7b-5d8c6e2f1a3b",
  email: "ada@example.test",
  displayName: "Ada Okafor",
  admin: true,
};

export const grace: IdentityAccount = {
  id: "5c1d7e9a-3b2f-4a6c-8d0e-1f4a7b9c2e5d",
  email: "grace@example.test",
  displayName: "Grace Lindqvist",
  admin: false,
};

export const signedInAsGrace = getGetSessionMockHandler({
  account: grace,
  pinRequired: false,
  keyPrompt: "ask",
});

export function problem(status: number, code: string, title: string, detail?: string) {
  return HttpResponse.json(
    { status, code, title, detail },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
}

/** The Overview of the Node every test talks to. */
export const homePage = `/nodes/${homeId}`;

export type LiveMap = { [N in LiveEventName]: PayloadOf<N> };

export const noPasskeys: SystemPasskeys = { available: false, reason: "plain_http" };

export const startedAt = "2026-11-01T09:00:00Z";

const controller = getGetStatusMockHandler({
  claim: "controller",
  passkeys: noPasskeys,
  startedAt,
});
const nothingMoving = getGetCountsMockHandler({
  activity: 0,
  downloads: { done: 0, wanted: 0, allPaused: false },
  alerts: { nodes: null, health: null, tasks: null, conversions: null },
  pendingImports: 0,
  pendingRequests: 0,
  delayedRequests: 0,
  subtitleReports: { waiting: 0, work: null },
  reconciling: null,
});
const signedInAsAda = getGetSessionMockHandler({
  account: ada,
  pinRequired: false,
  keyPrompt: "ask",
});
const noTaskRunning = getListOpenTaskRunsMockHandler({ headerDelaySeconds: 5, runs: [] });
const emptyLibrary = getListLibraryMockHandler({ rows: [] });

const noIntakeRun = http.get("*/api/v1/intake/runs/current", () =>
  problem(404, "intake_run_not_found", "No Intake run has that id"),
);

// The generated files mock names random language codes, which Intl refuses.
const noFiles = getListWorkFilesMockHandler({ folder: "", files: [] });
// A library whose files all match the naming templates, with none moving.
const noRenames = [
  getCountUnmatchedMockHandler({ contentTypes: [] }),
  getCountMovingMockHandler({ files: 0 }),
  getPlanRenamesMockHandler({ works: [], files: 0, blocked: 0 }),
];
// A Work no search has queued, run or held a wait for.
const nothingSearched = getGetWorkSearchingMockHandler({
  groups: [],
  waits: [],
  stops: [],
  lead: { groupKey: null, of: 0, wait: null },
});
const resyncStream = sse<LiveMap>("*/api/v1/events", ({ client }) => {
  client.send({ event: "live.resync", data: {} });
});
// A bell with nothing in it and no connections, so the top bar shows no faker unread count.
const quietBell = [
  getListNotificationsMockHandler({ rows: [], unread: 0, before: null }),
  getListNotificationConnectionsMockHandler({ connections: [] }),
];

// Your Account's Notifications with mail not set up and no connections, so no faker provider id needs a provider.
const nothingOfMine = [
  getListMyConnectionsMockHandler({
    mailSetUp: false,
    switches: [],
    email: {
      events: [],
      status: {
        shown: "ok",
        reason: "",
        since: null,
        until: null,
        lastSent: null,
        givenUp: 0,
        waiting: 0,
      },
    },
    connections: [],
  }),
  getListMyNotificationProvidersMockHandler({ providers: [] }),
];

// The fixed quality table, which every key a fixture names is in.
const theQualities = getListQualitiesMockHandler(qualityList);
// A Work no file of which wants a subtitle, and no Subtitle Provider.
const noSubtitles = [
  getGetWorkSubtitlesMockHandler({ files: [], reports: [] }),
  getListSubtitleProvidersMockHandler({ providers: [] }),
];

// Nothing set up for use away from home, so the Nodes page's Remote access line reads.
const nothingRemote = http.get("*/api/v1/remote-access", () => HttpResponse.json(nothingSetUp));

// A Home with nothing moving, failed or arrived, and no Downloading Node.
const quietHome = [
  getGetHomeMockHandler({
    jobs: { rows: [], moving: 0 },
    needsYou: { rows: [], moves: [], failed: 0, waiting: 0, trash: null },
    recent: { rows: [], today: { imported: 0, upgraded: 0 } },
    relay: null,
  }),
  getGetTorrentCountsMockHandler({ nodes: [] }),
  housekeepingHandler,
];

// Activity with no Move batches, and Moves with no settings shown.
const noMoves = [
  getListMovesMockHandler({ batches: [] }),
  getGetMoveSettingsMockHandler({ settings: [] }),
];

// A Member offered no Media Server, so the portal shows no Watch card or Where to watch.
const noMemberAccess = http.get("*/api/v1/account/media-servers", () =>
  HttpResponse.json({ rows: [], plexPassLine: false, mailSetUp: true }),
);

// Nothing in the library came from TRaSH Guides, so no format or Target carries its mark.
const nothingFromTrash = http.get("*/api/v1/trash-guides/tracking", () =>
  HttpResponse.json({ tracking: [] }),
);

// A portal with Requests open, no requestable type, no Requests of the caller's, nothing ready to
// watch and no subtitles to report.
const quietPortal = [
  getGetMyRequestsStatusMockHandler({
    autoApprove: false,
    open: true,
    types: [],
    zone: "UTC",
  }),
  getListMyRequestsMockHandler({
    counts: { pending: 0, inProgress: 0, available: 0, denied: 0 },
    rows: [],
  }),
  getListMemberLibraryMockHandler({ rows: [] }),
  getGetMemberSubtitlesMockHandler({ items: [], left: null, resets: null, off: false }),
];

// A Work page with no History entries.
const quietHistory = getListHistoryMockHandler({ entries: [], next: null });

// No Controller change running, so no page routes to the moving page.
const noHandover = http.get("*/api/v1/handover", () =>
  problem(404, "handover_not_running", "No Controller change is running"),
);

export const baseHandlers: RequestHandler[] = [
  controller,
  signedInAsAda,
  resyncStream,
  nothingMoving,
  ...quietHome,
  nodesAre(home),
  nothingRemote,
  topologyIs(topologyOf([home], { sentence: "home is online." })),
  boardIs(board(homeSeat)),
  noTaskRunning,
  emptyLibrary,
  noIntakeRun,
  noFiles,
  nothingSearched,
  ...noRenames,
  ...quietHealth,
  ...quietBell,
  ...nothingOfMine,
  quietHistory,
  noHandover,
  ...noMoves,
  theQualities,
  ...noSubtitles,
  noMemberAccess,
  nothingFromTrash,
  ...quietPortal,
  ...tagMocks,
];

export function pendingForever(): RequestHandler[] {
  let release!: () => void;
  const released = new Promise<void>((resolve) => {
    release = resolve;
  });
  onTestFinished(release);
  return [
    controller,
    signedInAsAda,
    resyncStream,
    nothingMoving,
    http.all("*/api/v1/*", async () => {
      await released;
      return problem(503, "unavailable", "Released at the end of the test");
    }),
  ];
}

export const signedOut = http.get("*/api/v1/session", () =>
  problem(401, "signed_out", "Sign in to continue"),
);
