export interface UpdatesDockerWorker {
  name: string;
  /** The command that pulls the old image */
  pull: string;
}
