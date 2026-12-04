import type { RequestsMemberRequest } from "./requestsMemberRequest.ts";
import type { RequestsOpenIn } from "./requestsOpenIn.ts";
import type { RequestsStanding } from "./requestsStanding.ts";
import type { RequestsWorkItem } from "./requestsWorkItem.ts";
import type { RequestsWorkLevel } from "./requestsWorkLevel.ts";
import type { WorksFieldValue } from "./worksFieldValue.ts";
import type { WorksRating } from "./worksRating.ts";

export interface RequestsMemberWork {
  contentType: string;
  /** Each field with its place, as the Content Type describes it; details left out */
  fields: WorksFieldValue[];
  /** The Content Type's Works gain Items, so future means something */
  grows: boolean;
  inLibrary: boolean;
  /** Items in no level */
  items: RequestsWorkItem[];
  key: string;
  label: string;
  levels: RequestsWorkLevel[];
  /** Where you can watch it */
  openIn: RequestsOpenIn[];
  overview: string;
  /**
   * null when the Work has none
   * @nullable
   */
  poster: string | null;
  ratings: WorksRating[];
  /** The Requests naming it that you can see */
  requests: RequestsMemberRequest[];
  standing: RequestsStanding;
  /**
   * null when the Work has none
   * @nullable
   */
  year: number | null;
}
