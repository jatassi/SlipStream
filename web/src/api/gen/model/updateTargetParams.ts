import type { UpdateTargetUnwanted } from "./updateTargetUnwanted.ts";

export type UpdateTargetParams = {
  /**
   * The remade file count the Admin confirmed from the preview. A save that would remake more is refused with impact_changed
   * @minimum 0
   */
  confirmRemake?: number;
  /**
   * The adjusted Work count the Admin confirmed from the preview. A save that would adjust more is refused with impact_changed
   * @minimum 0
   */
  confirmAdjust?: number;
  /**
   * Return what the change would do and save nothing
   */
  preview?: boolean;
  /**
   * What happens to the files no Target uses after the change
   */
  unwanted?: UpdateTargetUnwanted;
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
