/**
 * cantConnect is a Worker that can't connect to the target; straggler is a Worker that hasn't connected to its Controller since an earlier change
 */
export type HandoverAskKind = "cantConnect" | "straggler";
