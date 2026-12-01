import { useState } from "react";

import { usePasskeySupport } from "../session/passkey";
import { Button } from "../ui/button";
import { Tray } from "../ui/tray";
import { AddPasskeyDialog } from "./add-passkey";
import { type Acting, PasskeyDialogs } from "./passkey-dialogs";
import { PasskeyRows } from "./passkey-rows";

export function Passkeys({
  adding,
  onAddingChange,
}: {
  adding: boolean;
  onAddingChange: (adding: boolean) => void;
}) {
  const support = usePasskeySupport();
  const [acting, act] = useState<Acting>(null);
  return (
    <Tray
      title="Passkeys"
      action={
        support.available && (
          <Button
            size="small"
            icon="fingerprint-add"
            onClick={() => {
              onAddingChange(true);
            }}
          >
            Add a passkey
          </Button>
        )
      }
    >
      {!support.available && <p className="text-muted">{support.why}</p>}
      <PasskeyRows act={act} />
      <PasskeyDialogs acting={acting} act={act} />
      <AddPasskeyDialog open={adding} onOpenChange={onAddingChange} />
    </Tray>
  );
}
