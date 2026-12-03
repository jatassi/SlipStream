import type {
  HandoverAskKind,
  HandoverPreview,
  HandoverRefusal,
  HandoverRefusalReason,
} from "../api/gen/model";
import { bytes } from "../format";

const unit = (count: number, one: string) => `${count} ${one}${count === 1 ? "" : "s"}`;

/** A length as a person rounds it in a sentence: "about 2 minutes", "about 3 hours". */
export function aboutWords(seconds: number): string {
  const minutes = Math.max(1, Math.round(seconds / 60));
  return minutes < 60
    ? `about ${unit(minutes, "minute")}`
    : `about ${unit(Math.round(minutes / 60), "hour")}`;
}

const namesWords = (names: readonly string[]): string =>
  names.length < 3
    ? names.join(" and ")
    : `${names.slice(0, -1).join(", ")} and ${names.at(-1) ?? ""}`;

type Pair = { readonly self: string; readonly target: string };

const busy = (doing: string, done: string) => () =>
  `SlipStream is ${doing}. Try again once ${done} finishes.`;

const refusals: {
  readonly [R in HandoverRefusalReason]: (refusal: HandoverRefusal, pair: Pair) => string;
} = {
  not_a_worker: (_refusal, { target }) => `${target} is already the Controller.`,
  offline: (_refusal, { target }) => `${target} is offline. Start ${target}, then try again.`,
  version: ({ targetVersion, selfVersion }, { self, target }) =>
    `${target} is on ${targetVersion ?? ""} and ${self} is on ${selfVersion ?? ""}. Install ${selfVersion ?? ""} on ${target}, then try again.`,
  space: ({ need = 0, free = 0 }, { target }) =>
    `${target} needs ${bytes(need - free)} more free space for the library. Free space on the disk that holds SlipStream's data on ${target}, then try again.`,
  restoring: busy("restoring a Backup", "the restore"),
  updating: busy("updating", "the update"),
  wiping: busy("wiping a Controller that was replaced", "the wipe"),
  changing: busy("changing the Controller", "the change"),
  reconciling: () => "SlipStream is Reconciling. Try again once it finishes.",
  superseded: (_refusal, { self }) =>
    `${self} was replaced by another Controller, so it can't make another Node the Controller.`,
  unanswered: () =>
    "The checks changed after this dialog opened. Review the choices above, then try again.",
};

/** Why the change can't start, and what to do: from the preview or the start's refusal. */
export const refusalWords = (refusal: HandoverRefusal, pair: Pair): string =>
  refusals[refusal.reason](refusal, pair);

const pauseWords = ({ self, target, estimateSeconds }: HandoverPreview): string =>
  `SlipStream pauses for ${aboutWords(estimateSeconds)} while it copies the library to ${target}. Torrents keep seeding, and ${self}'s address keeps working.`;

/** Which sentence leads the dialog: the first match of a refusal, a Worker that can't connect, or ready. */
export type LeadKind = "refused" | "cantConnect" | "ready";

export type Lead = { readonly kind: LeadKind; readonly text: string };

const cantConnectNames = ({ asks }: HandoverPreview): string[] =>
  asks.filter(({ kind }) => kind === "cantConnect").map(({ name }) => name);

function cantConnectWords(names: readonly string[], target: string): string {
  const [one] = names;
  return names.length === 1 && one !== undefined
    ? `${one} can't connect to ${target}. After the change, ${one} stays offline until it can, or until you add it again with a Join Code.`
    : `${namesWords(names)} can't connect to ${target}. After the change, they stay offline until they can, or until you add them again with a Join Code.`;
}

export function leadOf(preview: HandoverPreview): Lead {
  const { refusal, target } = preview;
  if (preview.case === "refused" && refusal !== undefined) {
    return { kind: "refused", text: refusalWords(refusal, preview) };
  }
  const names = cantConnectNames(preview);
  if (names.length > 0) {
    return {
      kind: "cantConnect",
      text: `${cantConnectWords(names, target)} ${pauseWords(preview)}`,
    };
  }
  return {
    kind: "ready",
    text: `${target} is ready to become the Controller. ${pauseWords(preview)}`,
  };
}

/** A Node the Admin continues without, by its checkbox; a straggler's sentence says why. */
export type AskLine = {
  readonly kind: HandoverAskKind;
  readonly nodeId: string;
  readonly label: string;
  readonly text: string | undefined;
};

/** The asks under the lead, those that can't connect first; none once refused. */
export const askWords = (preview: HandoverPreview): readonly AskLine[] =>
  preview.case === "refused"
    ? []
    : preview.asks.map(({ kind, nodeId, name }) => ({
        kind,
        nodeId,
        label: `Continue without ${name}`,
        text:
          kind === "straggler"
            ? `${name} hasn't connected to ${preview.target} since the last Controller change.`
            : undefined,
      }));

export type TellKind =
  | "offline"
  | "mail"
  | "onlyOnTarget"
  | "rollback"
  | "certificate"
  | "timeZone";

export type TellLine = { readonly kind: TellKind; readonly text: string };

const tell = (kind: TellKind, text: string): TellLine => ({ kind, text });

const lineIf = <K extends string>(on: boolean, kind: K, text: string) =>
  on ? [{ kind, text }] : [];

