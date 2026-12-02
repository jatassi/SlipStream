import { useQuery, useSuspenseQuery } from "@tanstack/react-query";
import { Suspense, useState } from "react";

import {
  getCertificate,
  getGetCertificateQueryKey,
} from "../../api/gen/query/certificates/certificates";
import { getGetRelaySetupSuspenseQueryOptions } from "../../api/gen/query/reachability/reachability";
import { Button } from "../../ui/button";
import { Dialog } from "../../ui/dialog";
import { GuidedSteps } from "../../ui/guided-steps";
import type { SetupMode } from "./mode";
import { portalRelayed, stepsOf } from "./steps";

const titles = { "set-up": "Set up a Relay Node", replace: "Replace the Relay Node" } as const;

function Steps({ mode, onClose }: { mode: SetupMode; onClose: () => void }) {
  const setup = useSuspenseQuery({
    ...getGetRelaySetupSuspenseQueryOptions(),
    refetchInterval: (query) => query.state.data?.recheckMs ?? false,
  }).data;
  const cert = useQuery({
    queryKey: getGetCertificateQueryKey(),
    queryFn: ({ signal }) => getCertificate({ signal }),
    enabled: portalRelayed(setup),
    refetchInterval: setup.recheckMs,
  }).data;
  const [picked, setPicked] = useState<string>();
  const [moved, setMoved] = useState(false);
  const { counts } = setup.status;
  const needless =
    mode === "set-up" && setup.holder === null && counts.relay + counts.fix + counts.untested === 0;
  const steps = stepsOf({
    setup,
    cert,
    mode,
    picked,
    onPick: setPicked,
    moved,
    onMoved: () => {
      setMoved(true);
    },
  });
  return (
    <div className="flex flex-col gap-6">
      {needless && <p className="text-muted">You don&apos;t need one. Every route is reachable.</p>}
      <GuidedSteps label={titles[mode]} steps={steps} />
      <div className="flex justify-end">
        <Button onClick={onClose}>Close</Button>
      </div>
    </div>
  );
}

/**
 * Set up a Relay Node: the server, its Role, what goes through it, then the
 * DNS records, certificate and Address for the UI and portal, and Plex's
 * URLs. Every step's state comes from SlipStream, read again every
 * `recheckMs` while the dialog is open, so closing it loses nothing.
 */
export function RelaySetupDialog({ mode, onClose }: { mode: SetupMode; onClose: () => void }) {
  return (
    <Dialog
      title={titles[mode]}
      size={680}
      open
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
    >
      <Suspense fallback={<p className="text-muted">Loading the steps…</p>}>
        <Steps mode={mode} onClose={onClose} />
      </Suspense>
    </Dialog>
  );
}
