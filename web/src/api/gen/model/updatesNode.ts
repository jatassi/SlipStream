import type { UpdatesNodeInstall } from "./updatesNodeInstall.ts";
import type { UpdatesNodeRow } from "./updatesNodeRow.ts";

export interface UpdatesNode {
  /** Such as amd64; left out before it first connects */
  arch?: string;
  id: string;
  /** How it was installed; left out before it first connects */
  install?: UpdatesNodeInstall;
  name: string;
  /** Such as windows; left out before it first connects */
  os?: string;
  /** Where its update stands */
  row: UpdatesNodeRow;
  /**
   * Its version; null before it first connects
   * @nullable
   */
  version: string | null;
}
