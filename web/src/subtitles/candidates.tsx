import { useState } from "react";

import { DialogActions } from "../account/dialog-actions";
import { sentenceOf } from "../api/errors";
import type {
  SubtitlesCandidate,
  SubtitlesCandidateReasonsItem,
  SubtitlesCandidates,
  SubtitlesOutcome,
  SubtitlesProvider,
} from "../api/gen/model";
import { pickSubtitleCandidate } from "../api/gen/query/subtitles/subtitles";
import { Button } from "../ui/button";
import { Chip } from "../ui/chip";
import { useClock } from "../ui/clock";
import { Data } from "../ui/data";
import { Details } from "../ui/details";
// oxlint-disable-next-line import/max-dependencies -- the sheet reads the search, picks and follows the attempt it starts
import { Icon } from "../ui/icon";
import { SignalLine } from "../ui/signal-line";
import { Skeleton } from "../ui/skeleton";
import { Spinner } from "../ui/spinner";
import type { SubtitleSubject } from "./search-host";
import { AttemptLine, useAttemptLine } from "./attempt";
import { useCandidates } from "./work-api";
import { matchWords, outcomeWords, reasonWords, triedWords } from "./sheet-words";
import { providerName } from "./work-words";

const steps = Object.keys(reasonWords).filter((step): step is SubtitlesCandidateReasonsItem =>
  Object.hasOwn(reasonWords, step),
);

/** How each provider's search ended, where it found nothing or couldn't search. */
function Notes({
  outcomes,
  providers,
}: {
  outcomes: readonly SubtitlesOutcome[];
  providers: readonly SubtitlesProvider[];
}) {
  const clock = useClock();
  return outcomes
    .filter(({ kind }) => kind !== "ok")
    .map((outcome) => (
      <p key={outcome.provider} className="text-small text-muted">
        {outcomeWords(outcome, providers, clock)}
      </p>
    ));
}

function Steps({ reasons }: { reasons: readonly SubtitlesCandidateReasonsItem[] }) {
  return (
    <ul aria-label="Ranking steps" className="flex flex-wrap gap-x-4 gap-y-1 text-small">
      {steps.map((step) => {
        const holds = reasons.includes(step);
        return (
          <li
            key={step}
            className={`flex items-center gap-1 ${holds ? "text-text" : "text-muted"}`}
          >
            {holds && <Icon icon="check" className="size-3.5" />}
            <span>
              {reasonWords[step]}
              {!holds && <span className="sr-only">, doesn&apos;t apply</span>}
            </span>
          </li>
        );
      })}
    </ul>
  );
}

type CardProps = {
  readonly candidate: SubtitlesCandidate;
  readonly name: string;
  readonly best: boolean;
  readonly providers: readonly SubtitlesProvider[];
  readonly busy: boolean;
  readonly locked: boolean;
  readonly onPick: () => void;
};

function Card({ candidate, name, best, providers, busy, locked, onPick }: CardProps) {
  const clock = useClock();
  const { tried } = candidate;
  return (
    <li className="flex flex-col gap-2 px-4 py-3">
      <div className="flex min-w-0 items-start gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <span className="flex min-w-0 items-center gap-2">
            {best && <Chip look="outline">Best</Chip>}
            <Data className="truncate text-text">{candidate.release}</Data>
          </span>
          <span className="text-small text-muted">
            {providerName(providers, candidate.provider)}
            {tried !== null && ` · ${triedWords(tried, clock)}`}
            {tried !== null && tried.match !== null && ` · ${matchWords(tried.match)}`}
          </span>
        </div>
        <Button
          size="small"
          busy={busy}
          disabled={candidate.disabled || locked}
          aria-label={name}
          onClick={onPick}
        >
          Pick
        </Button>
      </div>
      <Steps reasons={candidate.reasons} />
    </li>
  );
}

function usePick(subject: SubtitleSubject, searchId: string, onClose: () => void) {
  const [picked, setPicked] = useState<{ key: string; attemptId: string }>();
  const [failure, setFailure] = useState<string>();
  const [sending, setSending] = useState<string>();
  const line = useAttemptLine(subject, picked?.attemptId, onClose);
  const pick = async (key: string) => {
    setSending(key);
    setFailure(undefined);
    try {
      const { attemptId } = await pickSubtitleCandidate(
        subject.fileId,
        subject.want,
        searchId,
        key,
      );
      setPicked({ key, attemptId });
    } catch (error) {
      setFailure(sentenceOf(error));
    } finally {
      setSending(undefined);
    }
  };
  const running = picked !== undefined && line.attempt?.outcome === null;
  return { picked, failure, sending, line, running, pick };
}

