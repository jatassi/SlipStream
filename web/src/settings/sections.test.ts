import { describe, expect, test } from "vitest";

import { settingsGroups } from "./sections";

describe.each(settingsGroups.map((group) => [group.label, group] as const))("%s", (_, group) => {
  test("holds two to six sections", () => {
    expect(group.sections.length).toBeGreaterThanOrEqual(2);
    expect(group.sections.length).toBeLessThanOrEqual(6);
  });
});

test("every section and group has its own id, since a section's URL is /settings/<id>", () => {
  const sectionIds = settingsGroups.flatMap((group) => group.sections.map((section) => section.id));
  const groupIds = settingsGroups.map((group) => group.id);
  expect(new Set(sectionIds).size).toBe(sectionIds.length);
  expect(new Set(groupIds).size).toBe(groupIds.length);
});
