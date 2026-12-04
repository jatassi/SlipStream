import { expect, test } from "vitest";

import type { ConversionsConversionRow, ConversionsWait } from "../api/gen/model";
import type { Clock } from "../ui/clock";
import { waitingLine } from "./words";

const clock: Clock = { now: new Date("2026-12-04T12:00:00Z"), zone: "UTC" };

const row = (
  action: ConversionsConversionRow["action"],
  wait: ConversionsWait,
): ConversionsConversionRow => ({
  kind: "conversion",
  id: "c0de0000-1111-4222-8333-444455556666",
  action,
  stage: "queued",
  lane: "new",
  movable: false,
  work: { id: "heat", title: "Heat", type: "films" },
  items: [],
  target: { id: "720p-mobile", name: "720p mobile" },
  source: {
    fileId: "heat-file",
    name: "Heat.mkv",
    targetId: "2160p-hdr",
    target: "2160p HDR",
    edition: "any",
  },
  node: { id: "attic", name: "Attic" },
  progress: null,
  pausedBy: null,
  wait,
  start: null,
  finish: null,
  failure: null,
  attempts: [],
});

test.each([
  {
    action: "make",
    wait: { code: "source_steps" },
    names: ["720p mobile", "2160p HDR", "adjusted"],
  },
  {
    action: "adjust",
    wait: { code: "moving" },
    names: ["Adjusting the 720p mobile file", "Heat's Move"],
  },
  { action: "adjust", wait: { code: "playing", plays: 1 }, names: ["1 play of Heat"] },
  { action: "adjust", wait: { code: "playing", plays: 3 }, names: ["3 plays of Heat"] },
] as const)(
  "a $action row waiting for $wait.code names what it waits on",
  ({ action, wait, names }) => {
    const line = waitingLine(row(action, wait), clock);
    for (const name of names) {
      expect(line).toContain(name);
    }
  },
);
