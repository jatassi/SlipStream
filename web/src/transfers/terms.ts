import type { TransfersTransferState } from "../api/gen/model";
import type { TermsFor, Tone } from "../ui/state-marks";

export const transferTerms = {
  queued: { word: "Queued", icon: "queue", tone: "wait" },
  waiting: { word: "Waiting", icon: "pending", tone: "info" },
  needs_space: {
    word: "Needs space",
    icon: "drive",
    tone: "warn",
    definition:
      "The files don't fit on the receiving Node, and the Transfer continues once there is space.",
  },
  copying: { word: "Transferring", icon: "swap", tone: "run" },
  failed: {
    word: "Failed",
    icon: "alert",
    tone: "bad",
    definition: "The Transfer stopped and doesn't resume.",
  },
} as const satisfies TermsFor<TransfersTransferState, Tone, "queued" | "waiting" | "copying">;
