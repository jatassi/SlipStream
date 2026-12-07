import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { IssuedLink } from "../../../accounts/issued-link";
import { isProblem } from "../../../api/errors";
import type { IdentityAccountRow, IdentityIssuedResetLink } from "../../../api/gen/model";
import { useCreateResetLink } from "../../../api/gen/query/identity/identity";
import { Button } from "../../../ui/button";
import { Checkbox } from "../../../ui/checkbox";
import { Dialog, DialogClose } from "../../../ui/dialog";
import { SignalLine } from "../../../ui/signal-line";

function Issued({ email, issued }: { email: string; issued: IdentityIssuedResetLink }) {
  return (
    <div className="flex flex-col gap-6">
      <IssuedLink label="Reset link" url={issued.url} to={email} mail={issued.email} />
      <p className="text-muted">SlipStream shows this link only once.</p>
      <div className="flex justify-end">
        <DialogClose>
          <Button look="primary">Done</Button>
        </DialogClose>
      </div>
    </div>
  );
}

export function Refusal({ message, addressUnset }: { message: string; addressUnset: boolean }) {
  return (
    <div className="flex flex-col items-start gap-2">
      <SignalLine tone="fail" announce>
        {message}
      </SignalLine>
      {addressUnset ? (
        <Button
          nativeButton={false}
          render={<Link to="/settings/$section" params={{ section: "address" }} />}
        >
          Set the address
        </Button>
      ) : null}
    </div>
  );
}

function ResetBody({ account, email }: { account: IdentityAccountRow; email: string }) {
  const [removePasskeys, setRemovePasskeys] = useState(false);
  const reset = useCreateResetLink();
  if (reset.data !== undefined) {
    return <Issued email={email} issued={reset.data} />;
  }
  return (
    <div className="flex flex-col gap-4">
      <p className="text-muted">
        The link lets {account.displayName} set a new PIN. Sending it signs them out everywhere.
      </p>
      <div className="flex flex-col gap-1">
        <Checkbox
          label="Also remove passkeys"
          checked={removePasskeys}
          onCheckedChange={setRemovePasskeys}
        />
        <p className="text-small text-muted">Turn this on if someone else may have had access.</p>
      </div>
      {reset.error === null ? null : (
        <Refusal
          message={reset.error.message}
          addressUnset={isProblem(reset.error, "address_unset")}
        />
      )}
      <div className="mt-2 flex justify-end gap-2">
        <DialogClose>
          <Button disabled={reset.isPending}>Cancel</Button>
        </DialogClose>
        <Button
          look="primary"
          busy={reset.isPending}
          onClick={() => {
            reset.mutate({ id: account.id, data: { removePasskeys } });
          }}
        >
          Send the Reset link
        </Button>
      </div>
    </div>
  );
}

export function ResetDialog({
  account,
  email,
  open,
  onClose,
}: {
  account: IdentityAccountRow;
  email: string;
  open: boolean;
  onClose: () => void;
}) {
  return (
    <Dialog
      title={`Send ${account.displayName} a Reset link`}
      open={open}
      onOpenChange={(next) => {
        if (!next) {
          onClose();
        }
      }}
    >
      <ResetBody account={account} email={email} />
    </Dialog>
  );
}
