import { expect, test } from "vitest";

import type { HandoverAsk, HandoverPreview, HandoverTells } from "../api/gen/model";
import { askWords, detailWords, leadOf, tellWords } from "./words";

const quiet: HandoverTells = { offline: [], onlyOnTarget: false, timeZone: false };

const loud: HandoverTells = {
  offline: ["late", "den"],
  mail: { host: "smtp.example.com", port: 465 },
  onlyOnTarget: true,
  rollback: "2.4.0",
  certificateFiles: "/etc/ssl/home.pem",
  timeZone: true,
};

const seedbox: HandoverAsk = { kind: "cantConnect", nodeId: "s", name: "seedbox" };
const late: HandoverAsk = { kind: "straggler", nodeId: "l", name: "late" };

const preview = (over: Partial<HandoverPreview>): HandoverPreview => ({
  case: "ready",
  asks: [],
  tells: quiet,
  details: {
    targetVersion: "2.5.0",
    targetFree: 40e9,
    need: 1.1e9,
    allConnect: true,
    mediaServers: ["Living room"],
    nodeLinkTransfers: [{ a: "seedbox", b: "den", count: 2 }],
    homeFolderBecomesDestination: true,
    postersAgain: true,
    pagesThroughTarget: false,
    relayHttpsPauses: false,
  },
  estimateSeconds: 120,
  bytes: 1.1e9,
  self: "home",
  target: "nas",
  ...over,
});

const detailsShown = [
  "version",
  "space",
  "allConnect",
  "mediaServer",
  "transfers",
  "homeFolder",
  "posters",
];

test.each([
  {
    name: "ready",
    given: preview({}),
    lead: "ready",
    asks: [],
    tells: [],
    details: detailsShown,
  },
  {
    name: "a refusal wins over asks and tells",
    given: preview({
      case: "refused",
      refusal: { reason: "space", need: 2e9, free: 1e9 },
      asks: [seedbox],
      tells: loud,
    }),
    lead: "refused",
    asks: [],
    tells: [],
    details: [],
  },
  {
    name: "a Worker that can't connect leads, stragglers after it",
    given: preview({ case: "asks", asks: [seedbox, late], tells: loud }),
    lead: "cantConnect",
    asks: ["cantConnect:s", "straggler:l"],
    tells: ["offline", "offline", "mail", "onlyOnTarget", "rollback", "certificate", "timeZone"],
    details: detailsShown,
  },
  {
    name: "only a straggler leaves the ready lead",
    given: preview({ case: "asks", asks: [late] }),
    lead: "ready",
    asks: ["straggler:l"],
    tells: [],
    details: detailsShown,
  },
])("$name", ({ given, lead, asks, tells, details }) => {
  expect(leadOf(given).kind).toBe(lead);
  expect(askWords(given).map(({ kind, nodeId }) => `${kind}:${nodeId}`)).toEqual(asks);
  expect(tellWords(given).map(({ kind }) => kind)).toEqual(tells);
  expect(detailWords(given).map(({ kind }) => kind)).toEqual(details);
});
