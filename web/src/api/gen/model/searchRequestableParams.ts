export type SearchRequestableParams = {
  /**
   * Leave out to search every Content Type Members can request
   * @maxLength 64
   */
  contentType?: string;
  /**
   * @minLength 1
   * @maxLength 200
   */
  query: string;
};
