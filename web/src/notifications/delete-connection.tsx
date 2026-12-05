import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { sentenceOf } from "../api/errors";
import { Button } from "../ui/button";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { toast } from "../ui/toast";
import type { ConnectionScope, SavedConnection } from "./connection-scope";

/** Deletes a connection after asking. Its waiting messages are dropped. */
export function DeleteConnectionButton({
  scope,
  label,
  id,
}: {
  scope: Pick<ConnectionScope<SavedConnection>, "deleteWords" | "remove">;
  label: string;
  id: string;
}) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        look="ghost"
        size="small"
        aria-label={`Delete ${label}`}
        onClick={() => {
          setOpen(true);
        }}
      >
        Delete
      </Button>
      <ConfirmDialog
        title={`Delete ${label}?`}
        confirmLabel={scope.deleteWords.confirm}
        dismissLabel={scope.deleteWords.dismiss}
        look="fail"
        open={open}
        onOpenChange={setOpen}
        onConfirm={async () => {
          try {
            await scope.remove(queryClient, id);
          } catch (error) {
            throw new Error(sentenceOf(error), { cause: error });
          }
          toast(`Deleted ${label}`);
        }}
      >
        <p>{"Its waiting messages won't be sent."}</p>
      </ConfirmDialog>
    </>
  );
}
