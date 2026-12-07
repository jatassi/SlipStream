import type { ReactNode } from "react";

import type { IdentityResetLinks } from "../api/gen/model";
import { durationWords } from "../format";
import { amount } from "../intake/words";
import { useSettled } from "../live/reset-links";
import { Button } from "../ui/button";
import { ReadOnlyField } from "../ui/read-only-field";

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

function stateOf(mail: boolean, sent: boolean | undefined) {
  if (sent === true) {
    return "Sent";
  }
  return mail && sent === undefined ? undefined : "Not sent. Copy the link.";
}

const withState = (state: string | undefined) => state !== undefined && { description: state };

/** A batch's links to copy, each with how its email went, and the list to download. */
export function ResetLinkList({
  issued,
  children,
}: {
  issued: IdentityResetLinks;
  children?: ReactNode;
}) {
  const settled = useSettled(issued.batch);
  const sent = issued.links.filter((link) => settled[link.account] === true).length;
  return (
    <div className="flex flex-col gap-4">
      <output className="text-muted">
        {issued.mail
          ? `Sent ${amount(sent)} of ${amount(issued.links.length)} emails.`
          : "Email isn't set up. Copy each link and send it yourself."}
      </output>
      <p className="text-muted">
        Each link works for {durationWords(issued.lifetime)}, the Reset link lifetime in Settings.
      </p>
      {issued.links.map((link) => (
        <ReadOnlyField
          key={link.account}
          label={`${link.name} (${link.email})`}
          value={link.url}
          showEnd
          {...withState(stateOf(issued.mail, settled[link.account]))}
        />
      ))}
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
        {children}
      </div>
    </div>
  );
}
