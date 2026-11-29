import type { UpdatesJob } from "./updatesJob.ts";
import type { UpdatesStream } from "./updatesStream.ts";

export interface UpdatesPreview {
  /** The jobs running now, which finish or stop before the restart */
  stops: UpdatesJob[];
  /** Each restarting Node that is playing to someone */
  streams: UpdatesStream[];
  /** The version Update now installs */
  version: string;
}
