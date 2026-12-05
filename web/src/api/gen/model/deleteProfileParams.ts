import type { DeleteProfileUnwanted } from "./deleteProfileUnwanted.ts";

export type DeleteProfileParams = {
  /**
   * The Profile of the same Content Type that its Works move to
   */
  moveTo: string;
  /**
   * Return what the change would do and save nothing
   */
  preview?: boolean;
  /**
   * What happens to the files no Target uses after the change
   */
  unwanted?: DeleteProfileUnwanted;
  /**
   * The unwanted file count the Admin confirmed from the preview. A save that would delete more is refused with impact_changed
   * @minimum 0
   */
  confirm?: number;
  /**
   * The made file count the Admin confirmed from the preview. A save that would make more is refused with impact_changed
   * @minimum 0
   */
  confirmMade?: number;
};
