import * as zod from "zod";

import { RelayingRelay } from "../slipStream.schemas.zod.ts";

/**
 * @summary Get a Relay Node's Relay section: what it forwards, its traffic, its listeners and a pending move
 */
export const GetNodeRelayParams = zod.object({
  id: zod.uuid(),
});

export const GetNodeRelayResponse = RelayingRelay;
