export interface StartInputBody {
  /**
   * The ids of the Workers the Admin continues without
   * @maxItems 31
   */
  continueWithout: string[];
  /**
   * The time zone's name, such as Europe/London; empty keeps the Controller's clock. Required when the preview's tells.timeZone is true
   * @maxLength 64
   */
  timeZone?: string;
}
