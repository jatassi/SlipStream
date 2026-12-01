import type { ReactNode } from "react";

import type { FilesState } from "../api/gen/model";
import { statusMarks } from "../ui/state-marks";
import { Chip } from "../ui/chip";
import { LiveChip } from "../ui/live-chip";
import { MetPill } from "../ui/met-pill";
import { SignalChip } from "../ui/signal-chip";

type StateTone = (typeof statusMarks)[FilesState]["tone"];

const chips: { readonly [T in StateTone]: (word: string) => ReactNode } = {
  wait: (word) => <Chip look="outline">{word}</Chip>,
  info: (word) => <Chip>{word}</Chip>,
  run: (word) => <LiveChip>{word}</LiveChip>,
  bad: (word) => <SignalChip kind="fail">{word}</SignalChip>,
  ok: (word) => <MetPill>{word}</MetPill>,
};

/** A cell state's chip, its word in its tone's look, never colour alone. */
export function StateChip({ state }: { state: FilesState }) {
  const { word, tone } = statusMarks[state];
  return chips[tone](word);
}
