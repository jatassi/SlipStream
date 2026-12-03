import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { sentenceOf } from "../../api/errors";
import type { RequestsMemberRequest } from "../../api/gen/model";
import {
  cancelRequest,
  followRequest,
  unfollowRequest,
} from "../../api/gen/query/requests/requests";
import { Button } from "../../ui/button";
import { ConfirmDialog } from "../../ui/confirm-dialog";
import { toast } from "../../ui/toast";
import type { MemberContext } from "../context";
import type { Place } from "../standing";

/** Reads the Request again, so the page shows what a call changed. */
export type Reread = () => Promise<unknown>;

/** Cancel the caller's own Pending Request, after saying what becomes of it. */
function CancelRequest({ request, reread }: { request: RequestsMemberRequest; reread: Reread }) {
  const [open, setOpen] = useState(false);
  const navigate = useNavigate();
  const cancel = async () => {
    try {
      await cancelRequest(request.id);
      await navigate({ to: "/portal/requests", replace: true });
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
      await reread();
    }
  };
  return (
    <>
      <Button
        look="fail"
        onClick={() => {
          setOpen(true);
        }}
      >
        Cancel Request
      </Button>
      <ConfirmDialog
        title={`Cancel your Request for ${request.label}?`}
        dismissLabel="Keep Request"
        confirmLabel="Cancel Request"
        look="fail"
        open={open}
        onOpenChange={setOpen}
        onConfirm={cancel}
      >
        <p>
          {request.followedBy === undefined
            ? "No Admin needs to approve it. You can request it again later."
            : `${request.followedBy} follows this Request, so it becomes theirs.`}
        </p>
      </ConfirmDialog>
    </>
  );
}

/** A refusal says why in a toast, and the button reads what the Request says again. */
function FollowToggle({ request, reread }: { request: RequestsMemberRequest; reread: Reread }) {
  const [busy, setBusy] = useState(false);
  const toggle = async () => {
    setBusy(true);
    try {
      await (request.following ? unfollowRequest(request.id) : followRequest(request.id));
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    } finally {
      await reread();
      setBusy(false);
    }
  };
  return (
    <Button
      busy={busy}
      onClick={() => {
        void toggle();
      }}
    >
      {request.following ? "Stop following" : "Follow"}
    </Button>
  );
}

/** Follow or stop following another's Request, Cancel one's own Pending one, or Request a gone Work again. */
export function Actions({
  request,
  place,
  ctx,
  reread,
}: {
  request: RequestsMemberRequest;
  place: Place;
  ctx: MemberContext;
  reread: Reread;
}) {
  const open = ctx.gate === "open";
  const follows = !request.mine && (request.following || (open && "id" in place));
  const again = open && place.kind === "gone";
  const cancels = request.mine && request.stage === "pending";
  if (!follows && !cancels && !again) {
    return null;
  }
  return (
    <div className="flex flex-wrap gap-2">
      {follows && <FollowToggle request={request} reread={reread} />}
      {cancels && <CancelRequest request={request} reread={reread} />}
      {again && (
        <Button
          look="primary"
          nativeButton={false}
          render={
            <Link
              to="/portal/works/$contentType/$key"
              params={{ contentType: request.contentType, key: request.key }}
            />
          }
        >
          Request again
        </Button>
      )}
    </div>
  );
}
