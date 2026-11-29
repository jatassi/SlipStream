import type { UpdatesSpanKind } from "./updatesSpanKind.ts";

export interface UpdatesNoteSpan {
  /** A link's https address */
  href?: string;
  kind: UpdatesSpanKind;
  text: string;
}
