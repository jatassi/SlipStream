import { expect, test } from "vitest";

import { isoDay, outDayWords, todayIn } from "./days";

test.each<[string, "tag" | "sentence", string, string[], string[]]>([
  ["a tag this year", "tag", "2099-01-02", ["14"], ["2099"]],
  ["a tag in another year", "tag", "2026-12-03", ["14", "2099"], []],
  ["a sentence this year", "sentence", "2099-01-02", ["14", "2099"], []],
  ["a sentence in another year", "sentence", "2026-12-03", ["14", "2099"], []],
])("outDayWords: %s", (_, form, today, has, lacks) => {
  const words = outDayWords(isoDay("2099-03-14"), isoDay(today), form);
  for (const fact of has) {
    expect(words).toContain(fact);
  }
  for (const fact of lacks) {
    expect(words).not.toContain(fact);
  }
});

test.each([
  ["UTC", "2026-12-03"],
  ["Pacific/Auckland", "2026-12-04"],
  ["America/Los_Angeles", "2026-12-03"],
  ["Asia/Tokyo", "2026-12-04"],
])("todayIn %s", (zone, day) => {
  expect(todayIn(zone, new Date("2026-12-03T23:30:00Z"))).toBe(day);
});
