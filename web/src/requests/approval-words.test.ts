import { expect, test } from "vitest";

import { anthologies } from "../test/anthology";
import { cinema } from "../test/library";
import { type ApprovalFacts, type ApprovalSearch, leadSentence } from "./approval-words";

const shelf: ApprovalFacts = {
  type: anthologies,
  requester: "Sam",
  label: "The Long Shelf",
  picked: { levels: 2, items: 0 },
  trimmed: false,
  newWork: { profile: "Shelves" },
  searchItems: 19,
};

const orchard: ApprovalFacts = {
  type: cinema,
  requester: "Sam",
  label: "The Quiet Orchard",
  picked: { levels: 0, items: 0 },
  trimmed: false,
  newWork: undefined,
  searchItems: 1,
};

test.each<[string, ApprovalFacts, ApprovalSearch, string[], string[]]>([
  [
    "a new Work searched now",
    shelf,
    "now",
    ["Sam", "The Long Shelf", "2 volumes", "Shelves", "19 stories now"],
    ["Former Member", "Manual search"],
  ],
  [
    "a new Work searched by hand",
    shelf,
    "by-hand",
    ["Sam", "The Long Shelf", "Shelves", "Manual search"],
    ["19", "now"],
  ],
  [
    "a Work in the library",
    {
      ...shelf,
      newWork: undefined,
      picked: { levels: 1, items: 3 },
      searchItems: 4,
    },
    "now",
    ["1 volume", "3 stories", "4 stories now"],
    ["Shelves", "adds"],
  ],
  ["a trim", { ...shelf, trimmed: true }, "now", ["2 volumes", "still checked"], ["19"]],
  ["a Former Member", { ...shelf, requester: null }, "now", ["Former Member"], ["Sam"]],
  [
    "a new Work with no default Profile",
    { ...shelf, newWork: { profile: undefined } },
    "now",
    ["adds"],
    ["Profile"],
  ],
  ["a whole one-Item Work", orchard, "now", ["The Quiet Orchard", "for it now"], ["film", "of"]],
  [
    "nothing left to search",
    { ...shelf, newWork: undefined, searchItems: 0 },
    "now",
    ["Nothing"],
    ["Approving"],
  ],
])("the lead for %s", (_case, facts, search, names, omits) => {
  const lead = leadSentence(facts, search);
  for (const name of names) {
    expect(lead).toContain(name);
  }
  for (const word of omits) {
    expect(lead).not.toContain(word);
  }
});
