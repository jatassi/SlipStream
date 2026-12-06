import type { SubtitlesSubtitleReportBodyProblem } from "./subtitlesSubtitleReportBodyProblem.ts";

export interface SubtitlesSubtitleReportBody {
  /** @maxLength 64 */
  contentType: string;
  forced: boolean;
  /** @maxLength 200 */
  itemKey: string;
  /**
   * Its language code, such as en or pt-BR
   * @maxLength 64
   */
  language: string;
  /** @maxLength 200 */
  note?: string;
  problem: SubtitlesSubtitleReportBodyProblem;
  /** @maxLength 200 */
  workKey: string;
}
