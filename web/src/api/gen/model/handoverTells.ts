import type { HandoverMailTell } from "./handoverMailTell.ts";

export interface HandoverTells {
  /** The certificate file path the target can't open */
  certificateFiles?: string;
  /** The mail server the target can't reach; absent when it can or none is set */
  mail?: HandoverMailTell;
  /** The names of the Workers that are offline */
  offline: string[];
  /** Every Backup destination is on the target */
  onlyOnTarget: boolean;
  /** The version Roll back offers now, which the change stops offering */
  rollback?: string;
  /** The two machines' clocks differ and no time zone is set, so the start needs one */
  timeZone: boolean;
}
