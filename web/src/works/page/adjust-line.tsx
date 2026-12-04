import type { ReactNode } from "react";

import type {
  ConversionsFileAdjust,
  ConversionsFileAdjustState,
  FilesListedFile,
} from "../../api/gen/model";
import { useListNodesSuspense } from "../../api/gen/query/nodes/nodes";
import { useLiveConversion } from "../../live/conversions";
import { ordinal } from "../../torrents/model";
import { type Clock, useClock } from "../../ui/clock";
import { ProgressCell } from "../../ui/progress";
import { whenWords } from "../../ui/time-words";
import { AdjustButton } from "./adjust-button";
import { DidWords, StaysWords } from "./adjusted-words";

/** "This file is waiting to be adjusted. It's 3rd in line on Attic and should start at 9:40 PM." */
function waitingWords(adjust: ConversionsFileAdjust, node: string | undefined, clock: Clock) {
  if (adjust.place === null) {
    return "This file is waiting to be adjusted.";
  }
  const on = node === undefined ? "" : ` on ${node}`;
  const start =
    adjust.start === null ? "" : ` and should start ${whenWords(adjust.start, "at", clock)}`;
  return `This file is waiting to be adjusted. It's ${ordinal(adjust.place)} in line${on}${start}.`;
}

function Adjusting({ adjust, node }: { adjust: ConversionsFileAdjust; node: string | undefined }) {
  const live = useLiveConversion(adjust.conversionId ?? "");
  const percent = live?.percent ?? adjust.percent;
  return (
    <>
      <span>{node === undefined ? "Adjusting this file." : `Adjusting this file on ${node}.`}</span>
      {percent !== null && (
        <ProgressCell label="Adjusting this file" value={Math.floor(percent)} motion="live" />
      )}
    </>
  );
}

/** What each state says, and the button that adjusts the file, where the state offers one. */
const states: {
  readonly [S in ConversionsFileAdjustState]: {
    readonly button?: string;
    readonly words: (
      adjust: ConversionsFileAdjust,
      node: string | undefined,
      clock: Clock,
    ) => ReactNode;
  };
} = {
  waiting: { words: waitingWords },
  adjusting: { words: (adjust, node) => <Adjusting adjust={adjust} node={node} /> },
  failed: { button: "Adjust", words: (adjust) => adjust.failure?.words },
  canceled: { button: "Adjust", words: () => "This file isn't adjusted, because you canceled it." },
  not_adjusted: { button: "Adjust", words: () => "This file isn't adjusted yet." },
  older: {
    button: "Adjust again",
    words: () => "The Target's After download choices changed since then.",
  },
};

function AdjustState({ file, adjust }: { file: FilesListedFile; adjust: ConversionsFileAdjust }) {
  const { nodes } = useListNodesSuspense().data;
  const clock = useClock();
  const node = nodes.find(({ id }) => id === adjust.nodeId)?.name;
  const { words, button } = states[adjust.state];
  return (
    <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
      {words(adjust, node, clock)}
      {button !== undefined && <AdjustButton file={file} label={button} />}
    </span>
  );
}

/**
 * What adjusting a file by its Target's After download choices did, and
 * where adjusting it again stands, with Adjust where it can start.
 */
export function AdjustLine({ file }: { file: FilesListedFile }) {
  const { adjust, adjusted } = file;
  if (adjust === null && adjusted === null) {
    return null;
  }
  return (
    <span className="flex flex-col gap-1 text-small text-muted">
      {adjusted !== null && (
        <span>
          <DidWords did={adjusted.did} />
        </span>
      )}
      {adjusted !== null && adjusted.did.stays.length > 0 && (
        <span>
          <StaysWords did={adjusted.did} />
        </span>
      )}
      {adjust !== null && <AdjustState file={file} adjust={adjust} />}
    </span>
  );
}
