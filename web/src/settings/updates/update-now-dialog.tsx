import { useQuery } from "@tanstack/react-query";

import { sentenceOf } from "../../api/errors";
import type { UpdatesJobKind, UpdatesPreview } from "../../api/gen/model";
import {
  getPreviewUpdateQueryKey,
  installUpdate,
  previewUpdate,
} from "../../api/gen/query/updates/updates";
import { countWords } from "../../format";
import { ConfirmDialog } from "../../ui/confirm-dialog";
import { Data } from "../../ui/data";
import { List, ListRow } from "../../ui/list";
import { SignalLine } from "../../ui/signal-line";
import { Spinner } from "../../ui/spinner";

const kindWords: Record<UpdatesJobKind, string> = {
  search: "Search",
  import: "Import",
  move: "Move",
  transfer: "Transfer",
  conversion: "Conversion",
  "subtitle-search": "Subtitle search",
  task: "Task",
  intake: "Bring in",
};

const streams = { one: "stream is", many: "streams are" };

const listed = new Intl.ListFormat("en", { type: "conjunction" });

function Stops({ preview }: { preview: UpdatesPreview }) {
  const { version, dockerWorkers } = preview;
  const nodes =
    dockerWorkers.length === 0
      ? "every Node"
      : `every Node except ${listed.format(dockerWorkers.map(({ name }) => name))}`;
  return (
    <>
      <p>
        SlipStream installs {version} on {nodes} and restarts each one. If a Node doesn&apos;t pass
        its start-up check, it goes back to the version it had.
      </p>
      {dockerWorkers.map((worker) => (
        <p key={worker.name}>
          {worker.name} runs in Docker. Pull <Data>{worker.pull}</Data> on it and recreate the
          container.
        </p>
      ))}
      {preview.stops.length === 0 ? (
        <p>No jobs are running, so nothing has to stop.</p>
      ) : (
        <>
          <p>
            SlipStream waits for these jobs to finish before it restarts. A job that takes too long
            stops and starts again after the update.
          </p>
          <List label="Jobs running now">
            {preview.stops.map((job) => (
              <ListRow
                key={`${job.kind} ${job.node} ${job.label}`}
                title={job.label}
                meta={`${kindWords[job.kind]} on ${job.node}`}
              />
            ))}
          </List>
        </>
      )}
      {preview.streams.map((stream) => (
        <p key={stream.node}>
          Playback through {stream.node} stops for about a minute while it restarts.{" "}
          {countWords(stream.playing, streams)} playing.
        </p>
      ))}
    </>
  );
}

/** Update now: what the update stops, then the install once confirmed. The run's progress shows on the section. */
export function UpdateNowDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const preview = useQuery({
    queryKey: getPreviewUpdateQueryKey(),
    queryFn: ({ signal }) => previewUpdate({ signal }),
    enabled: open,
    gcTime: 0,
    retry: false,
  });
  return (
    <ConfirmDialog
      title={preview.data === undefined ? "Update now?" : `Update to ${preview.data.version}?`}
      confirmLabel="Update now"
      confirmDisabled={preview.data === undefined}
      open={open}
      onOpenChange={onOpenChange}
      onConfirm={async () => {
        if (preview.data === undefined) {
          return;
        }
        try {
          await installUpdate({ version: preview.data.version });
        } catch (error) {
          throw new Error(sentenceOf(error), { cause: error });
        }
      }}
    >
      {preview.isPending && <Spinner label="Checking what the update stops" />}
      {preview.isError && (
        <SignalLine tone="fail" announce>
          {sentenceOf(preview.error)}
        </SignalLine>
      )}
      {preview.data !== undefined && <Stops preview={preview.data} />}
    </ConfirmDialog>
  );
}
