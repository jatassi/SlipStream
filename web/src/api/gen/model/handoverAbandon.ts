export interface HandoverAbandon {
  /** The Admin may finish the change without the other machine */
  offered: boolean;
  /** When this machine last heard from the other */
  since: string;
}
