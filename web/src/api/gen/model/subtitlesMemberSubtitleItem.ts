import type { SubtitlesMemberSubtitleLanguage } from "./subtitlesMemberSubtitleLanguage.ts";

export interface SubtitlesMemberSubtitleItem {
  key: string;
  /** The languages a file of it wants, in Profile order */
  languages: SubtitlesMemberSubtitleLanguage[];
}
