import type {
  DownloadclientsActed,
  DownloadclientsCanceled,
  DownloadclientsHitAndRun,
} from "../api/gen/model";
import { bytes } from "../format";
import { useClock } from "../ui/clock";
import { Data } from "../ui/data";
import { SignalLine } from "../ui/signal-line";
import { type Subject, outcomeWords } from "./actions";
import { owedWords } from "./seeding";

export type Parting = "remove" | "mark-failed";

/**
 * Each Work's name by its id, for the Works a torrent's files belong to, and
 * what to call a Work the lookup doesn't have.
 */
export type WorkNames = {
  readonly of: (id: string) => string | undefined;
  readonly unknown: string;
};

/** Names from the Library, which lacks a Work only once it's deleted. */
export const libraryNames = (of: WorkNames["of"]): WorkNames => ({ of, unknown: "A deleted Work" });

export const list = new Intl.ListFormat("en", { type: "conjunction" });

const cancelsLead: { readonly [P in Parting]: (count: number) => string } = {
  remove: (count) =>
    count === 1
      ? "It cancels this Grab, which is still downloading, and SlipStream searches for a release again:"
      : `It cancels ${count} Grabs still downloading, and SlipStream searches for a release of each again:`,
  "mark-failed": (count) =>
    count === 1
      ? "This Grab fails, and SlipStream searches for another release:"
      : `These ${count} Grabs fail, and SlipStream searches for another release of each:`,
};

const othersLead = (count: number) =>
  count === 1
    ? "It also cancels another Grab still downloading this torrent, and SlipStream searches for a release again:"
    : `It also cancels ${count} other Grabs still downloading this torrent, and SlipStream searches for a release of each again:`;

const parted: { readonly [P in Parting]: (who: string) => string } = {
  remove: (who) => `Removing ${who}`,
  "mark-failed": (who) => `Marking ${who} failed`,
};

const owes = (hit: DownloadclientsHitAndRun) =>
  hit.owes === undefined ? undefined : owedWords(hit.owes, hit.clears);

function HitsAndRuns({
  parting,
  hits,
  subjects,
}: {
  parting: Parting;
  hits: readonly DownloadclientsHitAndRun[];
  subjects: readonly Subject[];
}) {
  const names = new Map(subjects.map(({ id, name }) => [id, name]));
  const name = (id: string) => (subjects.length === 1 ? undefined : names.get(id));
  const groups = new Map<string | undefined, DownloadclientsHitAndRun[]>();
  for (const hit of hits) {
    groups.set(hit.tracker?.name, [...(groups.get(hit.tracker?.name) ?? []), hit]);
  }
  return [...groups].map(([tracker, owing]) => {
    const [only, ...rest] = owing;
    if (only !== undefined && rest.length === 0) {
      const owed = owes(only);
      return (
        <SignalLine key={only.torrentId} tone="warn">
          {`${parted[parting](name(only.torrentId) ?? "it")} now counts as a hit and run on ${tracker ?? "its Tracker"}.`}
          {owed !== undefined && ` It needs ${owed}.`}
        </SignalLine>
      );
    }
    return (
      <div key={tracker ?? ""}>
        <SignalLine tone="warn">
          {`${parted[parting]("these")} now counts as a hit and run on ${tracker === undefined ? "each one's Tracker" : `${tracker} for each of them`}:`}
        </SignalLine>
        <ul className="mt-2 flex flex-col gap-1">
          {owing.map((hit) => (
            <li key={hit.torrentId} className="flex min-w-0 flex-col">
              <span className="text-text">{name(hit.torrentId) ?? "A torrent"}</span>
              {owes(hit) !== undefined && (
                <span className="text-small text-muted">{`Needs ${owes(hit)}`}</span>
              )}
            </li>
          ))}
        </ul>
      </div>
    );
  });
}

export const freesWords = (frees: number | null | undefined) =>
  frees === null || frees === undefined ? "" : ` (frees ${bytes(frees)})`;

function CanceledList({
  cancels,
  work,
}: {
  cancels: readonly DownloadclientsCanceled[];
  work: WorkNames;
}) {
  return (
    <ul className="mt-2 flex flex-col gap-1">
      {cancels.map((cancel) => (
        <li key={cancel.grabId} className="flex min-w-0 flex-col">
          <span className="text-text">{work.of(cancel.workId) ?? work.unknown}</span>
          <Data className="truncate text-small text-muted">{cancel.release}</Data>
        </li>
      ))}
    </ul>
  );
}

/** The Works that stop seeding, with every Work the lookup lacks named once and first. */
function stoppingNames(ids: readonly string[], work: WorkNames) {
  const known = ids.map((id) => work.of(id)).filter((name) => name !== undefined);
  return known.length < ids.length ? [work.unknown, ...known] : known;
}

/** `besides` is the Grab whose cancel removes the torrent, which the dialog already names. */
export function Preview({
  parting,
  acted,
  subjects,
  work,
  besides,
}: {
  parting: Parting;
  acted: DownloadclientsActed;
  subjects: readonly Subject[];
  work: WorkNames;
  besides?: string;
}) {
  const preview = acted.preview;
  const cancels = (preview?.cancels ?? []).filter(({ grabId }) => grabId !== besides);
  const refused = outcomeWords(acted.results, subjects, {
    action: parting,
    work: work.of,
    clock: useClock(),
  }).refused;
  const stops = stoppingNames(preview?.stopSeeding ?? [], work);
  return (
    <>
      {refused.map((sentence) => (
        <SignalLine key={sentence} tone="warn">
          {sentence}
        </SignalLine>
      ))}
      {cancels.length > 0 && (
        <div>
          <p>
            {besides === undefined
              ? cancelsLead[parting](cancels.length)
              : othersLead(cancels.length)}
          </p>
          <CanceledList cancels={cancels} work={work} />
        </div>
      )}
      {preview !== undefined && (
        <HitsAndRuns parting={parting} hits={preview.hitAndRun} subjects={subjects} />
      )}
      {stops.length > 0 && (
        <p>
          {list.format(stops)} {stops.length === 1 ? "stops" : "stop"} seeding.
        </p>
      )}
    </>
  );
}

export function SpaceNote({ acted }: { acted: DownloadclientsActed | undefined }) {
  const preview = acted?.preview;
  if (preview === undefined) {
    return null;
  }
  if (preview.frees === null) {
    return (
      <p className="text-small text-muted">
        {"The space this frees is unknown because a Node that holds it can't be reached."}
      </p>
    );
  }
  return preview.linked ? (
    <p className="text-small text-muted">
      {
        "Some of these files are also in your library as hardlinks or clones. Deleting the download copy frees only the space the library doesn't use."
      }
    </p>
  ) : null;
}
