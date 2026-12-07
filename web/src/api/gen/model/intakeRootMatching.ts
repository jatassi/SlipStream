export interface IntakeRootMatching {
  /** The root's first comparison after the run finished */
  compared: boolean;
  contentType: string;
  /** The root in words, such as Movies library root on den */
  label: string;
  /** Of them, those with files */
  matched: number;
  path: string;
  root: string;
  /** The Node the comparison waits for while it isn't Ready */
  waiting?: string;
  /** Works brought in to the root */
  works: number;
}
