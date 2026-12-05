import type { ReactNode } from "react";

import type {
  ConversionsAttemptCode,
  ConversionsAttemptOutcome,
  ConversionsConversionRow,
} from "../api/gen/model";
import { Data } from "../ui/data";
import { Defined } from "../ui/defined";
import { Details } from "../ui/details";
import { Fact, Facts } from "../ui/facts";
import { dolbyVision7 } from "./install-mkvtoolnix";

const outcomeWords: { readonly [O in ConversionsAttemptOutcome | "running"]: string } = {
  running: "Running",
  failed: "Failed",
  stalled: "Stalled",
  disk_full: "The disk was full",
  put_back: "Stopped, and put back in line",
};

const faultWords: { readonly [C in ConversionsAttemptCode]: ReactNode } = {
  encoder: "The video encoder failed",
  filter: "Scaling or tone mapping the video failed",
  device: "The GPU stopped responding",
  crash: "ffmpeg stopped unexpectedly",
  stalled: "ffmpeg stopped making progress",
  short_output: "The output was shorter than the source",
  streams: "The output was missing a video or audio track",
  copy_failed: "Copying the source file to the Node failed",
  return_failed: "Copying the output back failed",
  unreadable: "ffmpeg can't read the source file",
  container_audio: "The container can't hold the source's audio",
  refused: "The output doesn't meet the Target's rules",
  disk_full: "The disk was full",
  dv_lost: "The output lost the source's Dolby Vision",
  dv_unconvertible: (
    <>
      The source&apos;s <Defined term={dolbyVision7}>{(word) => word}</Defined> can&apos;t be
      converted
    </>
  ),
  seed_gone: "The download it read from stopped seeding",
};

export function Attempts({ row }: { row: ConversionsConversionRow }) {
  return (
    <Details>
      <Facts look="failure">
        {row.attempts.map((attempt) => (
          <Fact key={attempt.n} label={`Attempt ${attempt.n} on ${attempt.node}`}>
            {outcomeWords[attempt.outcome ?? "running"]}
            {attempt.code !== undefined && attempt.code !== attempt.outcome && (
              <> · {faultWords[attempt.code]}</>
            )}
          </Fact>
        ))}
        {row.failure !== null && row.failure.detail !== "" && (
          <Fact label="ffmpeg">
            <Data className="whitespace-pre-wrap wrap-anywhere">{row.failure.detail}</Data>
          </Fact>
        )}
      </Facts>
    </Details>
  );
}
