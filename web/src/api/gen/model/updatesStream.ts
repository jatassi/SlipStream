export interface UpdatesStream {
  /** The Node's name */
  node: string;
  /**
   * How many people it plays to
   * @minimum 1
   */
  playing: number;
}
