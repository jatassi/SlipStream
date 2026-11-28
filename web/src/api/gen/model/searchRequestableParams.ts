export type SearchRequestableParams = {
  /**
   * @maxLength 64
   */
  contentType: string;
  /**
   * @minLength 1
   * @maxLength 200
   */
  query: string;
};
