import { useState } from "react";

import type { IntakeFolder, IntakeRun } from "../../api/gen/model";
import { patchIntakeRun } from "../../api/gen/query/intake/intake";
import { useListNodesSuspense } from "../../api/gen/query/nodes/nodes";
import { useListRootsSuspense } from "../../api/gen/query/roots/roots";
import { useListProfilesSuspense } from "../../api/gen/query/targets/targets";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { startRun } from "../../intake/run";
import { counted, leadWords, nounOf } from "../../intake/words";
import { LibraryRootDialog } from "../../roots/root-dialog";
// oxlint-disable-next-line import/max-dependencies -- the preview edits every mapping a run has
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { useClock } from "../../ui/clock";
import { Data } from "../../ui/data";
import { Section } from "../../ui/section";
import { Select } from "../../ui/select";
import { whenWords } from "../../ui/time-words";
import { StepFooter, type StepNav } from "./frame";
import { V1People } from "./v1-people";
import { V1Integrations, V1StaysBehind } from "./v1-rows";
import { Failure, type Patch, useSaving } from "./v1-saving";

const folders = { one: "folder", many: "folders" };

function BringIn({ run }: { run: IntakeRun }) {
  const clock = useClock();
  const attempt = useAttempt(() => startRun(run.id));
  return (
    <div className="flex flex-col items-start gap-2">
      <Button look="primary" busy={attempt.busy} onClick={attempt.run}>
        Bring in
      </Button>
      {run.snapshotAt !== undefined && (
        <p className="text-small text-muted">
          Read from SlipStream v1 {whenWords(run.snapshotAt, "at", clock)}. Changes made in
          SlipStream v1 after that stay behind.
        </p>
      )}
      {attempt.failure}
    </div>
  );
}

function GoesTo({ folder, goTo }: { folder: IntakeFolder; goTo: (root: string | null) => void }) {
  const { roots } = useListRootsSuspense().data;
  const { nodes } = useListNodesSuspense().data;
  const nodeName = (id: string) => nodes.find((node) => node.id === id)?.name ?? id;
  return (
    <Select
      label="Goes to"
      value={folder.root ?? ""}
      options={[
        ...roots
          .filter((root) => root.contentType === folder.contentType)
          .map((root) => ({ value: root.id, label: `${root.path} on ${nodeName(root.nodeId)}` })),
        { value: "", label: "Nowhere, leave these behind" },
      ]}
      onValueChange={(value) => {
        goTo(value === "" ? null : value);
      }}
    />
  );
}

function FolderRow({ folder, run, save }: { folder: IntakeFolder; run: IntakeRun; save: Patch }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const { roots } = useListRootsSuspense().data;
  const [adding, setAdding] = useState(false);
  const root = roots.find((candidate) => candidate.id === folder.root);
  const goTo = (to: string | null) => void save({ folders: [{ id: folder.id, root: to }] });
  return (
    <li className="flex flex-col gap-2 px-4 py-3">
      <p>
        <Data>{folder.path}</Data>,{" "}
        {counted(folder.works, nounOf(`work:${folder.contentType}`, types))}.
        {root !== undefined && (
          <>
            {" "}
            {counted(folder.found, folders)} found in <Data>{root.path}</Data>.
          </>
        )}
      </p>
      <div className="flex flex-wrap items-end gap-2">
        <GoesTo folder={folder} goTo={goTo} />
        <Button
          size="small"
          onClick={() => {
            setAdding(true);
          }}
        >
          Add a library root
        </Button>
      </div>
      <LibraryRootDialog
        open={adding}
        onOpenChange={setAdding}
        contentType={folder.contentType}
        place={{ nodeId: run.node, path: folder.path }}
        onSaved={(made) => {
          goTo(made.id);
        }}
      />
    </li>
  );
}

function Folders({ run, patch }: { run: IntakeRun; patch: Patch }) {
  const { failure, save } = useSaving(patch);
  if (run.folders.length === 0) {
    return null;
  }
  return (
    <Section title="Library folders">
      <ul
        aria-label="Library folders"
        className="divide-y divide-line rounded-card bg-lift-content"
      >
        {run.folders.map((folder) => (
          <FolderRow key={folder.id} folder={folder} run={run} save={save} />
        ))}
      </ul>
      <Failure failure={failure} />
    </Section>
  );
}

function Profiles({ run, patch }: { run: IntakeRun; patch: Patch }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const { profiles } = useListProfilesSuspense().data;
  const { failure, save } = useSaving(patch);
  if (run.profiles.length === 0) {
    return null;
  }
  return (
    <Section title="Profiles">
      <ul aria-label="Profiles" className="divide-y divide-line rounded-card bg-lift-content">
        {run.profiles.map((profile) => (
          <li key={profile.id} className="flex flex-col gap-2 px-4 py-3">
            <p>
              {profile.name}, {counted(profile.works, nounOf(`work:${profile.contentType}`, types))}
            </p>
            <Select
              label="Becomes"
              value={profile.profile ?? ""}
              options={profiles
                .filter((candidate) => candidate.contentType === profile.contentType)
                .map((candidate) => ({ value: candidate.id, label: candidate.name }))}
              onValueChange={(value) =>
                void save({ profiles: [{ id: profile.id, profile: value }] })
              }
            />
          </li>
        ))}
      </ul>
      <Failure failure={failure} />
    </Section>
  );
}

/** What comes over and what stays behind, with every mapping the Admin can change before Bring in. */
export function V1Preview({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const patch: Patch = (body) => patchIntakeRun(run.id, body);
  return (
    <>
      <p>{leadWords(run.counts, types)}</p>
      <BringIn run={run} />
      <Folders run={run} patch={patch} />
      <Profiles run={run} patch={patch} />
      <V1People run={run} patch={patch} />
      <V1Integrations run={run} patch={patch} />
      <V1StaysBehind run={run} />
      <StepFooter nav={nav} primary={false} />
    </>
  );
}
