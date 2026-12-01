import type { PreviewRollback409Code } from "./previewRollback409Code.ts";
import type { Problem } from "./problem.ts";
import type { UpdatesRollbackReason } from "./updatesRollbackReason.ts";

export type PreviewRollback409 = Problem & {
  code?: PreviewRollback409Code;
  reason?: UpdatesRollbackReason;
};
