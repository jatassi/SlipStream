export interface DenyManyInputBody {
  /**
   * @minItems 1
   * @maxItems 100
   * @nullable
   */
  ids: string[] | null;
  /**
   * @minLength 1
   * @maxLength 200
   */
  reason: string;
}
