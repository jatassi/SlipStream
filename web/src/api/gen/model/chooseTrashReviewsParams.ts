import type { ChooseTrashReviewsUnwanted } from "./chooseTrashReviewsUnwanted.ts";

export type ChooseTrashReviewsParams = {
  /**
   * Return what the change would do and save nothing
   */
  preview?: boolean;
  /**
   * What happens to the files no Target uses after the change
   */
  unwanted?: ChooseTrashReviewsUnwanted;
  /**
   * The unwanted file count the Admin confirmed from the preview: a save that would delete more is refused with impact_changed
   * @minimum 0
   */
  confirm?: number;
  /**
   * The made file count the Admin confirmed from the preview: a save that would make more is refused with impact_changed
   * @minimum 0
   */
  confirmMade?: number;
};
