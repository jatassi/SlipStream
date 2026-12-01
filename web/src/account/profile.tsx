import { useState } from "react";

import { useAccount } from "../session/session";
import { Fact, Facts } from "../ui/facts";
import { Tray } from "../ui/tray";
import { EmailDialog } from "./email-dialog";
import { KeyPromptSwitch } from "./key-prompt";
import { NameDialog } from "./name-dialog";

type Editing = "name" | "email" | null;

export function Profile() {
  const { displayName, email } = useAccount();
  const [editing, setEditing] = useState<Editing>(null);
  const openFor = (what: Exclude<Editing, null>) => (open: boolean) => {
    setEditing(open ? what : null);
  };
  const change = (what: Exclude<Editing, null>, name: string) => ({
    label: "Change",
    name,
    onClick: () => {
      setEditing(what);
    },
  });
  return (
    <Tray title="Profile">
      <Facts look="sheet">
        <Fact label="Display name" action={change("name", "Change display name")}>
          {displayName}
        </Fact>
        <Fact label="Email" action={change("email", "Change email")}>
          {email}
        </Fact>
      </Facts>
      <KeyPromptSwitch />
      <NameDialog current={displayName} open={editing === "name"} onOpenChange={openFor("name")} />
      <EmailDialog open={editing === "email"} onOpenChange={openFor("email")} />
    </Tray>
  );
}
