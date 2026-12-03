import { expect, test } from "vitest";

import type { RequestsMemberStatus, RequestsMemberTypeUse } from "../api/gen/model";
import { anthologies } from "../test/anthology";
import { cinema } from "../test/library";
import type { Clock } from "../ui/clock";
import { limitWords } from "./limit-line";

const clock: Clock = { now: new Date("2026-12-03T12:00:00Z"), zone: "UTC" };

const typeUse = (
  { id, work }: typeof cinema,
  limit: number | null,
  used: number,
): RequestsMemberTypeUse => ({
  contentType: id,
  limit,
  noun: work,
  renewsAt: "2026-12-07T00:00:00Z",
  used,
});

const status = (autoApprove: boolean, ...types: RequestsMemberTypeUse[]): RequestsMemberStatus => ({
  autoApprove,
  emailWhenReady: true,
  mailSetUp: true,
  open: true,
  types,
  zone: "UTC",
});

const renews = "Your Request limit renews on Mon at 12:00 AM.";

test.each<[string, RequestsMemberStatus, string | undefined, string]>([
  [
    "auto-approve off",
    status(false, typeUse(cinema, 3, 0)),
    undefined,
    "An Admin approves each of your Requests.",
  ],
  [
    "a limit with room and one without",
    status(true, typeUse(cinema, 3, 1), typeUse(anthologies, null, 0)),
    undefined,
    `You've used 1 of your 3 film Requests this week. ${renews}`,
  ],
  [
    "a limit of one",
    status(true, typeUse(cinema, 1, 0)),
    undefined,
    `You've used 0 of your 1 film Request this week. ${renews}`,
  ],
  [
    "a limit of zero",
    status(true, typeUse(cinema, 0, 0)),
    undefined,
    "An Admin approves each of your film Requests.",
  ],
  [
    "a limit used up",
    status(true, typeUse(cinema, 3, 3), typeUse(anthologies, 2, 0)),
    undefined,
    `You've used this week's 3 film Requests. The next one waits for an Admin to approve it. ${renews}`,
  ],
  [
    "another type's limit used up, for a type with no limit",
    status(true, typeUse(cinema, 3, 3), typeUse(anthologies, null, 0)),
    anthologies.id,
    "",
  ],
  [
    "another type's limit used up, for a type with room",
    status(true, typeUse(cinema, 3, 3), typeUse(anthologies, 2, 1)),
    anthologies.id,
    `You've used 1 of your 2 anthology Requests this week. ${renews}`,
  ],
])("limitWords: %s", (_, member, contentType, words) => {
  expect(limitWords({ status: member, clock }, contentType)).toBe(words);
});
