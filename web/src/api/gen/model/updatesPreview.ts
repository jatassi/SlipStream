import type { UpdatesDockerWorker } from "./updatesDockerWorker.ts";
import type { UpdatesJob } from "./updatesJob.ts";
import type { UpdatesStream } from "./updatesStream.ts";

export interface UpdatesPreview {
  /** Each Docker Worker to update by hand */
  dockerWorkers: UpdatesDockerWorker[];
  /** The jobs running now, which finish or stop before the restart */
  stops: UpdatesJob[];
  /** Each restarting Node that streams play through */
  streams: UpdatesStream[];
  /** The version Update now installs */
  version: string;
}
