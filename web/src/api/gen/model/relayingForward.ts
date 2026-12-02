import type { RelayingForwardTransport } from "./relayingForwardTransport.ts";

export interface RelayingForward {
  exposure: string;
  /** Bytes per second from players, now */
  inBps: number;
  /** The route's name, as Remote access shows it */
  label: string;
  /** Connections open now */
  open: number;
  /** Bytes per second to players, now */
  outBps: number;
  publicPort: number;
  /** The Node it forwards to */
  target: string;
  transport: RelayingForwardTransport;
}
