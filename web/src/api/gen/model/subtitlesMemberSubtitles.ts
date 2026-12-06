import type { SubtitlesMemberSubtitleItem } from "./subtitlesMemberSubtitleItem.ts";

export interface SubtitlesMemberSubtitles {
  /** Its Playable Items */
  items: SubtitlesMemberSubtitleItem[];
  /**
   * Your subtitle reports left today; null for an Admin
   * @nullable
   */
  left: number | null;
  /** Subtitle reports are off */
  off: boolean;
  /**
   * When your count of today's reports starts again; null for an Admin
   * @nullable
   */
  resets: string | null;
}
