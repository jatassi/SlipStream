export interface MakeRequestInputBody {
  /** @maxLength 64 */
  contentType: string;
  /** Also request the Items a refresh adds */
  future?: boolean;
  /**
   * Item keys to request on their own. With no levels and no Items the Request is the whole Work, for a Content Type whose Works have one Item
   * @maxItems 10000
   * @nullable
   */
  items?: string[] | null;
  /** @maxLength 200 */
  key: string;
  /**
   * Level keys to request whole
   * @maxItems 1000
   * @nullable
   */
  levels?: string[] | null;
  /**
   * A note for the Admins
   * @maxLength 200
   */
  note?: string;
}
