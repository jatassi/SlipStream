import { type ReactElement, useState } from "react";

import type { FileNamesInputBodyVariant, WorksContentType } from "../api/gen/model";
import { setTrashFileNames } from "../api/gen/query/trash/trash";
import { useImpactSheet } from "../targets/impact-sheet";
import type { ImpactChange } from "../targets/use-impact-save";
import { Button } from "../ui/button";
import { Dialog, DialogClose } from "../ui/dialog";
import { Select } from "../ui/select";
import { toast } from "../ui/toast";
import { useTrashApps } from "./api";

type Variant = FileNamesInputBodyVariant | "servers";

const variants: readonly { value: Variant; label: string }[] = [
  { value: "servers", label: "Match my Media Servers" },
  { value: "default", label: "TRaSH Guides' standard names" },
  { value: "plex", label: "Plex" },
  { value: "jellyfin", label: "Jellyfin" },
  { value: "emby", label: "Emby" },
];

const changeOf = (contentType: WorksContentType, variant: Variant): ImpactChange => ({
  title: `Use TRaSH Guides' file names for ${contentType.name}`,
  action: "Use these file names",
  run: (changing) =>
    setTrashFileNames(
      { contentType: contentType.id, ...(variant !== "servers" && { variant }) },
      changing,
    ),
  done: () => {
    toast(`${contentType.name} now uses TRaSH Guides' file names.`);
  },
});

function Form({
  types,
  type,
  variant,
  onType,
  onVariant,
  onPreview,
}: {
  types: readonly WorksContentType[];
  type: WorksContentType;
  variant: Variant;
  onType: (type: string) => void;
  onVariant: (variant: Variant) => void;
  onPreview: () => void;
}) {
  return (
    <div className="flex flex-col gap-4">
      {types.length > 1 && (
        <Select
          label="Kind of media"
          options={types.map((one) => ({ value: one.id, label: one.name }))}
          value={type.id}
          onValueChange={onType}
        />
      )}
      <Select label="Names for" options={variants} value={variant} onValueChange={onVariant} />
      <p className="text-muted">
        Next you see how many files get new names, before anything changes.
      </p>
      <div className="flex justify-end gap-2">
        <DialogClose>
          <Button>Cancel</Button>
        </DialogClose>
        <Button look="primary" onClick={onPreview}>
          Preview
        </Button>
      </div>
    </div>
  );
}

/**
 * Use TRaSH Guides' file names for a Content Type: pick whose names, then
 * the Impact sheet shows the renames before anything is saved.
 */
export function useFileNames(all: readonly WorksContentType[]): {
  readonly open: (contentType?: string) => void;
  /** Whether TRaSH Guides has file names for the Content Type. */
  readonly offers: (contentType: string) => boolean;
  readonly dialog: ReactElement;
} {
  const apps = useTrashApps();
  const types = all.filter((one) => apps.has(one.id));
  const [type, setType] = useState<string>();
  const [variant, setVariant] = useState<Variant>("servers");
  const impact = useImpactSheet();
  const shown = types.find((one) => one.id === type);
  const preview = (contentType: WorksContentType) => {
    setType(undefined);
    void impact.save(changeOf(contentType, variant));
  };
  return {
    open: (contentType) => {
      setVariant("servers");
      setType(contentType ?? types[0]?.id);
    },
    offers: (contentType) => types.some((one) => one.id === contentType),
    dialog: (
      <>
        <Dialog
          title="Use TRaSH Guides' file names"
          open={shown !== undefined}
          onOpenChange={(open) => {
            setType(open ? type : undefined);
          }}
        >
          {shown !== undefined && (
            <Form
              types={types}
              type={shown}
              variant={variant}
              onType={setType}
              onVariant={setVariant}
              onPreview={() => {
                preview(shown);
              }}
            />
          )}
        </Dialog>
        {impact.sheet}
      </>
    ),
  };
}
