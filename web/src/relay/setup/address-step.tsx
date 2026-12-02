import type { ReachabilityAddressStep } from "../../api/gen/model";
import { setAddress } from "../../api/gen/query/identity/identity";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { useRelayRefresh } from "./refresh";

function Offer({ offer }: { offer: string }) {
  const refresh = useRelayRefresh();
  const use = useAttempt(async () => {
    await setAddress({ address: offer });
    await refresh();
  });
  return (
    <div className="flex flex-col items-start gap-2">
      <p className="text-muted">
        {`Signup, Reset and email confirmation links will use ${offer}, and passkeys made from now on are saved for it.`}
      </p>
      <Button busy={use.busy} onClick={use.run}>
        {`Use ${offer} as your Address`}
      </Button>
      {use.failure}
    </div>
  );
}

/**
 * Step 7, for the UI and portal: the name's https:// address as the
 * Address, offered once its certificate is valid, with what it changes.
 */
export function AddressStep({ address: { offer, current } }: { address: ReachabilityAddressStep }) {
  if (offer === undefined) {
    return null;
  }
  return current === offer ? (
    <p className="text-muted">{`Your Address is ${offer}.`}</p>
  ) : (
    <Offer offer={offer} />
  );
}
