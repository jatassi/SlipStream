import { useQuery } from "@tanstack/react-query";
import { useLocation, useNavigate } from "@tanstack/react-router";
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
/** Each Request toasted: plain while its Work had no Open in link yet, done once it had one or went in a toast of many. */
const toasted = new Map<string, "plain" | "done">();

/** Home's lead, or the Work's own page, already says the Request is ready. */
const statedOn = (pathname: string, row: RequestsMemberRequest) =>
  pathname === "/portal" || pathname === `/portal/works/${row.contentType}/${row.key}`;

const isNew = (row: RequestsMemberRequest) =>
  row.availableAt !== null && Date.parse(row.availableAt) > openedAt && !toasted.has(row.id);

/**
 * Raises a toast for each Request that became Available since the tab opened,
 * once, unless the page open then already says so. The portal layout holds the Available list, which live updates keep
 * fresh, so the toast shows on every portal page. A toast raised before the
 * Media Server held the Work gains Open in once it does.
 */
export function ReadyToast() {
  const rows =
    useQuery({
      queryKey: getListMyRequestsQueryKey(available),
      queryFn: ({ signal }) => listMyRequests(available, { signal }),
    }).data?.rows ?? [];
  const ready = rows.filter((row) => isNew(row));
  const waiting = rows.filter((row) => toasted.get(row.id) === "plain");
  const [only] = ready;
  return (
    <>
      {ready.length === 1 && only !== undefined && <OneReady key={only.id} row={only} />}
      {ready.length > 1 && <ManyReady rows={ready} />}
      {waiting.map((row) => (
        <OneReady key={row.id} row={row} />
      ))}
    </>
  );
}

// The Work is in the library once its Request is Available, so reading it
// spends no search.
function OneReady({ row }: { row: RequestsMemberRequest }) {
  const { isPending, data } = useQuery({
    queryKey: getGetMemberWorkQueryKey(row.contentType, row.key),
    queryFn: ({ signal }) => getMemberWork(row.contentType, row.key, { signal }),
  });
  const [first] = data?.openIn ?? [];
  const { pathname } = useLocation();
  useEffect(() => {
    const was = toasted.get(row.id);
    if (isPending || was === "done" || (was === "plain" && first === undefined)) {
      return;
    }
    if (was === undefined && statedOn(pathname, row)) {
      toasted.set(row.id, "done");
      return;
    }
    const words = `${row.label} is ready to watch.`;
    if (first === undefined) {
      toasted.set(row.id, "plain");
      toast(words, { kind: "done", id: row.id });
      return;
    }
    toasted.set(row.id, "done");
    toast(words, {
      kind: "done",
      id: row.id,
      action: {
        label: `Open in ${first.app}`,
        onClick: () => {
          window.open(first.url, "_blank", "noopener");
        },
      },
    });
  }, [isPending, first, row, pathname]);
  return null;
}

function ManyReady({ rows }: { rows: readonly RequestsMemberRequest[] }) {
  const navigate = useNavigate();
  const { pathname } = useLocation();
  useEffect(() => {
    const fresh = rows.filter((row) => !toasted.has(row.id));
    const [first] = fresh;
    if (first === undefined) {
      return;
    }
    for (const row of fresh) {
      toasted.set(row.id, "done");
    }
    if (pathname === "/portal") {
      return;
    }
    toast(`${first.label} and ${fresh.length - 1} more are ready to watch.`, {
      kind: "done",
      action: {
        label: "See them",
        onClick: () => {
          void navigate({ to: "/portal/requests", search: { view: "available" } });
        },
      },
    });
  }, [rows, navigate, pathname]);
  return null;
}
