import { expect, test } from "vitest";

import { type TypeLimit, leadSentence } from "./settings-words";

const movies = (value: TypeLimit["value"]): TypeLimit => ({
  unit: { one: "Movie", many: "Movies" },
  value,
});
const series = (value: TypeLimit["value"]): TypeLimit => ({
  unit: { one: "Series", many: "Series" },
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
    [movies({ count: 5 }), series({ count: 3 })],
    true,
    ["movies and series", "5 movies", "3 series", "auto-approve"],
    ["Backlog search", "Every", "yourself"],
  ],
  ["a limit of 1", true, [movies({ count: 1 })], true, ["1 movie "], ["1 movies"]],
  [
    "No limit on one type",
    true,
    [movies({ count: 5 }), series({ count: 0, noLimit: true })],
    true,
    ["5 movies", "Every series", "auto-approve"],
    ["5 series", "yourself"],
  ],
  [
    "a limit of 0 on one type",
    true,
    [movies({ count: 0 }), series({ count: 2 })],
    true,
    ["2 series", "every movie yourself", "auto-approve"],
    ["0 movies", "Every"],
  ],
  [
    "Backlog search off",
    true,
    [movies({ count: 5 })],
    false,
    ["5 movies", "Backlog search is off"],
    [],
  ],
  [
    "Take Requests off",
    false,
    [movies({ count: 5 }), series({ count: 5 })],
    false,
    ["Take Requests", "Backlog search is off"],
    ["5 movies", "auto-approve"],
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
