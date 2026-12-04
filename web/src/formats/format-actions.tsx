import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type { FormatsCustomFormat, TrashMark } from "../api/gen/model";
import { duplicateCustomFormat } from "../api/gen/query/formats/formats";
import { IconButton } from "../ui/icon-button";
import { Menu } from "../ui/menu";
import { toast } from "../ui/toast";
import { DeleteFormatDialog } from "./delete-format-dialog";

async function duplicating(format: FormatsCustomFormat) {
  try {
    const copy = await duplicateCustomFormat(format.id);
    toast(`Made ${copy.name} from ${format.name}.`);
  } catch (error) {
    toast(sentenceOf(error), { kind: "fail" });
  }
}

/** A tracked format's menu adds Keep as my own, which onOwn confirms. */
export function FormatMenu({
  format,
  mark,
  onOwn,
}: {
  format: FormatsCustomFormat;
  mark: TrashMark | undefined;
  onOwn: (mark: TrashMark) => void;
}) {
  const [deleting, setDeleting] = useState(false);
  return (
    <>
      <Menu
        label={format.name}
        trigger={<IconButton icon="more" label={`Actions for ${format.name}`} />}
        items={[
          {
            label: "Duplicate",
            icon: "copy",
            onSelect: () => {
              void duplicating(format);
            },
          },
          ...(mark === undefined
            ? []
            : [
                {
                  label: "Keep as my own",
                  onSelect: () => {
                    onOwn(mark);
                  },
                },
              ]),
          "separator",
          {
            label: "Delete",
            icon: "trash",
            tone: "danger",
            onSelect: () => {
              setDeleting(true);
            },
          },
        ]}
      />
      <DeleteFormatDialog format={format} open={deleting} onOpenChange={setDeleting} />
    </>
  );
}
