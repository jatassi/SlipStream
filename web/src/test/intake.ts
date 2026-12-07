import { HttpResponse, http } from "msw";

import type { IntakeFoundNode, IntakeRun } from "../api/gen/model";
import { CreateIntakeRunBody } from "../api/gen/zod/intake/intake.zod";
import { problem } from "./handlers";
import { media } from "./roots";

const runId = "0199f0a1-2222-7000-8000-000000000001";

const v1Path = "/home/ada/.local/share/slipstream/slipstream.db";

const foundOnMedia: IntakeFoundNode = {
  node: media.id,
  name: media.name,
  account: "ada",
  paths: [v1Path],
};

/** A run of SlipStream v1 on the media Node, in `state`, with nothing read yet. */
export const v1Run = (state: IntakeRun["state"], over: Partial<IntakeRun> = {}): IntakeRun => ({
  id: runId,
  source: "slipstream-v1",
  node: media.id,
  path: v1Path,
  state,
  counts: [],
  folders: [],
  profiles: [],
  people: [],
  kinds: [],
  roots: [],
  unsent: 0,
  sent: 0,
  ...over,
});

/** A ready run: 1,204 films in one v1 folder mapped to nothing yet, three people and two connections. */
export const readyRun = v1Run("ready", {
  snapshotAt: new Date().toISOString(),
  counts: [
    { kind: "work:cinema", outcome: "bring", n: 1204 },
    { kind: "work:cinema", outcome: "stay", n: 3 },
    { kind: "account", outcome: "bring", n: 3 },
    { kind: "request", outcome: "bring", n: 12 },
    { kind: "connection", outcome: "bring", n: 2 },
    { kind: "setting", outcome: "stay", n: 4 },
    { kind: "indexer", outcome: "stay", n: 1 },
  ],
  folders: [
    { id: 1, path: "/data/films", contentType: "cinema", works: 1204, root: null, found: 0 },
  ],
  people: [
    { id: 1, username: "admin", admin: true, disabled: false, email: "", you: true },
    {
      id: 2,
      username: "maya@example.com",
      admin: false,
      disabled: false,
      email: "maya@example.com",
      you: false,
    },
    { id: 3, username: "theo", admin: false, disabled: true, email: "", you: false },
  ],
});

/**
 * The Intake's API over one run: what the media Node found, no rows, and
 * every create it is sent.
 */
export function intakeServer({ run = null }: { run?: IntakeRun | null } = {}) {
  const sent: { what: string; body?: unknown }[] = [];
  const handlers = [
    http.get("*/api/v1/intake/runs/current", () =>
      run === null
        ? problem(404, "intake_run_not_found", "No Intake run has that id")
        : HttpResponse.json(run),
    ),
    http.get("*/api/v1/intake/found", () => HttpResponse.json({ nodes: [foundOnMedia] })),
    http.post("*/api/v1/intake/runs", async ({ request }) => {
      sent.push({ what: "create", body: CreateIntakeRunBody.parse(await request.json()) });
      return HttpResponse.json(v1Run("reading"), { status: 201 });
    }),
    http.get("*/api/v1/intake/runs/:id/rows", () => HttpResponse.json({ rows: [] })),
  ];
  return { handlers, sent };
}
