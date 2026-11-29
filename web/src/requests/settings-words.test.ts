import { expect, test } from "vitest";

import { type TypeLimit, leadSentence } from "./settings-words";

const films = (value: TypeLimit["value"]): TypeLimit => ({
  unit: { one: "Film", many: "Films" },
  value,
});
const shows = (value: TypeLimit["value"]): TypeLimit => ({
  unit: { one: "Show", many: "Shows" },
  value,
});

const cases: readonly [
  string,
  boolean,
  readonly TypeLimit[],
  boolean,
  readonly string[],
  readonly string[],
][] = [
  [
    "each type's noun and limit",
    true,
    [films({ count: 5 }), shows({ count: 3 })],
    true,
    ["films and shows", "5 films", "3 shows", "auto-approve"],
    ["Backlog search", "Every", "yourself"],
  ],
  ["a limit of 1", true, [films({ count: 1 })], true, ["1 film "], ["1 films"]],
  [
    "No limit on one type",
    true,
    [films({ count: 5 }), shows({ count: 0, noLimit: true })],
    true,
    ["5 films", "Every show", "auto-approve"],
    ["5 shows", "yourself"],
  ],
  [
    "a limit of 0 on one type",
    true,
    [films({ count: 0 }), shows({ count: 2 })],
    true,
    ["2 shows", "each film Request yourself", "auto-approve"],
    ["0 films", "Every"],
  ],
  [
    "Backlog search off",
    true,
    [films({ count: 5 })],
    false,
    ["5 films", "Backlog search is off"],
    [],
  ],
  [
    "Take Requests off",
    false,
    [films({ count: 5 }), shows({ count: 5 })],
    false,
    ["Take Requests", "Backlog search is off"],
    ["5 films", "auto-approve"],
  ],
];

test("the lead names each type's limit, the auto-approve wording and Backlog search when it's off", () => {
  for (const [name, open, limits, backlogOn, names, omits] of cases) {
    const lead = leadSentence(open, limits, backlogOn);
    expect(lead, name).toMatch(/^[A-Z].*\.$/u);
    for (const fact of names) {
      expect(lead, name).toContain(fact);
    }
    for (const fact of omits) {
      expect(lead, name).not.toContain(fact);
    }
  }
});
