import type { IdentityPasskey } from "../api/gen/model";
import { useListPasskeysSuspense } from "../api/gen/query/identity/identity";
import { IconButton } from "../ui/icon-button";
import { List, ListRow } from "../ui/list";
import { Menu } from "../ui/menu";
import { RelativeTime } from "../ui/relative-time";
import type { Acting } from "./passkey-dialogs";

function Meta({ passkey: { host, createdAt, lastUsedAt } }: { passkey: IdentityPasskey }) {
  return (
    <>
      {host} · Added <RelativeTime at={createdAt} form="clock" /> ·{" "}
      {lastUsedAt === undefined ? (
        "Never used"
      ) : (
        <>
          Last used <RelativeTime at={lastUsedAt} form="age" />
        </>
      )}
    </>
  );
}

export function PasskeyRows({ act }: { act: (acting: Acting) => void }) {
  const { passkeys } = useListPasskeysSuspense().data;
  if (passkeys.length === 0) {
    return <p className="text-muted">You have no passkeys yet.</p>;
  }
  return (
    <List label="Passkeys">
      {passkeys.map((passkey) => (
        <ListRow
          key={passkey.id}
          title={passkey.name}
          meta={<Meta passkey={passkey} />}
          trailing={
            <Menu
              label={`${passkey.name} actions`}
              trigger={<IconButton icon="more" label={`${passkey.name} actions`} />}
              items={[
                {
                  label: "Rename",
                  icon: "pencil",
                  onSelect: () => {
                    act({ kind: "rename", passkey });
                  },
                },
                {
                  label: "Delete",
                  icon: "trash",
                  tone: "danger",
                  onSelect: () => {
                    act({ kind: "delete", passkey });
                  },
                },
              ]}
            />
          }
        />
      ))}
    </List>
  );
}
