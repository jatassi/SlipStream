import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";

import { DialogActions } from "../account/dialog-actions";
import type { RequestsDetail, WorksContentType } from "../api/gen/model";
import { approveRequest } from "../api/gen/query/requests/requests";
import { openManualSearch } from "../manual/sheet-state";
import { Button } from "../ui/button";
import { submitErrors, useAppForm } from "../ui/form";
import {
  type ApprovalChoices,
  ApprovalFields,
  keptNone,
  keptPicks,
  startChoices,
  useProfileName,
} from "./approval-fields";
// oxlint-disable-next-line import/max-dependencies -- the form posts the approval and hands by hand to Manual search
import { type ApprovalSearch, leadSentence } from "./approval-words";

const approveForm = z.object({
  reason: z.string().trim().max(200, "Use 200 characters or fewer."),
});

const searchNow: { search: ApprovalSearch } = { search: "now" };

const approvalSearches = ["now", "by-hand"] as const satisfies readonly ApprovalSearch[];

function useApproveForm(detail: RequestsDetail, choices: ApprovalChoices, onClose: () => void) {
  const navigate = useNavigate();
  const picks = keptPicks(detail, choices.removed);
  const { profileId, rootId } = choices.placement;
  const placing = !detail.inLibrary;
  return useAppForm({
    defaultValues: { reason: "" },
    validators: { onSubmit: approveForm },
    onSubmitMeta: searchNow,
    onSubmit: async ({ value, formApi, meta: { search } }) => {
      const { reason } = approveForm.parse(value);
      try {
        const done = await approveRequest(detail.id, {
          picks,
          future: choices.future,
          search,
          ...(picks !== null && reason !== "" && { reason }),
          ...(placing && profileId !== null && { profileId }),
          ...(placing && rootId !== null && { rootId }),
        });
        onClose();
        if (search === "by-hand") {
          await navigate({
            to: "/works/$workId",
            params: { workId: done.workId },
          });
          openManualSearch({
            workId: done.workId,
            scope: { itemIds: done.itemIds },
          });
        }
      } catch (error) {
        formApi.setErrorMap({ onSubmit: submitErrors(error) });
      }
    },
  });
}

function ApproveActions({
  submitting,
  blocked,
  onApprove,
  onPoint,
  onDeny,
}: {
  submitting: boolean;
  blocked: boolean;
  onApprove: (search: ApprovalSearch) => void;
  onPoint: (search: ApprovalSearch) => void;
  onDeny: () => void;
}) {
  const [pressed, setPressed] = useState<ApprovalSearch>("now");
  const byHand = (on: boolean) => () => {
    onPoint(on ? "by-hand" : "now");
  };
  return (
    <DialogActions>
      <Button look="ghost" onClick={onDeny}>
        Deny
      </Button>
      <Button
        disabled={blocked}
        busy={submitting && pressed === "by-hand"}
        onClick={() => {
          setPressed("by-hand");
          onApprove("by-hand");
        }}
        onPointerEnter={byHand(true)}
        onFocus={byHand(true)}
        onPointerLeave={byHand(false)}
        onBlur={byHand(false)}
      >
        Approve and search by hand
      </Button>
      <Button
        look="primary"
        disabled={blocked}
        busy={submitting && pressed === "now"}
        onClick={() => {
          setPressed("now");
          onApprove("now");
        }}
      >
        Approve
      </Button>
    </DialogActions>
  );
}

function useLeads(
  detail: RequestsDetail,
  type: WorksContentType,
  choices: ApprovalChoices,
): { readonly [S in ApprovalSearch]: string } {
  const profile = useProfileName(choices.placement.profileId);
  const facts = {
    type,
    requester: detail.requester?.name ?? null,
    label: detail.label,
    picked: { levels: detail.picks.levels.length, items: detail.picks.items.length },
    trimmed: keptPicks(detail, choices.removed) !== null,
    newWork: detail.inLibrary ? undefined : { profile },
    searchItems: detail.searchItems,
  };
  return { now: leadSentence(facts, "now"), "by-hand": leadSentence(facts, "by-hand") };
}

/** Both leads hold the same cell, so the buttons stay put when the lead follows the pointer. */
function Lead({
  leads,
  pointing,
}: {
  leads: { readonly [S in ApprovalSearch]: string };
  pointing: ApprovalSearch;
}) {
  return (
    <p className="grid text-body text-text">
      {approvalSearches.map((search) => (
        <span
          key={search}
          className={`col-start-1 row-start-1 ${search === pointing ? "" : "invisible"}`}
        >
          {leads[search]}
        </span>
      ))}
    </p>
  );
}

/**
 * The sheet's approval: the lead says what approving does, and follows the
 * approval button the Admin points at or focuses.
 */
export function ApproveForm({
  detail,
  type,
  onDeny,
  onClose,
}: {
  detail: RequestsDetail;
  type: WorksContentType;
  onDeny: () => void;
  onClose: () => void;
}) {
  const [choices, setChoices] = useState(() => startChoices(detail));
  const [pointing, setPointing] = useState<ApprovalSearch>("now");
  const form = useApproveForm(detail, choices, onClose);
  const picks = keptPicks(detail, choices.removed);
  const leads = useLeads(detail, type, choices);
  return (
    <div className="flex flex-col gap-4">
      <form.AppForm>
        <Lead leads={leads} pointing={pointing} />
        <ApprovalFields detail={detail} type={type} choices={choices} onChange={setChoices} />
        {picks !== null && (
          <form.AppField name="reason">
            {(field) => (
              <field.TextArea label="Note on what you left out" description="Optional" rows={2} />
            )}
          </form.AppField>
        )}
        <form.FormAlert />
        <form.Subscribe selector={(state) => state.isSubmitting}>
          {(submitting) => (
            <ApproveActions
              submitting={submitting}
              blocked={keptNone(picks)}
              onApprove={(search) => {
                void form.handleSubmit({ search });
              }}
              onPoint={setPointing}
              onDeny={onDeny}
            />
          )}
        </form.Subscribe>
      </form.AppForm>
    </div>
  );
}
