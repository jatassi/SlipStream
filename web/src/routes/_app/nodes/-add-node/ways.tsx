import { Button } from "../../../../ui/button";
import type { PairingWays } from "../../../../ui/pairing";

/** The three ways a new Node takes a fresh code. */
export const waysOf = (code: string): PairingWays => ({
  label: "Ways to use the code",
  items: [
    {
      title: "First-run page.",
      text: "Open the new Node in a browser, choose Join an existing SlipStream and paste the code there.",
    },
    { title: "Host command.", text: "On the new Node, run:", command: `slipstream join ${code}` },
    {
      title: "Docker.",
      text: "Give the container this variable on its first start:",
      command: `SLIPSTREAM_JOIN_CODE=${code}`,
    },
  ],
});

export type Mint = { readonly minting: boolean; readonly onMint: () => void };

export function MintButton({ minting, onMint }: Mint) {
  return (
    <Button busy={minting} onClick={onMint}>
      New Join Code
    </Button>
  );
}

/** A code made before the page reloaded, whose text the Controller never kept. */
export function Unshown({ left, mint }: { left: string | undefined; mint: Mint }) {
  return (
    <div className="flex flex-wrap items-center gap-3 rounded-card bg-btn2 px-4 py-3">
      <p className="flex-1 text-muted">
        SlipStream shows a Join Code only once, when you make it.
        {left === undefined ? "" : ` This one still works for ${left}.`} If you don&apos;t have it,
        make a new one.
      </p>
      <MintButton {...mint} />
    </div>
  );
}
