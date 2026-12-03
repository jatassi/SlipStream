import { useSuspenseQuery } from "@tanstack/react-query";
import { useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect, useEffectEvent, useState } from "react";

import type {
  MediaserversMyAccess as MyAccess,
  MediaserversMyAccessRow as MyRow,
} from "../../api/gen/model";
import { getListMyMediaServerAccessSuspenseQueryOptions } from "../../api/gen/query/mediaservers/mediaservers";
import { reconfirmWithPasskey, usePasskeySupportSoon } from "../../session/passkey";
import { useAccount } from "../../session/session";
import { readPref, writePref } from "../../shell/prefs";
import { ReconfirmDialog } from "../../shell/reconfirm-dialog";
import { Button } from "../../ui/button";
// oxlint-disable-next-line import/max-dependencies -- Joining's server steps draw Plex's checklist, S43 (Member access to Media Servers)'s blocks and the app links
import { type GuidedStep, GuidedSteps } from "../../ui/guided-steps";
import { useShell } from "../../ui/shell-context";
import { StepActions, StepHead } from "../../welcome/frame";
import type { WelcomeStepProps } from "../../welcome/steps";
import { type BlockProps, PlexSignIn } from "./plex-block";
import { type MemberPlexPin, useMemberPlexPin } from "./use-member-plex-pin";
import { WatchBlock } from "./watch-block";

declare module "@tanstack/react-router" {
  interface HistoryState {
    /** Set by portal Home's Watch card, whose Member goes back there. */
    readonly fromHome?: true;
  }
}

type AppLink = { readonly label: string; readonly href: string };

/** Plex's official app links: the store of the device the page is on, else Plex's download page. */
const plexStores: readonly (AppLink & { readonly mark: RegExp })[] = [
  {
    label: "Get it on the App Store",
    href: "https://apps.apple.com/app/plex/id383457673",
    mark: /\b(iPhone|iPad|iPod)\b/u,
  },
  {
    label: "Get it on Google Play",
    href: "https://play.google.com/store/apps/details?id=com.plexapp.android",
    mark: /\bAndroid\b/u,
  },
];

const plexDownloads: AppLink = {
  label: "Plex's download page",
  href: "https://www.plex.tv/apps-devices/",
};

const plexAppFor = (userAgent: string): AppLink =>
  plexStores.find(({ mark }) => mark.test(userAgent)) ?? plexDownloads;

function firstOf(mine: MyAccess): MyRow {
  const [first] = mine.rows;
  if (first === undefined) {
    throw new Error("the Media Server chapter shows only with a server offered");
  }
  return first;
}

/** Plex's rows past the sign-in, and the other servers' made accounts. */
const signedIn = (row: MyRow): boolean =>
  row.state === "active" || (row.server.access === "plex_tv" && row.state === "waiting");

const line = (words: string) => <p className="text-small text-muted">{words}</p>;

function plexSteps(row: MyRow, mine: MyAccess, app: GuidedStep | null): GuidedStep[] {
  const shared = row.state === "active";
  const pending = row.state === "offered";
  const waiting = mine.mailSetUp
    ? `${row.adminName} shares it next, and SlipStream emails you when you can watch.`
    : `SlipStream can't email ${row.adminName}. Tell them you signed in to Plex.`;
  return [
    { label: "Your SlipStream account", done: true },
    pending || mine.plex === undefined
      ? {
          label: "Sign in to Plex",
          children: line("No account? Make one free with Google, Apple or your email."),
        }
      : { label: `Signed in to Plex as ${mine.plex.username}`, done: true },
    {
      label: `${row.adminName}'s library is shared with you`,
      done: shared,
      ...(!shared && {
        children: line(pending ? "SlipStream shares it when you sign in." : waiting),
      }),
    },
    app ?? { label: "Get the Plex app" },
  ];
}

function PlexChecklist({ row, mine, pin }: BlockProps) {
  const phone = useShell() === "phone";
  const offered = row.state === "offered";
  return (
    <section aria-label={row.server.name} className="flex flex-col gap-4">
      <GuidedSteps label={`Steps to watch ${row.server.name}`} steps={plexSteps(row, mine, null)} />
      {offered && mine.plexPassLine && (
        <p>Watching away from home needs your own Plex Pass or Remote Watch Pass.</p>
      )}
      {offered && (
        <StepActions>
          <PlexSignIn label="Continue with Plex" row={row} mine={mine} pin={pin} />
          {line(
            phone
              ? "You'll come back here when you're done."
              : "Plex opens in a new tab. Come back to this tab when you're done.",
          )}
        </StepActions>
      )}
    </section>
  );
}

