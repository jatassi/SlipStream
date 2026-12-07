import { useState } from "react";

import { isProblem } from "../../../api/errors";
import type { IdentityAccountRow, IdentityResetLinks } from "../../../api/gen/model";
import { useCreateResetLinks } from "../../../api/gen/query/identity/identity";
import { resetLinkReach, useSettled } from "../../../live/reset-links";
import { durationWords } from "../../../format";
import { Button } from "../../../ui/button";
import { Dialog, DialogClose } from "../../../ui/dialog";
import { ReadOnlyField } from "../../../ui/read-only-field";
import { Refusal } from "./-reset-dialog";

const csvCell = (value: string) => `"${value.replaceAll('"', '""')}"`;

function download({ links }: IdentityResetLinks) {
  const rows = [
    ["Name", "Email", "Link"],
    ...links.map((link) => [link.name, link.email, link.url]),
  ];
  const file = new Blob(
    [rows.map((row) => row.map((cell) => csvCell(cell)).join(",")).join("\r\n")],
    {
      type: "text/csv",
    },
  );
  const anchor = document.createElement("a");
  anchor.href = URL.createObjectURL(file);
  anchor.download = "reset-links.csv";
  anchor.click();
  URL.revokeObjectURL(anchor.href);
}

function NoEmail({ accounts }: { accounts: readonly IdentityAccountRow[] }) {
  return accounts.map((account) => (
    <p key={account.id}>{account.displayName}: Add an email to send a Reset link.</p>
  ));
}

function stateOf(mail: boolean, sent: boolean | undefined) {
  if (sent === true) {
    return "Sent";
  }
  return mail && sent === undefined ? undefined : "Not sent. Copy the link.";
}

const withState = (state: string | undefined) => state !== undefined && { description: state };

function Issued({
  issued,
  noEmail,
}: {
  issued: IdentityResetLinks;
  noEmail: readonly IdentityAccountRow[];
}) {
  const settled = useSettled(issued.batch);
  const sent = issued.links.filter((link) => settled[link.account] === true).length;
  return (
    <div className="flex flex-col gap-4">
      <output className="text-muted">
        {issued.mail
          ? `Sent ${sent} of ${issued.links.length} emails.`
          : "Email isn't set up. Copy each link and send it yourself."}
      </output>
      <p className="text-muted">
        Each link works for {durationWords(issued.lifetime)}, the Reset link lifetime in Settings.
        You can send again any time.
      </p>
      {issued.links.map((link) => (
        <ReadOnlyField
          key={link.account}
          label={`${link.name} (${link.email})`}
          value={link.url}
          {...withState(stateOf(issued.mail, settled[link.account]))}
        />
      ))}
      <NoEmail accounts={noEmail} />
      <p className="text-muted">
        {
          "These links aren't saved. If you lose this list, send the links again, which replaces the earlier ones."
        }
      </p>
      <div className="flex justify-end gap-2">
        <Button
          icon="download"
          onClick={() => {
            download(issued);
          }}
        >
          Download the list
        </Button>
        <DialogClose>
          <Button look="primary">Done</Button>
        </DialogClose>
      </div>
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
