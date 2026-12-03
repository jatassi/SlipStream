import * as zod from "zod";

import {
  AbandonInputBody,
  HandoverPreview,
  HandoverProgress,
  HandoverStarted,
  StartInputBody,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary Get the progress of the Controller change running on this Node. A Member gets its stage and when the pause should end
 */
export const GetHandoverResponse = HandoverProgress;

/**
 * @summary Finish the Controller change without the other machine, once it has been out of reach for the whole wait. This machine restarts as the Controller
 */
export const AbandonHandoverBody = AbandonInputBody;

export const AbandonHandoverResponse = zod.void();

/**
 * @summary Cancel the Controller change before it commits. The Controller restarts as it was
 */
export const CancelHandoverResponse = zod.void();

/**
 * @summary Make a Worker the Controller. The Controller pauses and restarts to copy the library to it
 */
export const StartHandoverParams = zod.object({
  id: zod.uuid(),
});

export const StartHandoverBody = StartInputBody;

export const StartHandoverResponse = HandoverStarted;

/**
 * @summary Check whether a Worker can become the Controller, and what changes if it does
 */
export const GetHandoverPreviewParams = zod.object({
  id: zod.uuid(),
});

export const GetHandoverPreviewResponse = HandoverPreview;
