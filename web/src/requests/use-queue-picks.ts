import { Cancel01Icon, CheckmarkCircle02Icon, Delete02Icon } from "@hugeicons/core-free-icons";
import { useState } from "react";

import type { RequestsAdminRequest, RequestsOutcomes } from "../api/gen/model";
import { approveRequests, deleteRequests } from "../api/gen/query/requests/requests";
import { sentenceOf } from "../api/errors";
import type { BulkBarAction } from "../ui/bulk-bar";
import { noPicks, pickedOf, toggle, toggleAll } from "../ui/picks";
import { toast } from "../ui/toast";
import { type BatchAction, batchFailed, batchWords } from "./words";

const plain = { icon: undefined, busy: false, danger: false, secondary: false, unavailable: false };

type Send = (ids: string[]) => Promise<RequestsOutcomes>;

/** Runs a batch over ids, toasting how each went, or why it was refused. */
function useBatch(onDone: () => void) {
  const [running, setRunning] = useState<BatchAction>();
  const run = async (action: BatchAction, send: Send, ids: string[]) => {
    setRunning(action);
    try {
      const { results } = await send(ids);
      toast(batchWords(action, results), { kind: batchFailed(action, results) ? "fail" : "done" });
      onDone();
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    } finally {
      setRunning(undefined);
    }
  };
  return { running, run };
}

/** Approve, Deny and Delete on Pending; Delete on every other view. */
function useActions(
  picked: readonly RequestsAdminRequest[],
  pending: boolean,
  onDeny: (ids: string[]) => void,
  onDone: () => void,
): readonly BulkBarAction[] {
  const { running, run } = useBatch(onDone);
  const ids = picked.map(({ id }) => id);
  const action = (label: string, icon: BulkBarAction["icon"], kind: BatchAction, send: Send) => ({
    ...plain,
    label,
    icon,
    busy: running === kind,
    onSelect: () => {
      void run(kind, send, ids);
    },
  });
  const remove = {
    ...action("Delete", Delete02Icon, "delete", (all) => deleteRequests({ ids: all })),
    danger: true,
  };
  if (picked.length === 0) {
    return [];
  }
  return pending
    ? [
        action("Approve", CheckmarkCircle02Icon, "approve", (all) => approveRequests({ ids: all })),
        {
          ...plain,
          label: "Deny…",
          icon: Cancel01Icon,
          onSelect: () => {
            onDeny(ids);
          },
        },
        remove,
      ]
    : [remove];
}

/** The view's Requests picked for a batch, what the batch can do, and the Requests a Deny asks a reason for. */
export function useQueuePicks(rows: readonly RequestsAdminRequest[], pending: boolean) {
  const [picks, setPicks] = useState(noPicks);
  const [denying, setDenying] = useState<readonly string[]>([]);
  const order = rows.map(({ id }) => id);
  const picked = pickedOf(picks, rows);
  const clear = () => {
    setPicks(noPicks);
  };
  return {
    picked,
    has: (id: string) => picks.ids.has(id),
    toggle: (id: string, range: boolean) => {
      setPicks((current) => toggle(current, id, order, range));
    },
    toggleAll: () => {
      setPicks((current) => toggleAll(current, order));
    },
    clear,
    actions: useActions(picked, pending, setDenying, clear),
    denying,
    stopDenying: () => {
      setDenying([]);
    },
    denied: () => {
      setDenying([]);
      clear();
    },
  };
}

export type QueuePicks = ReturnType<typeof useQueuePicks>;
