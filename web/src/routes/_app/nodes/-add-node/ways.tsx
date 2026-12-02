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
