import type { TrashMark } from "../api/gen/model";
import { useGetTrashGuidesSuspense } from "../api/gen/query/trash/trash";
import { Button } from "../ui/button";
import { Tray } from "../ui/tray";
import { CheckSettings } from "./check-settings";
import { TrashLead, TrashMachinery } from "./lead";
import { useMarkName, useMarks } from "./marks";
import { TrackedTray } from "./tracked";
import { useSectionDialogs } from "./use-section";

/**
 * Settings' TRaSH Guides section: the lead and its action, the tracked
 * Targets, Custom Formats and file names, the check's settings, then the
 * machinery under Details.
 */
export function TrashGuidesSection() {
  const status = useGetTrashGuidesSuspense().data;
  const marks = useMarks();
  const nameOf = useMarkName();
  const { types, typeName, actions, add, fileNames, review, dialogs } = useSectionDialogs();
  const of = (kind: TrashMark["kind"]) => marks.filter((mark) => mark.kind === kind);
  const offer = types.length > 0;
  return (
    <>
      <Tray title="TRaSH Guides">
        <TrashLead status={status} typeName={typeName} onReview={review} onAdd={add} />
      </Tray>
      <TrackedTray
        title="Targets"
        marks={of("target")}
        nameOf={nameOf}
        actions={actions}
        action={
          offer && (
            <Button
              size="small"
              icon="plus"
              onClick={() => {
                add();
              }}
            >
              Add a Target from TRaSH Guides
            </Button>
          )
        }
      />
      <TrackedTray title="Custom Formats" marks={of("format")} nameOf={nameOf} actions={actions} />
      <TrackedTray
        title="File names"
        marks={of("naming")}
        nameOf={nameOf}
        actions={actions}
        action={
          offer && (
            <Button
              size="small"
              onClick={() => {
                fileNames();
              }}
            >
              Use TRaSH Guides&apos; file names
            </Button>
          )
        }
      />
      <CheckSettings />
      <TrashMachinery status={status} marks={marks} nameOf={nameOf} />
      {dialogs}
    </>
  );
}
