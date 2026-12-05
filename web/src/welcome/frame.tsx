import { useNavigate } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Button } from "../ui/button";
import { Meter } from "../ui/meter";
import { useShell } from "../ui/shell-context";
import { Wordmark } from "../ui/wordmark";
import { type Segment, barOf } from "./bar";
import { type WelcomeFacts, type WelcomeRow, backWelcome, nextWelcome, skipFrom } from "./steps";

function ChapterBar({ segments }: { segments: readonly Segment[] }) {
  return (
    <ol
      aria-label="Chapters"
      className="grid w-full max-w-[400px] auto-cols-fr grid-flow-col gap-2"
    >
      {segments.map((segment) => (
        <li
          key={segment.chapter}
          aria-current={segment.current ? "step" : undefined}
          className={`flex min-w-0 flex-col gap-1.5 text-small ${segment.current ? "text-text" : "text-muted"}`}
        >
          <span className="truncate">{segment.label}</span>
          <Meter label={segment.label} value={Math.round(segment.filled * 100)} />
        </li>
      ))}
    </ol>
  );
}

// One bar for every step, the same height with the wordmark or Back, Back's
// chevron on the page's edge.
function TopBar({ back, skip }: { back: (() => void) | null; skip: (() => void) | null }) {
  return (
    <header className="flex h-11 w-full max-w-[400px] shrink-0 items-center justify-between gap-3">
      {back === null ? (
        <span className="text-title font-title">
          <Wordmark />
        </span>
      ) : (
        <Button look="ghost" icon="chevron-left" className="-ml-3" onClick={back}>
          Back
        </Button>
      )}
      {skip !== null && (
        <Button look="ghost" onClick={skip}>
          Skip
        </Button>
      )}
    </header>
  );
}

/** Moves to a step: on `/signup` by its `?step=`, on `/welcome` by its path, replacing the PIN's entry once the Account is made. */
function useGo(from: WelcomeRow) {
  const navigate = useNavigate();
  return (row: WelcomeRow | null) =>
    row === null
      ? null
      : () => {
          void (row.page === "signup"
            ? navigate({ to: "/signup", search: { step: row.id } })
            : navigate({
                to: "/welcome/$step",
                params: { step: row.id },
                replace: row.page !== from.page,
              }));
        };
}

/**
 * One step of Joining on `/signup` or `/welcome`: Back and Skip in the top
 * bar, the chapters' bar, and the step. Both pages draw it from the same
 * shown rows, so the bar never jumps.
 */
export function JoiningPage({
  shown,
  at,
  facts,
}: {
  shown: readonly WelcomeRow[];
  at: WelcomeRow;
  facts: WelcomeFacts;
}) {
  const go = useGo(at);
  const ahead = nextWelcome(shown, at);
  const back = go(backWelcome(shown, at));
  const skip = go(skipFrom(shown, at));
  const bar = barOf(shown, at, facts);
  return (
    <div className="flex min-h-dvh flex-col items-center gap-5 px-4 pt-[max(24px,env(safe-area-inset-top))] pb-[max(24px,env(safe-area-inset-bottom))]">
      <TopBar back={back} skip={skip} />
      {bar !== null && <ChapterBar segments={bar} />}
      <StepMain>
        <at.Step
          key={at.id}
          next={() => go(ahead)?.()}
          back={back}
          skip={skip}
          ahead={ahead.title}
        />
      </StepMain>
    </div>
  );
}

/** On a phone the step fills the ground at the gutter; on desktop it is a card as tall as the step. */
function StepMain({ children }: { children: ReactNode }) {
  const layout = "flex w-full max-w-[400px] flex-col gap-5 text-body text-muted";
  return useShell() === "desktop" ? (
    <main data-role="panel" className={`${layout} overflow-hidden rounded-surface p-6`}>
      {children}
    </main>
  ) : (
    <main className={`${layout} flex-1`}>{children}</main>
  );
}

export function StepHead({ title, lead }: { title: string; lead?: ReactNode }) {
  return (
    <div className="flex flex-col gap-2">
      <h1 className="text-title text-pretty text-text">{title}</h1>
      {lead !== undefined && <p>{lead}</p>}
    </div>
  );
}

/** The step's buttons, at the bottom of the page in thumb reach, its one primary first. */
export function StepActions({ children }: { children: ReactNode }) {
  return <div className="mt-auto flex flex-col gap-3 pt-2">{children}</div>;
}
