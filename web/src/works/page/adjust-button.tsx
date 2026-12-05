import type { FilesListedFile } from "../../api/gen/model";
import { sentenceOf } from "../../api/errors";
import { useAdjustFile } from "../../api/gen/query/conversions/conversions";
import { Button } from "../../ui/button";
import { toast } from "../../ui/toast";
import { nameOf } from "../paths";

/** Adjusts a file now, or at the head of Backfill; the Conversion's live change refreshes its row. */
export function AdjustButton({ file, label }: { file: FilesListedFile; label: string }) {
  const adjusting = useAdjustFile({
    mutation: {
      onError: (error) => {
        toast(sentenceOf(error), { kind: "fail" });
      },
    },
  });
  return (
    <Button
      size="small"
      busy={adjusting.isPending}
      aria-label={`${label} ${nameOf(file.path)}`}
      onClick={() => {
        adjusting.mutate({ fileId: file.id });
      }}
    >
      {label}
    </Button>
  );
}
