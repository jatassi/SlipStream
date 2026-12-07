export interface IntakeFolder {
  contentType: string;
  /** How many of its Works' folders are in the root */
  found: number;
  id: number;
  /** As SlipStream v1 stored it */
  path: string;
  /**
   * The library root its Works go to; null leaves them behind
   * @nullable
   */
  root: string | null;
  works: number;
}
