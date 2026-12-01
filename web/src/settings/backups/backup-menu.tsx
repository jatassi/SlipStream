import { sentenceOf } from "../../api/errors";
import type { BackupsBackup } from "../../api/gen/model";
import { IconButton } from "../../ui/icon-button";
import { Menu } from "../../ui/menu";
import { toast } from "../../ui/toast";
import { downloadBackup } from "./downloads";

export function BackupMenu({
  backup,
  from,
  onRestore,
  onDelete,
}: {
  backup: BackupsBackup;
  from: string;
  onRestore: () => void;
  onDelete: () => void;
}) {
  return (
    <Menu
      label={`Backup ${from}`}
      trigger={<IconButton icon="more" label={`Actions for the Backup ${from}`} />}
      items={[
        {
          label: "Download",
          icon: "download",
          disabled: !backup.local || backup.state !== "verified",
          onSelect: () => {
            downloadBackup(backup.id).catch((error: unknown) => {
              toast(sentenceOf(error));
            });
          },
        },
        {
          label: "Restore…",
          icon: "retry",
          disabled: backup.state !== "verified",
          onSelect: onRestore,
        },
        "separator",
        {
          label: "Delete…",
          icon: "trash",
          tone: "danger",
          disabled: backup.state === "taking" || backup.state === "deleting",
          onSelect: onDelete,
        },
      ]}
    />
  );
}