/** Each candidate's Pick button name, with its rank where two would read the same. */
function pickNames(
  candidates: readonly SubtitlesCandidate[],
  providers: readonly SubtitlesProvider[],
): ReadonlyMap<string, string> {
  const plain = candidates.map(
    (candidate) => `Pick ${candidate.release} from ${providerName(providers, candidate.provider)}`,
  );
  return new Map(
    candidates.map((candidate, index) => {
      const name = plain[index] ?? "";
      const shared = plain.filter((other) => other === name).length > 1;
      return [candidate.key, shared ? `${name}, ranked ${index + 1}` : name];
    }),
  );
}

function CandidateList({
  label,
  candidates,
  names,
  subject,
  pick,
  firstIsBest,
}: {
  label: string;
  candidates: readonly SubtitlesCandidate[];
  names: ReadonlyMap<string, string>;
  subject: SubtitleSubject;
  pick: ReturnType<typeof usePick>;
  firstIsBest: boolean;
}) {
  return (
    <ul aria-label={label} className="divide-y divide-line rounded-card bg-lift-content">
      {candidates.map((candidate, index) => (
        <Card
          key={candidate.key}
          candidate={candidate}
          name={names.get(candidate.key) ?? ""}
          best={firstIsBest && index === 0}
          providers={subject.providers}
          busy={pick.sending === candidate.key}
          locked={pick.sending !== undefined || pick.running}
          onPick={() => void pick.pick(candidate.key)}
        />
      ))}
    </ul>
  );
}

/** The candidates not tried yet, ranked, then those tried before, folded. */
function Ranked({
  candidates,
  subject,
  pick,
}: {
  candidates: readonly SubtitlesCandidate[];
  subject: SubtitleSubject;
  pick: ReturnType<typeof usePick>;
}) {
  const fresh = candidates.filter((candidate) => candidate.tried === null);
  const tried = candidates.filter((candidate) => candidate.tried !== null);
  const names = pickNames(candidates, subject.providers);
  return (
    <>
      {fresh.length > 0 && (
        <CandidateList
          label="Candidates"
          candidates={fresh}
          names={names}
          subject={subject}
          pick={pick}
          firstIsBest
        />
      )}
      {tried.length > 0 && (
        <Details label="Tried before" wide>
          <CandidateList
            label="Tried before"
            candidates={tried}
            names={names}
            subject={subject}
            pick={pick}
            firstIsBest={false}
          />
        </Details>
      )}
    </>
  );
}

/** Whether the providers still search, how each one's search ended, and an empty result. */
function SearchLines({
  read: { candidates, outcomes, state },
  providers,
}: {
  read: SubtitlesCandidates;
  providers: readonly SubtitlesProvider[];
}) {
  return (
    <>
      {state === "searching" && (
        <output className="flex items-center gap-2 text-muted">
          <Spinner />
          Searching the Subtitle Providers…
        </output>
      )}
      <Notes outcomes={outcomes} providers={providers} />
      {state === "done" && candidates.length === 0 && (
        <p className="text-muted">No subtitle was found for this file.</p>
      )}
    </>
  );
}

/**
 * Manual subtitle search's ranked candidates, the first tagged Best, each
 * with the ranking steps it meets. Earlier tries fold into Tried before.
 * A pick shows its steps until its subtitle is added or fails.
 */
export function CandidatesBody({
  subject,
  searchId,
  onClose,
}: {
  subject: SubtitleSubject;
  searchId: string;
  onClose: () => void;
}) {
  const read = useCandidates(subject.fileId, subject.want, searchId);
  const pick = usePick(subject, searchId, onClose);
  if (read.error !== null) {
    return (
      <SignalLine tone="fail" announce>
        {sentenceOf(read.error)}
      </SignalLine>
    );
  }
  if (read.data === undefined) {
    return <Skeleton shape="rows" lines={2} label="Loading the candidates" />;
  }
  const { candidates } = read.data;
  return (
    <div className="flex flex-col gap-4">
      <SearchLines read={read.data} providers={subject.providers} />
      {pick.failure !== undefined && (
        <SignalLine tone="fail" announce>
          {pick.failure}
        </SignalLine>
      )}
      <AttemptLine line={pick.line} providers={subject.providers} />
      <Ranked candidates={candidates} subject={subject} pick={pick} />
      <DialogActions>
        <Button onClick={onClose}>Close</Button>
      </DialogActions>
    </div>
  );
}
