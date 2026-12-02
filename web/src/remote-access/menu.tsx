import { useSetUpRelay } from "../relay/setup/use-set-up-relay";
import { IconButton } from "../ui/icon-button";
import { Menu } from "../ui/menu";

const label = "Remote access options";

/** Remote access's page menu: Set up a Relay Node, whether or not a route needs one. */
export function RemoteAccessMenu() {
  const relay = useSetUpRelay();
  return (
    <>
      <Menu
        label={label}
        trigger={<IconButton icon="more" label={label} />}
        items={[
          {
            label: "Set up a Relay Node…",
            onSelect: () => {
              relay.start("set-up");
            },
          },
        ]}
      />
      {relay.dialog}
    </>
  );
}
