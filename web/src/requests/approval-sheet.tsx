import { useQuery } from "@tanstack/react-query";
import { Suspense, useState } from "react";

import { DialogActions } from "../account/dialog-actions";
import { sentenceOf } from "../api/errors";
import type { RequestsDetail } from "../api/gen/model";
import { getGetRequestQueryKey, getRequest } from "../api/gen/query/requests/requests";
import { useListContentTypesSuspense } from "../api/gen/query/works/works";
import { Button } from "../ui/button";
import { Dialog, DialogClose } from "../ui/dialog";
import { SignalLine } from "../ui/signal-line";
// oxlint-disable-next-line import/max-dependencies -- the sheet reads the Request and its Content Type, and says when the read fails
import { Skeleton } from "../ui/skeleton";
import { DenyForm } from "./approval-deny";
import { ApproveForm } from "./approval-form";

const loading = "Loading the Request";

function Deciding({ detail, onClose }: { detail: RequestsDetail; onClose: () => void }) {
  const type = useListContentTypesSuspense().data.contentTypes.find(
    ({ id }) => id === detail.contentType,
  );
  const [denying, setDenying] = useState(false);
  if (type === undefined) {
    throw new Error(`no Content Type ${detail.contentType}`);
  }
  return denying ? (
    <DenyForm
      detail={detail}
      onBack={() => {
        setDenying(false);
      }}
      onClose={onClose}
    />
  ) : (
    <ApproveForm
      detail={detail}
      type={type}
      onDeny={() => {
        setDenying(true);
      }}
      onClose={onClose}
    />
  );
}

function Loading({ id, onClose }: { id: string; onClose: () => void }) {
  const detail = useQuery({
    queryKey: getGetRequestQueryKey(id),
    queryFn: ({ signal }) => getRequest(id, { signal }),
  });
  if (detail.error !== null) {
    return (
      <div className="flex flex-col gap-4">
        <SignalLine tone="fail" announce>
          {sentenceOf(detail.error)}
        </SignalLine>
        <DialogActions>
          <DialogClose>
            <Button>Close</Button>
          </DialogClose>
        </DialogActions>
      </div>
    );
  }
  return detail.data === undefined ? (
    <Skeleton label={loading} shape="form" />
  ) : (
    <Deciding detail={detail.data} onClose={onClose} />
  );
}

/** The sheet a Pending Request opens, by its id; undefined closes it. */
export function ApprovalSheet({ id, onClose }: { id: string | undefined; onClose: () => void }) {
  // The closing sheet keeps the last Request through its exit animation.
  const [shown, setShown] = useState(id);
  if (id !== undefined && id !== shown) {
    setShown(id);
  }
  return (
    <Dialog
      title="Pending Request"
      size={680}
      open={id !== undefined}
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
    >
      {shown !== undefined && (
        <Suspense fallback={<Skeleton label={loading} shape="form" />}>
          <Loading key={shown} id={shown} onClose={onClose} />
        </Suspense>
      )}
    </Dialog>
  );
}
