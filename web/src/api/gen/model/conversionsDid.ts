import type { ConversionsDidAddedItem } from "./conversionsDidAddedItem.ts";
import type { ConversionsDidContainer } from "./conversionsDidContainer.ts";
import type { ConversionsDidStaysItem } from "./conversionsDidStaysItem.ts";

export interface ConversionsDid {
  added: ConversionsDidAddedItem[];
  container: ConversionsDidContainer;
  containerChanged: boolean;
  /** It converted Dolby Vision Profile 7 to Profile 8.1 */
  dolbyVision: boolean;
  /**
   * The commentary tracks it dropped
   * @minimum 0
   */
  droppedCommentary: number;
  /** The ISO 639 codes of the audio languages it dropped */
  droppedLanguages: string[];
  /** Why it stayed MKV when MP4 was chosen */
  stays: ConversionsDidStaysItem[];
}
