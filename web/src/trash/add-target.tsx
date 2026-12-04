import { type ReactElement, useState } from "react";

import type { AddTargetInputBody, WorksContentType } from "../api/gen/model";
import { addTrashTarget } from "../api/gen/query/trash/trash";
import { useImpactSheet } from "../targets/impact-sheet";
import { Dialog } from "../ui/dialog";
import { toast } from "../ui/toast";
import { AddForm } from "./add-target-form";
import { trashApps } from "./words";

/**
 * Add a Target from TRaSH Guides: a quality profile of the Content Type's
 * app, its optional Custom Formats, the Profiles that download it, and its
 * name. The Impact sheet shows what it changes before it saves.
 */
export function useAddTarget(types: readonly WorksContentType[]): {
  readonly open: (type?: string) => void;
  readonly dialog: ReactElement;
} {
  const [type, setType] = useState<string>();
  const impact = useImpactSheet();
  const shown = types.find((one) => one.id === type);
  const app = shown === undefined ? undefined : trashApps[shown.id];
  const add = (body: AddTargetInputBody) => {
    const name = body.name ?? "";
    setType(undefined);
    void impact.save({
      title: `Add ${name}`,
      action: "Add",
      run: (changing) => addTrashTarget(body, changing),
      done: () => {
        toast(`Added the Target ${name}.`);
      },
    });
  };
  return {
    open: (first) => {
      setType(first ?? types[0]?.id);
    },
    dialog: (
      <>
        <Dialog
          title="Add a Target from TRaSH Guides"
          size={680}
          open={shown !== undefined}
          onOpenChange={(open) => {
            setType(open ? type : undefined);
          }}
        >
          {shown !== undefined && app !== undefined && (
            <AddForm
              key={shown.id}
              types={types}
              type={shown}
              app={app}
              onType={setType}
              onAdd={add}
            />
          )}
        </Dialog>
        {impact.sheet}
      </>
    ),
  };
}
