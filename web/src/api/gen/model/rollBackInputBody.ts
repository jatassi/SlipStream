export interface RollBackInputBody {
  /**
   * The version as the Admin typed it to confirm
   * @maxLength 64
   */
  typed: string;
  /**
   * The version the preview showed, such as 2.5.0
   * @minLength 1
   * @maxLength 64
   */
  version: string;
}
