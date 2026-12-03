import { expect, test } from "vitest";

import type { MediaserversMyAccessRow, RequestsMemberRequest } from "../../api/gen/model";
import { cinema } from "../../test/library";
import { myRows } from "../../test/media-server-access";
import { type LeadFacts, homeLead } from "./lead";

const lastVisit = "2026-12-02T12:00:00Z";
const before = "2026-12-02T08:00:00Z";
const after = "2026-12-02T18:00:00Z";

const request = (label: string, over: Partial<RequestsMemberRequest>): RequestsMemberRequest => ({
  id: label,
  contentType: cinema.id,
  key: label,
  workId: "w1",
  label,
  poster: null,
  picks: { levels: [], items: [] },
  future: false,
  watchers: 0,
  stage: "approved",
  levels: [],
  delayed: false,
  unreleased: false,
  releaseDay: null,
  gone: false,
  progress: null,
  madeAt: "2026-12-01T00:00:00Z",
  decidedAt: "2026-12-01T00:00:00Z",
  availableAt: null,
  requester: "Sam",
  mine: true,
  following: false,
  approval: null,
  deniedBy: null,
  ...over,
});

const downloading = request("Dune", {
  stage: "downloading",
  progress: { done: 1, total: 4 },
});
const processing = request("Heat", { stage: "processing" });
const delayed = request("Ran", { stage: "searching", delayed: true });
const searching = request("Alien", { stage: "searching" });
const comingOut = request("Later", {
  unreleased: true,
  releaseDay: "2099-03-14",
});
const readyNow = (label: string, at: string) =>
  request(label, { stage: "available", availableAt: at });

type Mine = LeadFacts["mine"];

const mine = ({
  inProgress = [],
  available = [],
  pending = 0,
}: {
  inProgress?: RequestsMemberRequest[];
  available?: RequestsMemberRequest[];
  pending?: number;
}): Mine => ({
  inProgress,
  available,
  counts: {
    pending,
    inProgress: inProgress.length,
    available: available.length,
    denied: 0,
    total: pending + inProgress.length + available.length,
  },
});

const factsOf = (facts: LeadFacts) => {
  const lead = homeLead(facts);
  return lead.kind === "ready"
    ? { kind: lead.kind, title: lead.request.label, more: lead.more }
    : lead;
};

const none: MediaserversMyAccessRow[] = [];

test.each<[string, LeadFacts, ReturnType<typeof factsOf>]>([
  [
    "access waiting on an Admin comes before everything",
    {
      access: [myRows.jellyfinActive, myRows.plexWaiting],
      mine: mine({ available: [readyNow("Dune", after)], pending: 2 }),
      lastVisit,
    },
    {
      kind: "sharing",
      admin: myRows.plexWaiting.adminName,
      server: myRows.plexWaiting.server.name,
    },
  ],
  [
    "access the Member acts on next isn't waiting on an Admin",
    { access: [myRows.jellyfinOffered], mine: mine({}), lastVisit },
    { kind: "find" },
  ],
  [
    "one Request newly ready",
    {
      access: [myRows.jellyfinActive],
      mine: mine({
        available: [readyNow("Dune", after), readyNow("Heat", before)],
      }),
      lastVisit,
    },
    { kind: "ready", title: "Dune", more: 0 },
  ],
  [
    "several newly ready name the newest",
    {
      access: none,
      mine: mine({
        available: [readyNow("Dune", after), readyNow("Heat", after), readyNow("Ran", after)],
        inProgress: [downloading],
      }),
      lastVisit,
    },
    { kind: "ready", title: "Dune", more: 2 },
  ],
  [
    "a first visit counts nothing as new",
    {
      access: none,
      mine: mine({ available: [readyNow("Dune", after)] }),
      lastVisit: "2026-12-03T00:00:00Z",
    },
    { kind: "find" },
  ],
  [
    "downloading counts processing too, before Delayed and searching",
    {
      access: none,
      mine: mine({
        inProgress: [downloading, processing, delayed, searching],
        pending: 1,
      }),
      lastVisit,
    },
    { kind: "downloading", n: 2, of: 5 },
  ],
  [
    "Delayed before searching",
    {
      access: none,
      mine: mine({ inProgress: [searching, delayed, delayed] }),
      lastVisit,
    },
    { kind: "delayed", n: 2, of: 3 },
  ],
  [
    "searching",
    {
      access: none,
      mine: mine({ inProgress: [searching, comingOut], pending: 3 }),
      lastVisit,
    },
    { kind: "searching", n: 1, of: 5 },
  ],
  [
    "a Pending-only Member",
    { access: none, mine: mine({ pending: 3 }), lastVisit },
    { kind: "pending", n: 3, of: 3 },
  ],
  [
    "a Request waiting to come out leads to nothing on its way",
    { access: none, mine: mine({ inProgress: [comingOut] }), lastVisit },
    { kind: "find" },
  ],
  ["nothing at all", { access: none, mine: mine({}), lastVisit }, { kind: "find" }],
])("%s", (_, facts, expected) => {
  expect(factsOf(facts)).toEqual(expected);
});