function ServerBlock(props: BlockProps) {
  const { row } = props;
  return row.server.access === "plex_tv" && (row.state === "offered" || row.state === "active") ? (
    <PlexChecklist {...props} />
  ) : (
    <WatchBlock {...props} />
  );
}

/**
 * Moves on once every server is past its sign-in, when that happened on this
 * step. A Member who comes back to the step later stays on it.
 */
function useMovesOnWhenSignedIn(done: boolean, stay: boolean, next: () => void) {
  const [waited] = useState(!done);
  const moveOn = useEffectEvent(next);
  useEffect(() => {
    if (waited && done && !stay) {
      moveOn();
    }
  }, [waited, done, stay]);
}

function BackToHome() {
  const navigate = useNavigate();
  return (
    <Button
      look="primary"
      onClick={() => {
        void navigate({ to: "/portal" });
      }}
    >
      Back to Home
    </Button>
  );
}

function useServerPage() {
  const access = useSuspenseQuery(getListMyMediaServerAccessSuspenseQueryOptions());
  const mine = access.data;
  const pin = useMemberPlexPin(() => {
    void access.refetch();
  });
  const fromHome = useLocation({ select: (location) => location.state.fromHome === true });
  return { mine, pin, fromHome, first: firstOf(mine) };
}

function Reconfirm() {
  const passkeys = usePasskeySupportSoon();
  return (
    <ReconfirmDialog passkey={passkeys?.available === true ? reconfirmWithPasskey : undefined} />
  );
}

/** S43 (Member access to Media Servers)'s Watch step, as Joining's sign-in checklist. */
export function SignInStep({ next, ahead }: WelcomeStepProps) {
  const { mine, pin, fromHome, first } = useServerPage();
  const done = mine.rows.every(signedIn);
  useMovesOnWhenSignedIn(done, fromHome, next);
  const app = first.server.label;
  return (
    <>
      <StepHead
        title={`Next, get ${first.adminName}'s library into ${app}`}
        lead={`${app} is the free app that plays the library on your phone, TV and computer.`}
      />
      {mine.rows.map((row) => (
        <ServerBlock key={row.id} row={row} mine={mine} pin={pin} />
      ))}
      {(fromHome || done) && (
        <StepActions>
          {fromHome ? (
            <BackToHome />
          ) : (
            <Button look="primary" onClick={next}>
              Next: {ahead}
            </Button>
          )}
        </StepActions>
      )}
      <Reconfirm />
    </>
  );
}

function markHaveApp(account: string) {
  const marks = readPref("portalMarks");
  const mark = marks[account] ?? {
    lastVisit: null,
    setupHidden: false,
    haveApp: false,
    hintSeen: false,
  };
  writePref("portalMarks", { ...marks, [account]: { ...mark, haveApp: true } });
}

function AppBlock({ row, mine, pin }: { row: MyRow; mine: MyAccess; pin: MemberPlexPin }) {
  if (row.server.access !== "plex_tv") {
    return <WatchBlock row={row} mine={mine} pin={pin} />;
  }
  const app = plexAppFor(navigator.userAgent);
  return (
    <section aria-label={row.server.name} className="flex flex-col gap-4">
      <GuidedSteps
        label={`Steps to watch ${row.server.name}`}
        steps={plexSteps(row, mine, {
          label: "Get the Plex app",
          link: { label: app.label, href: app.href },
        })}
      />
      <p>On a TV, open Plex and go to plex.tv/link.</p>
      <p>
        In Plex, {row.adminName}&apos;s library is under More. Pin it to keep it on your home
        screen.
      </p>
    </section>
  );
}

export function GetAppStep({ next, ahead }: WelcomeStepProps) {
  const { mine, pin, fromHome, first } = useServerPage();
  const { id } = useAccount();
  const app = first.server.label;
  return (
    <>
      <StepHead
        title={
          first.state === "active"
            ? `${first.adminName}'s library is in your ${app}`
            : `Get the ${app} app`
        }
        lead={`One thing is left. Get the ${app} app so you can watch.`}
      />
      {mine.rows.map((row) => (
        <AppBlock key={row.id} row={row} mine={mine} pin={pin} />
      ))}
      <StepActions>
        {fromHome ? (
          <BackToHome />
        ) : (
          <>
            <Button
              look="primary"
              onClick={() => {
                markHaveApp(id);
                next();
              }}
            >
              Next: {ahead}
            </Button>
            <Button look="ghost" onClick={next}>
              I&apos;ll get the app later
            </Button>
          </>
        )}
      </StepActions>
      <Reconfirm />
    </>
  );
}
