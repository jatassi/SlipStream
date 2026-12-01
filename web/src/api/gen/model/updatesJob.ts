import type { UpdatesJobKind } from "./updatesJobKind.ts";

export interface UpdatesJob {
  kind: UpdatesJobKind;
  /** Such as The Office S02E03 */
  label: string;
  /** The Node it runs on */
  node: string;
}
