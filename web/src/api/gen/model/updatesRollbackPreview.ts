import type { UpdatesBackup } from "./updatesBackup.ts";
import type { UpdatesDockerWorker } from "./updatesDockerWorker.ts";
import type { UpdatesLost } from "./updatesLost.ts";

export interface UpdatesRollbackPreview {
  /** The Backup it restores */
  backup: UpdatesBackup;
  /** Each Docker Worker to go back by hand */
  dockerWorkers: UpdatesDockerWorker[];
  /** The Grabs and Imports since the Backup, which the rollback undoes */
  lost: UpdatesLost;
  /** The version Roll back returns to */
  version: string;
}
