export interface UpdatesDockerWorker {
  name: string;
  /** The image to pull, such as ghcr.io/jatassi/slipstream:2.5.0 */
  pull: string;
}
