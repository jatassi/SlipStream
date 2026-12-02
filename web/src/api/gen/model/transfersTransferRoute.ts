/**
 * Which Node opens its lanes, node_link when they run over the Node link, or relay when they run through the Relay Node; absent unless it's first in line
 */
export type TransfersTransferRoute = "receiver_dials" | "sender_dials" | "node_link" | "relay";
