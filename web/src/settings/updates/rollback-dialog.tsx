import { useQuery } from "@tanstack/react-query";
import { useNavigate, useRouteContext } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { sentenceOf } from "../../api/errors";
import type { UpdatesLost, UpdatesRollbackPreview } from "../../api/gen/model";
import { getStatus } from "../../api/gen/query/system/system";
import {
  getPreviewRollbackQueryKey,
  getUpdates,
  previewRollback,
  rollBack,
} from "../../api/gen/query/updates/updates";
import { countWords } from "../../format";
import { RestartingStep } from "../../restore/restarting-step";
import { markRestored } from "../../session/session";
// oxlint-disable-next-line import/max-dependencies -- the dialog reads its preview, starts the rollback and follows the restart to sign-in
import { pollInterval } from "../../shell/restart/restart-state";
import { Button } from "../../ui/button";
import { type Clock, useClock } from "../../ui/clock";
import { ConfirmDialog } from "../../ui/confirm-dialog";
import { Data } from "../../ui/data";
import { Dialog } from "../../ui/dialog";
import { SignalLine } from "../../ui/signal-line";
import { Spinner } from "../../ui/spinner";
import { whenWords } from "../../ui/time-words";

function lostWords({ grabs, imports }: UpdatesLost): string {
  const counted = [
    ...(grabs > 0 ? [countWords(grabs, { one: "Grab", many: "Grabs" })] : []),
    ...(imports > 0 ? [countWords(imports, { one: "Import", many: "Imports" })] : []),
  ];
  return counted.length === 0
    ? "Everything since then is lost."
    : `Everything since then is lost, including ${counted.join(" and ")}.`;
}

function Costs({ preview, clock }: { preview: UpdatesRollbackPreview; clock: Clock }) {
  const { version, backup, lost, dockerWorkers } = preview;
  return (
    <>
      <p>
        SlipStream restores the Backup taken before the update{" "}
        {whenWords(backup.takenAt, "at", clock)}. {lostWords(lost)} Settings go back to what they
        were in that Backup. Files already on disk stay where they are.
      </p>
      <p>
        Before it starts, SlipStream takes a Backup of the library as it is now, so you can go back
        to it.
      </p>
      <div className="flex flex-col gap-1">
        <p>Afterwards:</p>
        <ul className="flex list-disc flex-col gap-1 pl-5">
          <li>
            SlipStream runs Reconciling. Searches and removals wait until every Node is on {version}{" "}
            and SlipStream has checked the torrents and files on it.
          </li>
          {dockerWorkers.map((worker) => (
            <li key={worker.name}>
              {worker.name} runs in Docker. Pull <Data>{worker.pull}</Data> on it and recreate the
              container, or Reconciling waits for it.
            </li>
          ))}
          <li>The API key changes. Copy the new one into every app that uses it.</li>
          <li>Everyone is signed out, including you.</li>
        </ul>
      </div>
    </>
  );
}

function Restarting({ before }: { before: string }) {
  const { queryClient } = useRouteContext({ from: "/_app" });
  const navigate = useNavigate();
  return (
    <RestartingStep
      before={before}
      onBack={() => {
        markRestored(queryClient);
        void navigate({ to: "/sign-in" });
      }}
    />
  );
}

// Finishing jobs can outlast the restart wait's limit, so the wait starts
// once the run reaches its restart or the Node stops responding.
function Following({
  before,
  version,
  onClose,
}: {
  before: string;
  version: string;
  onClose: () => void;
}) {
  const updates = useQuery({
    queryKey: ["rollback-run", before],
    queryFn: ({ signal }) => getUpdates({ signal }),
    refetchInterval: pollInterval,
    retry: false,
    gcTime: 0,
  });
  const restarting =
    updates.isError || updates.data?.run?.steps.some(({ step }) => step === "restart") === true;
  if (restarting) {
    return <Restarting before={before} />;
  }
  if (updates.data?.run === null) {
    return (
      <div className="flex flex-col items-start gap-3">
        <SignalLine tone="fail" announce>
          The rollback stopped before SlipStream restarted. Your library didn&apos;t change.
        </SignalLine>
        <Button onClick={onClose}>Close</Button>
      </div>
    );
  }
  return (
    <output className="flex items-center gap-2 text-ink-1">
      <Spinner className="size-4 text-ink-2" />
      SlipStream is waiting for running jobs to finish. Then it restarts on {version}.
    </output>
  );
}

type Started = { readonly before: string; readonly version: string };

async function begin(version: string, typed: string): Promise<Started> {
  try {
    const { startedAt } = await getStatus();
    await rollBack({ version, typed });
    return { before: startedAt, version };
  } catch (error) {
    throw new Error(sentenceOf(error), { cause: error });
  }
}

type Open = { open: boolean; onOpenChange: (open: boolean) => void };

function Asking({
  open,
  onOpenChange,
  onStarted,
}: Open & { onStarted: (started: Started) => void }) {
  const clock = useClock();
  const started = useRef(false);
  const preview = useQuery({
    queryKey: getPreviewRollbackQueryKey(),
    queryFn: ({ signal }) => previewRollback({ signal }),
    enabled: open,
    gcTime: 0,
    retry: false,
  });
  const version = preview.data?.version;
  return (
    <ConfirmDialog
      title={version === undefined ? "Roll back?" : `Roll back to ${version}?`}
      confirmLabel="Roll back"
      look="fail"
      confirmDisabled={version === undefined}
      {...(version !== undefined && {
        typed: { label: `Type ${version} to confirm`, value: version },
      })}
      open={open}
      onOpenChange={(next) => {
        if (!started.current) {
          onOpenChange(next);
        }
      }}
      onConfirm={async (typed) => {
        if (version === undefined) {
          return;
        }
        const begun = await begin(version, typed);
        started.current = true;
        onStarted(begun);
      }}
    >
      {preview.isPending && <Spinner label="Checking what the rollback restores" />}
      {preview.isError && (
        <SignalLine tone="fail" announce>
          {sentenceOf(preview.error)}
        </SignalLine>
      )}
      {preview.data !== undefined && <Costs preview={preview.data} clock={clock} />}
    </ConfirmDialog>
  );
}

/**
 * Roll back: the preview's costs, the version typed to confirm, then the
 * wait across the restart, which ends at sign-in because the restore ends
 * every session.
 */
export function RollbackDialog({ open, onOpenChange }: Open) {
  const [started, setStarted] = useState<Started | null>(null);
  const holdSession = useRouteContext({
    from: "__root__",
    select: (context) => context.holdSession,
  });
  useEffect(() => (started === null ? undefined : holdSession()), [started, holdSession]);
  if (started === null) {
    return <Asking open={open} onOpenChange={onOpenChange} onStarted={setStarted} />;
  }
  const close = () => {
    setStarted(null);
    onOpenChange(false);
  };
  return (
    <Dialog
      title={`Rolling back to ${started.version}`}
      open={open}
      onOpenChange={(next) => {
        if (!next) {
          close();
        }
      }}
    >
      <Following before={started.before} version={started.version} onClose={close} />
    </Dialog>
  );
}
