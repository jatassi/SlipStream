import type { HandoverAsk } from "./handoverAsk.ts";
import type { HandoverDetails } from "./handoverDetails.ts";
import type { HandoverPreviewCase } from "./handoverPreviewCase.ts";
import type { HandoverRefusal } from "./handoverRefusal.ts";
import type { HandoverTells } from "./handoverTells.ts";

export interface HandoverPreview {
  /** The Workers the Admin must continue without, those that can't connect first, each by name */
  asks: HandoverAsk[];
  /** The size of the library the target receives */
  bytes: number;
  case: HandoverPreviewCase;
  details: HandoverDetails;
  /** About how long the Controller is paused */
  estimateSeconds: number;
  /** Why the Node can't become the Controller; set when case is refused */
  refusal?: HandoverRefusal;
  /** The name of the Controller now */
  self: string;
  /** The name of the Node that becomes the Controller */
  target: string;
  tells: HandoverTells;
}
