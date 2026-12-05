import type { ComponentType } from "react";

import { GetAppStep, SignInStep } from "../media-servers/access/watch-step";
import { PinStep } from "../routes/-links/signup-pin";
import { InviteStep } from "../routes/-links/signup-invite";
import { NameStep } from "../routes/-links/signup-steps";
import { EmailStep } from "./email-step";
import { WhatsHereStep } from "./library-steps";
import { MapStep } from "./map";
import { RequestStep, RequestedStep } from "./request-steps";
import { PasskeyStep } from "./screens";

export type Chapter = "account" | "server" | "library" | "request";

export type StepId =
  | "invite"
  | "name"
  | "pin"
  | "passkey"
  | "email"
  | "sign-in"
  | "get-app"
  | "whats-here"
  | "request"
  | "requested"
  | "map";

/**
 * What decides which steps show. `/signup` builds them from the link and
 * `/welcome` from the Member's own reads, so both show the same rows and the
 * bar never jumps.
 */
export type WelcomeFacts = {
  /** The server offers passkeys at this address and this browser can make one. */
  readonly passkeys: boolean;
  /** This device has its own authenticator, resolved before the bar counts. */
  readonly platformAuthenticator: boolean;
  /** The first offered Media Server's product name, such as Plex; null for none. */
  readonly server: string | null;
  /** Requests are open and a requestable type is on. */
  readonly requests: boolean;
  /** The library's first page isn't empty. */
  readonly library: boolean;
  /** Mail is set up, so the email row shows. */
  readonly mail: boolean;
};

export type WelcomeStepProps = {
  readonly next: () => void;
  readonly skip: (() => void) | null;
  readonly back: (() => void) | null;
  /** The next shown step's title, for a "Next:" button. */
  readonly ahead: string;
};

/** A fact a step needs from the address; without it the step before shows. */
export type Need = "name" | "request";
export type Have = { readonly [N in Need]?: boolean };

export type WelcomeRow = {
  readonly id: StepId;
  /** null for the screens outside the chapters: the Invite and the map. */
  readonly chapter: Chapter | null;
  readonly page: "signup" | "welcome";
  /** What the button of the step before calls this one, after "Next:". */
  readonly title: string;
  readonly shows: (facts: WelcomeFacts) => boolean;
  readonly needs?: Need;
  readonly Step: ComponentType<WelcomeStepProps>;
};

const always = () => true;
const served = (facts: WelcomeFacts) => facts.server !== null;

export const welcomeSteps: readonly WelcomeRow[] = [
  {
    id: "invite",
    chapter: null,
    page: "signup",
    title: "get started",
    shows: always,
    Step: InviteStep,
  },
  {
    id: "name",
    chapter: "account",
    page: "signup",
    title: "choose your name",
    shows: always,
    Step: NameStep,
  },
  {
    id: "pin",
    chapter: "account",
    page: "signup",
    title: "choose a PIN",
    shows: always,
    needs: "name",
    Step: PinStep,
  },
  {
    id: "passkey",
    chapter: "account",
    page: "welcome",
    title: "sign in faster",
    shows: (facts) => facts.passkeys && facts.platformAuthenticator,
    Step: PasskeyStep,
  },
  {
    id: "email",
    chapter: "account",
    page: "welcome",
    title: "choose your emails",
    shows: (facts) => facts.mail,
    Step: EmailStep,
  },
  {
    id: "sign-in",
    chapter: "server",
    page: "welcome",
    title: "sign in",
    shows: served,
    Step: SignInStep,
  },
  {
    id: "get-app",
    chapter: "server",
    page: "welcome",
    title: "get the app",
    shows: served,
    Step: GetAppStep,
  },
  {
    id: "whats-here",
    chapter: "library",
    page: "welcome",
    title: "see what's here",
    shows: (facts) => facts.library,
    Step: WhatsHereStep,
  },
  {
    id: "request",
    chapter: "request",
    page: "welcome",
    title: "request something new",
    shows: (facts) => facts.requests,
    Step: RequestStep,
  },
  {
    id: "requested",
    chapter: "request",
    page: "welcome",
    title: "see your Request",
    shows: (facts) => facts.requests,
    needs: "request",
    Step: RequestedStep,
  },
  {
    id: "map",
    chapter: null,
    page: "welcome",
    title: "a quick look around",
    shows: always,
    Step: MapStep,
  },
];

export const shownWelcome = (rows: readonly WelcomeRow[], facts: WelcomeFacts) =>
  rows.filter((row) => row.shows(facts));

/**
 * The step a page's address names when it shows there, else the page's first
 * step. A step missing what it `needs` gives way to the step before it.
 */
export function placeWelcome(
  shown: readonly WelcomeRow[],
  page: WelcomeRow["page"],
  wanted: string | undefined,
  have: Have,
): WelcomeRow {
  const here = shown.filter((row) => row.page === page);
  let at = here.find((row) => row.id === wanted) ?? here[0];
  while (at?.needs !== undefined && have[at.needs] !== true) {
    at = here[here.indexOf(at) - 1];
  }
  if (at === undefined) {
    throw new Error(`the ${page} page shows no step it can place`);
  }
  return at;
}

export const nextWelcome = (shown: readonly WelcomeRow[], at: WelcomeRow): WelcomeRow =>
  shown[shown.indexOf(at) + 1] ?? at;

/** The step before on the same page; the first `/welcome` step has none, since the Account is made. */
export function backWelcome(shown: readonly WelcomeRow[], at: WelcomeRow): WelcomeRow | null {
  const before = shown[shown.indexOf(at) - 1];
  return before?.page === at.page ? before : null;
}

/** The first step of the next chapter; none in Account and outside the chapters. */
export function skipFrom(shown: readonly WelcomeRow[], at: WelcomeRow): WelcomeRow | null {
  if (at.chapter === null || at.chapter === "account") {
    return null;
  }
  return shown.slice(shown.indexOf(at) + 1).find((row) => row.chapter !== at.chapter) ?? null;
}
