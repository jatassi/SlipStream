export interface IntakeFolderChoice {
  id: number;
  /**
   * A library root of the folder's kind; null leaves its Works behind
   * @nullable
   */
  root: string | null;
}
