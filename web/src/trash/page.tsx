import type { ReactNode } from "react";

import type { TrashMark } from "../api/gen/model";
import { useGetTrashGuidesSuspense } from "../api/gen/query/trash/trash";
import { Button } from "../ui/button";
import { Tray } from "../ui/tray";
import { CheckSettings } from "./check-settings";
import { LastUpdate } from "./last-update";
import { TrashLead, useLead } from "./lead";
import { TrashMachinery } from "./machinery";
import { useMarkName, useMarks } from "./marks";
// oxlint-disable-next-line import/max-dependencies -- the section lays out each of its trays
import { NewChoices, TrackedTray } from "./tracked";
import { useSectionDialogs } from "./use-section";

/** A tray's action, shown while some enabled Content Type reads TRaSH Guides. */
function Offer({
  shown,
  icon,
  onClick,
  children,
}: {
  shown: boolean;
  icon?: "plus";
  onClick: () => void;
  children: ReactNode;
}) {
  return shown ? (
    <Button
      size="small"
      {...(icon && { icon })}
      onClick={() => {
        onClick();
      }}
    >
      {children}
    </Button>
  ) : null;
}

/**
 * Settings' TRaSH Guides section: the lead and its action, the last
 * update, new Custom Formats, the tracked Targets, Custom Formats and file
 * names, the check's settings, then the machinery under Details.
 */
export function TrashGuidesSection() {
  const status = useGetTrashGuidesSuspense().data;
  const marks = useMarks();
  const nameOf = useMarkName();
  const { types, typeName, actions, add, fileNames, review, dialogs } = useSectionDialogs();
  const of = (kind: TrashMark["kind"]) => marks.filter((mark) => mark.kind === kind);
  const offer = types.length > 0;
  const lead = useLead(status, typeName);
  return (
    <>
      <Tray title="TRaSH Guides">
        <TrashLead lead={lead} onReview={review} onAdd={add} />
      </Tray>
      <LastUpdate />
      <NewChoices count={status.newChoices} marks={of("target")} nameOf={nameOf} />
      <TrackedTray
        title="Targets"
        marks={of("target")}
        nameOf={nameOf}
        actions={actions}
        action={
          <Offer shown={offer} icon="plus" onClick={add}>
            Add a Target from TRaSH Guides
          </Offer>
        }
      />
      <TrackedTray title="Custom Formats" marks={of("format")} nameOf={nameOf} actions={actions} />
      <TrackedTray
        title="File names"
        marks={of("naming")}
        nameOf={nameOf}
        actions={actions}
        action={
          <Offer shown={offer} onClick={fileNames}>
            Use TRaSH Guides&apos; file names
          </Offer>
        }
      />
      <CheckSettings status={status} offered={lead.action === "check"} />
      <TrashMachinery status={status} marks={marks} nameOf={nameOf} />
      {dialogs}
    </>
  );
}
