import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";

import type { RequestsMemberRequest } from "../api/gen/model";
import {
  getGetMemberWorkQueryKey,
  getListMyRequestsQueryKey,
  getMemberWork,
  listMyRequests,
} from "../api/gen/query/requests/requests";
import { toast } from "../ui/toast";

const available = { scope: "mine", view: "available", sort: "recently-available" } as const;

const openedAt = Date.now();
const shown = new Set<string>();

const isNew = (row: RequestsMemberRequest) =>
  row.availableAt !== null && Date.parse(row.availableAt) > openedAt && !shown.has(row.id);

/**
 * Raises a toast for each Request that became Available since the tab opened,
 * once. The portal layout holds the Available list, which live updates keep
 * fresh, so the toast shows on every portal page.
 */
export function ReadyToast() {
  const rows = useQuery({
    queryKey: getListMyRequestsQueryKey(available),
    queryFn: ({ signal }) => listMyRequests(available, { signal }),
  }).data?.rows;
  const ready = (rows ?? []).filter((row) => isNew(row));
  const [only] = ready;
  if (ready.length === 1 && only !== undefined) {
    return <OneReady key={only.id} row={only} />;
  }
  if (ready.length > 1) {
    return <ManyReady rows={ready} />;
  }
  return null;
}

// The Work is in the library once its Request is Available, so reading it
// spends no search.
function OneReady({ row }: { row: RequestsMemberRequest }) {
  const { isPending, data } = useQuery({
    queryKey: getGetMemberWorkQueryKey(row.contentType, row.key),
    queryFn: ({ signal }) => getMemberWork(row.contentType, row.key, { signal }),
  });
  useEffect(() => {
    if (isPending || shown.has(row.id)) {
      return;
    }
    shown.add(row.id);
    const [first] = data?.openIn ?? [];
    const words = `${row.label} is ready to watch.`;
    if (first === undefined) {
      toast(words, { kind: "info" });
      return;
    }
    toast(words, {
      kind: "info",
      action: {
        label: `Open in ${first.app}`,
        onClick: () => {
          window.open(first.url, "_blank", "noopener");
        },
      },
    });
  }, [isPending, data, row]);
  return null;
}

function ManyReady({ rows }: { rows: readonly RequestsMemberRequest[] }) {
  const navigate = useNavigate();
  useEffect(() => {
    const fresh = rows.filter((row) => !shown.has(row.id));
    const [first] = fresh;
    if (first === undefined) {
      return;
    }
    for (const row of fresh) {
      shown.add(row.id);
    }
    toast(`${first.label} and ${fresh.length - 1} more are ready to watch.`, {
      kind: "info",
      action: {
        label: "See them",
        onClick: () => {
          void navigate({ to: "/portal/requests", search: { view: "available" } });
        },
      },
    });
  }, [rows, navigate]);
  return null;
}
