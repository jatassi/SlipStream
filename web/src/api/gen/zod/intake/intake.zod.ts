import * as zod from "zod";

import {
  CreateIntakeRunInputBody,
  IntakeFoundOutputBody,
  IntakeResetLinksOutputBody,
  IntakeRowsOutputBody,
  IntakeRun,
  PatchIntakeRunInputBody,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary Find SlipStream v1's database at its default place on each Ready Node
 */
export const GetIntakeFoundQueryParams = zod.object({
  source: zod.enum(["slipstream-v1"]),
});

export const GetIntakeFoundResponse = IntakeFoundOutputBody;

/**
 * @summary Read a database file on a Node, replacing a run that hasn't started bringing in
 */
export const CreateIntakeRunBody = CreateIntakeRunInputBody;

export const CreateIntakeRunResponse = IntakeRun;

/**
 * @summary Get the open Intake run, or the one brought in, with its preview
 */
export const GetCurrentIntakeRunResponse = IntakeRun;

/**
 * @summary Discard a run that hasn't started bringing in, and its snapshot
 */
export const DiscardIntakeRunParams = zod.object({
  id: zod.uuid(),
});

export const DiscardIntakeRunResponse = zod.void();

/**
 * @summary Change a ready run's mappings and which rows come over
 */
export const PatchIntakeRunParams = zod.object({
  id: zod.uuid(),
});

export const PatchIntakeRunBody = PatchIntakeRunInputBody;

export const PatchIntakeRunResponse = IntakeRun;

/**
 * @summary Issue a Reset link to each person the run brought in who wasn't sent one, and email them in the background
 */
export const SendIntakeResetLinksParams = zod.object({
  id: zod.uuid(),
});

export const SendIntakeResetLinksResponse = IntakeResetLinksOutputBody;

/**
 * @summary List a run's rows in pages
 */
export const ListIntakeRowsParams = zod.object({
  id: zod.uuid(),
});

export const listIntakeRowsQueryKindMax = 64;

export const listIntakeRowsQueryAfterMax = 512;

export const listIntakeRowsQueryLimitDefault = 100;
export const listIntakeRowsQueryLimitMax = 500;

export const ListIntakeRowsQueryParams = zod.object({
  kind: zod
    .string()
    .max(listIntakeRowsQueryKindMax)
    .exactOptional()
    .describe("Only rows of this kind"),
  outcome: zod
    .enum(["bring", "stay", "have"])
    .exactOptional()
    .describe("Only rows with this outcome"),
  after: zod
    .string()
    .max(listIntakeRowsQueryAfterMax)
    .exactOptional()
    .describe("The next cursor of the page before"),
  limit: zod.int().min(1).max(listIntakeRowsQueryLimitMax).default(listIntakeRowsQueryLimitDefault),
});

export const ListIntakeRowsResponse = IntakeRowsOutputBody;

/**
 * @summary Start bringing in a ready run; a run already bringing in changes nothing
 */
export const StartIntakeRunParams = zod.object({
  id: zod.uuid(),
});

export const StartIntakeRunResponse = IntakeRun;
