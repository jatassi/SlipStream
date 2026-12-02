export interface NodesRelaying {
  /** Bytes per second from players, now */
  inBps: number;
  /** Connections open through it now */
  open: number;
  /** Bytes per second to players, now */
  outBps: number;
}
