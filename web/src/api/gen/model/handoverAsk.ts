import type { HandoverAskKind } from "./handoverAskKind.ts";

export interface HandoverAsk {
  /** cantConnect is a Worker that can't connect to the target; straggler is a Worker that hasn't connected to its Controller since an earlier change */
  kind: HandoverAskKind;
  name: string;
  nodeId: string;
}
