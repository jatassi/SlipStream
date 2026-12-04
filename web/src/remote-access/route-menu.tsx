import { type ReactNode, useState } from "react";

import { DialogActions } from "../account/dialog-actions";
import { sentenceOf } from "../api/errors";
import type {
  ReachabilityExposureChange,
  ReachabilityExposureView,
  ReachabilityIpv6EnoughView,
  ReachabilityPortView,
} from "../api/gen/model";
import { useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import { editExposure, removeExposure } from "../api/gen/query/reachability/reachability";
import { NamedPortForm, type NodeChoice } from "../relay/named-port-form";
import { Button } from "../ui/button";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { Dialog, DialogClose } from "../ui/dialog";
// oxlint-disable-next-line import/max-dependencies -- the menu opens the public address, named port, IPv6 is enough and remove dialogs and turns Through the Relay Node on and off
import { SubmitButton } from "../ui/form";
import { IconButton } from "../ui/icon-button";
import { Menu, type MenuEntry } from "../ui/menu";
import { toast } from "../ui/toast";
import { useTurnOnIPv6Enough } from "./ipv6-enough-dialog";
import { PublicDialog } from "./public-dialog";
import { runAgain } from "./run-again";
import { useRefresh } from "./use-refresh";

type Opened = "none" | "public" | "port" | "remove";

async function edit(exposure: ReachabilityExposureView, change: ReachabilityExposureChange) {
  try {
    const answer = await editExposure(exposure.id, change);
    if (answer.notice === "ipv6-enough-off") {
      toast(`IPv6 is enough is now off for ${exposure.subject}.`);
    }
  } catch (error) {
    toast(sentenceOf(error), { kind: "fail" });
  }
}

/** The IPv6 is enough toggle, absent where the route has no such switch, and its confirm dialog. */
function useIPv6EnoughItems(
  exposure: ReachabilityExposureView,
  ipv6Enough: ReachabilityIpv6EnoughView | undefined,
  refresh: () => Promise<void>,
): { items: MenuEntry[]; dialog: ReactNode } {
  const { turnOn, dialog } = useTurnOnIPv6Enough(exposure, ipv6Enough?.cutOff ?? []);
  if (ipv6Enough === undefined) {
    return { items: [], dialog: null };
  }
  const toggle: MenuEntry = {
    kind: "toggle",
    label: "IPv6 is enough",
    checked: ipv6Enough.on,
    disabled: ipv6Enough.relayed,
    description: ipv6Enough.relayedNote,
    onCheckedChange: (on: boolean) => {
      if (on) {
        turnOn();
      } else {
        void edit(exposure, { ipv6Enough: false }).then(refresh);
      }
    },
  };
  return { items: [toggle], dialog };
}

function itemsOf(
  exposure: ReachabilityExposureView,
  open: (dialog: Opened) => void,
  refresh: () => Promise<void>,
  ipv6Enough: readonly MenuEntry[],
): MenuEntry[] {
  const named = exposure.kind === "named-port";
  return [
    { label: "Run again", onSelect: () => void runAgain(exposure) },
    ...(exposure.kind === "media-server"
      ? [
          {
            label: "Change public address…",
            onSelect: () => {
              open("public");
            },
          },
        ]
      : []),
    named
      ? {
          label: "Change port…",
          onSelect: () => {
            open("port");
          },
        }
      : {
          kind: "toggle",
          label: "Through the Relay Node",
          checked: exposure.relayed,
          onCheckedChange: (relayed: boolean) => void edit(exposure, { relayed }).then(refresh),
        },
    ...ipv6Enough,
    "separator",
    {
      label: named ? "Remove port…" : "Stop checking…",
      tone: "danger",
      onSelect: () => {
        open("remove");
      },
    },
  ];
}

function PortDialog({
  exposure,
  port,
  nodes,
  open,
  onOpenChange,
  onSaved,
}: {
  exposure: ReachabilityExposureView;
  port: ReachabilityPortView;
  nodes: readonly [NodeChoice, ...NodeChoice[]];
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSaved: () => Promise<void>;
}) {
  return (
    <Dialog title={`Change ${exposure.subject}`} open={open} onOpenChange={onOpenChange}>
      <NamedPortForm
        initial={port}
        nodes={nodes}
        save={async (change) => {
          await editExposure(exposure.id, { port: change });
          onOpenChange(false);
          await onSaved();
        }}
        actions={
          <DialogActions>
            <DialogClose>
              <Button>Cancel</Button>
            </DialogClose>
            <SubmitButton label="Save" />
          </DialogActions>
        }
      />
    </Dialog>
  );
}

function RemoveDialog({
  exposure,
  open,
  onOpenChange,
  onRemoved,
}: {
  exposure: ReachabilityExposureView;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onRemoved: () => Promise<void>;
}) {
  const named = exposure.kind === "named-port";
  return (
    <ConfirmDialog
      title={named ? `Remove ${exposure.subject}?` : `Stop checking ${exposure.subject}?`}
      confirmLabel={named ? "Remove port" : "Stop checking"}
      look="fail"
      open={open}
      onOpenChange={onOpenChange}
      onConfirm={async () => {
        await removeExposure(exposure.id);
        await onRemoved();
      }}
    >
      <p>
        {named
          ? `The Relay Node stops forwarding ${exposure.subject}, and SlipStream clears its Health item.`
          : `SlipStream stops checking whether players outside your home can connect to ${exposure.subject}, and clears its Health item.`}
      </p>
    </ConfirmDialog>
  );
}

/**
 * A route's actions. IPv6 is enough and Through the Relay Node live here and
 * never in Settings: each is a column on the Exposure, not a setting.
 */
export function RouteMenu({
  exposure,
  ipv6Enough,
}: {
  exposure: ReachabilityExposureView;
  ipv6Enough: ReachabilityIpv6EnoughView | undefined;
}) {
  const refresh = useRefresh();
  const ipv6 = useIPv6EnoughItems(exposure, ipv6Enough, refresh);
  const [first, ...rest] = useListNodesSuspense().data.nodes;
  const [opened, setOpened] = useState<Opened>("none");
  const label = `${exposure.subject} actions`;
  const openWhile = (dialog: Opened) => (open: boolean) => {
    setOpened(open ? dialog : "none");
  };
  return (
    <>
      <Menu
        label={label}
        trigger={<IconButton icon="more" label={label} />}
        items={itemsOf(exposure, setOpened, refresh, ipv6.items)}
      />
      {ipv6.dialog}
      <PublicDialog
        id={exposure.id}
        subject={exposure.subject}
        current={exposure.public}
        open={opened === "public"}
        onOpenChange={openWhile("public")}
        onSaved={refresh}
      />
      {exposure.port !== null && first !== undefined && (
        <PortDialog
          exposure={exposure}
          port={exposure.port}
          nodes={[first, ...rest]}
          open={opened === "port"}
          onOpenChange={openWhile("port")}
          onSaved={refresh}
        />
      )}
      <RemoveDialog
        exposure={exposure}
        open={opened === "remove"}
        onOpenChange={openWhile("remove")}
        onRemoved={refresh}
      />
    </>
  );
}
