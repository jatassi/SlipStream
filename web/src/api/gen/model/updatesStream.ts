export interface UpdatesStream {
  /** The Node's name */
  node: string;
  /**
   * How many streams play through it now
   * @minimum 1
   */
  playing: number;
}
