import { useState } from "react";

import { isProblem } from "../../../api/errors";
import type { IdentityAccountRow, IdentityResetLinks } from "../../../api/gen/model";
import { useCreateResetLinks } from "../../../api/gen/query/identity/identity";
import { ResetLinkList } from "../../../accounts/reset-link-list";
import { resetLinkReach } from "../../../live/reset-links";
import { Button } from "../../../ui/button";
import { Dialog, DialogClose } from "../../../ui/dialog";
import { Refusal } from "./-reset-dialog";

function NoEmail({ accounts }: { accounts: readonly IdentityAccountRow[] }) {
  return accounts.map((account) => (
    <p key={account.id}>{account.displayName}: Add an email to send a Reset link.</p>
  ));
}

function Issued({
  issued,
  noEmail,
}: {
  issued: IdentityResetLinks;
  noEmail: readonly IdentityAccountRow[];
}) {
  return (
    <div className="flex flex-col gap-4">
      <NoEmail accounts={noEmail} />
      <ResetLinkList issued={issued}>
        <DialogClose>
          <Button look="primary">Done</Button>
        </DialogClose>
      </ResetLinkList>
    </div>
  );
}

function Ask({
  due,
  noEmail,
  onIssued,
}: {
  due: number;
  noEmail: readonly IdentityAccountRow[];
  onIssued: (issued: IdentityResetLinks) => void;
}) {
  const send = useCreateResetLinks({ mutation: { onSuccess: onIssued } });
  return (
    <div className="flex flex-col gap-4">
      <p className="text-muted">
        {`Send a link to set a PIN to the ${due} people who haven't signed in? Links sent before stop working.`}
      </p>
      <NoEmail accounts={noEmail} />
      {send.error === null ? null : (
        <Refusal
          message={send.error.message}
          addressUnset={isProblem(send.error, "address_unset")}
        />
      )}
      <div className="mt-2 flex justify-end gap-2">
        <DialogClose>
          <Button disabled={send.isPending}>Cancel</Button>
        </DialogClose>
        <Button
          look="primary"
          busy={send.isPending}
          onClick={() => {
            send.mutate();
          }}
        >
          Send Reset links
        </Button>
      </div>
    </div>
  );
}

function Body({ accounts }: { accounts: readonly IdentityAccountRow[] }) {
  const [issued, setIssued] = useState<IdentityResetLinks>();
  const { due, noEmail } = resetLinkReach(accounts);
  return issued === undefined ? (
    <Ask due={due.length} noEmail={noEmail} onIssued={setIssued} />
  ) : (
    <Issued issued={issued} noEmail={noEmail} />
  );
}

export function ResetLinksDialog({
  accounts,
  open,
  onOpenChange,
}: {
  accounts: readonly IdentityAccountRow[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog title="Send Reset links" size={680} open={open} onOpenChange={onOpenChange}>
      <Body accounts={accounts} />
    </Dialog>
  );
}