const some = <T>(value: T | undefined, line: (value: T) => TellLine): TellLine[] =>
  value === undefined ? [] : [line(value)];

/** What the change costs, each said up front before the confirm; none once refused. */
export function tellWords(preview: HandoverPreview): readonly TellLine[] {
  if (preview.case === "refused") {
    return [];
  }
  const { self, target } = preview;
  const { offline, mail, onlyOnTarget, rollback, certificateFiles, timeZone } = preview.tells;
  return [
    ...offline.map((name) =>
      tell(
        "offline",
        `${name} is offline. It connects to ${target} when it's back, as long as ${self} is running.`,
      ),
    ),
    ...some(mail, ({ host, port }) =>
      tell(
        "mail",
        `${target} can't connect to your mail server, ${host}:${port}. Emails stop after the change until it can.`,
      ),
    ),
    ...lineIf(
      onlyOnTarget,
      "onlyOnTarget",
      `Your only Backup destination is on ${target}. After the change, add one on another Node so a copy survives if ${target} fails.`,
    ),
    ...some(rollback, (version) =>
      tell("rollback", `You can't roll back to ${version} after the change.`),
    ),
    ...some(certificateFiles, (path) =>
      tell(
        "certificate",
        `${target} can't open the certificate files at ${path}. After the change, HTTPS through the Relay Node stops until they're at that path on ${target}.`,
      ),
    ),
    ...lineIf(
      timeZone,
      "timeZone",
      `${target}'s clock is on another time zone. Which time zone should schedules use?`,
    ),
  ];
}

export const zoneLabel = "Time zone for schedules";

/** The time zone picker's first row, which keeps the new Controller's own clock. */
export const ownClockWords = (target: string) => `Use ${target}'s clock`;

export type DetailKind =
  | "version"
  | "space"
  | "allConnect"
  | "mediaServer"
  | "transfers"
  | "homeFolder"
  | "posters"
  | "pages"
  | "relay";

export type DetailLine = { readonly kind: DetailKind; readonly text: string };

export const detailsLabel = "What SlipStream checked";

const detail = (kind: DetailKind, text: string): DetailLine => ({ kind, text });

/** Every passing check and what changes quietly, under Details; none once refused. */
export function detailWords(preview: HandoverPreview): readonly DetailLine[] {
  if (preview.case === "refused") {
    return [];
  }
  const { self, target, details } = preview;
  return [
    detail("version", `${target} is online and on ${details.targetVersion}.`),
    detail(
      "space",
      `${target} has ${bytes(details.targetFree)} free. The library needs ${bytes(details.need)}.`,
    ),
    ...lineIf(details.allConnect, "allConnect", `Every Node can connect to ${target}.`),
    ...details.mediaServers.map((name) =>
      detail("mediaServer", `${name} checks its fallback address again from ${target}.`),
    ),
    ...details.nodeLinkTransfers.map(({ a, b, count }) =>
      detail(
        "transfers",
        count === 1
          ? `1 Transfer between ${a} and ${b} went through ${self}. It waits until another route works.`
          : `${count} Transfers between ${a} and ${b} went through ${self}. They wait until another route works.`,
      ),
    ),
    ...lineIf(
      details.homeFolderBecomesDestination,
      "homeFolder",
      `${self}'s Backups folder becomes a Backup destination.`,
    ),
    ...lineIf(details.postersAgain, "posters", `Posters download again on ${target}.`),
    ...lineIf(
      details.pagesThroughTarget,
      "pages",
      `Pages opened at ${self}'s address load through ${target}.`,
    ),
    ...lineIf(
      details.relayHttpsPauses,
      "relay",
      `HTTPS through the Relay Node pauses until ${target} has its certificate.`,
    ),
  ];
}

/** The confirm, which names the change. */
export const confirmWords = (target: string) => `Make ${target} the Controller`;

/** The Overview's action on a Worker, and on the Controller while another Node could take over. */
export const rowWords = {
  worker: {
    action: "Make this the Controller…",
    text: (name: string, controller: string) =>
      `${name} gets the library and becomes the Controller. ${controller} becomes a Worker and keeps its Roles.`,
  },
  controller: {
    action: "Make another Node the Controller…",
    text: (name: string) =>
      `Another Node gets the library and becomes the Controller. ${name} becomes a Worker and keeps its Roles.`,
  },
} as const;

export const pickerWords = {
  title: "Make another Node the Controller",
  label: "Node",
  confirm: "Continue",
} as const;

/** The five steps of a change, in order, as the progress view names them. */
export const stepWords = ({ self, target }: Pair) =>
  [
    "Pausing changes",
    "Backing up the library",
    `Copying the library to ${target}`,
    `Starting ${target} as the Controller`,
    `Restarting ${self} as a Worker`,
  ] as const;

/** The progress view's lead while the library copies. */
export function progressLead({
  target,
  percent,
  leftSeconds,
}: {
  target: string;
  percent: number;
  leftSeconds: number;
}): string {
  const left = aboutWords(leftSeconds);
  const verb = left.endsWith("s") ? "are" : "is";
  return `SlipStream has copied ${percent}% of the library to ${target}. A${left.slice(1)} ${verb} left.`;
}
