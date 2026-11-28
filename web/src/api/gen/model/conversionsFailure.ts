import type { ConversionsFailureClass } from "./conversionsFailureClass.ts";
import type { ConversionsFailureCode } from "./conversionsFailureCode.ts";

export interface ConversionsFailure {
  /** run: it failed on every Node it may try; source: its source file can't be converted as its settings ask */
  class: ConversionsFailureClass;
  /** The fault */
  code: ConversionsFailureCode;
  /** ffmpeg's last lines from its last failed attempt, for Details; empty when no attempt ran */
  detail: string;
  /** The Nodes its counted attempts failed on */
  nodes: string[];
  /** What failed, where, and for a source fault what to change */
  words: string;
}
