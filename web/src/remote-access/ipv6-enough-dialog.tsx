import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type { ReachabilityExposureView } from "../api/gen/model";
import { editExposure } from "../api/gen/query/reachability/reachability";
import { ConfirmDialog } from "../ui/confirm-dialog";
import { toast } from "../ui/toast";
import { useRefresh } from "./use-refresh";

/**
 * Turning IPv6 is enough on, from the route menu or the Origin hop. It asks
 * first with the cut-off lines the Controller sent, and turns on at once when
 * there are none, since then nobody is cut off.
 */
export function useTurnOnIPv6Enough(exposure: ReachabilityExposureView, cutOff: readonly string[]) {
  const refresh = useRefresh();
  const [open, setOpen] = useState(false);
  const write = async () => {
    await editExposure(exposure.id, { ipv6Enough: true });
    await refresh();
  };
  const turnOn = () => {
    if (cutOff.length > 0) {
      setOpen(true);
      return;
    }
    write().catch((error: unknown) => {
      toast(sentenceOf(error), { kind: "fail" });
    });
  };
  const dialog = (
    <ConfirmDialog
      title={`Turn on IPv6 is enough for ${exposure.subject}?`}
      confirmLabel="Turn on"
      open={open}
      onOpenChange={setOpen}
      onConfirm={write}
    >
      {cutOff.map((line) => (
        <p key={line}>{line}</p>
      ))}
    </ConfirmDialog>
  );
  return { turnOn, dialog };
}
