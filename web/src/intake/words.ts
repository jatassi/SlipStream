import type { IntakeCount, IntakeCountOutcome, WorksContentType } from "../api/gen/model";
import type { Noun } from "../format";
import { listed } from "../targets/words";

const grouped = new Intl.NumberFormat("en");

/** "1,204", with thousands separators. */
export const amount = (n: number): string => grouped.format(n);

/** "1,204 movies". */
export const counted = (n: number, noun: Noun): string =>
  `${amount(n)} ${n === 1 ? noun.one : noun.many}`;

const workPrefix = "work:";

const connections: Noun = { one: "notification connection", many: "notification connections" };
const people: Noun = { one: "person", many: "people" };
const requests: Noun = { one: "Request", many: "Requests" };

const kindNouns: Readonly<Record<string, Noun>> = {
  setting: { one: "setting", many: "settings" },
  mail: { one: "mail server", many: "mail servers" },
  client: { one: "download client", many: "download clients" },
  connection: connections,
  "member-connection": { one: "personal connection", many: "personal connections" },
  account: people,
  request: requests,
  member: { one: "Member's Request settings", many: "Members' Request settings" },
  email: { one: "built-in Email", many: "built-in Emails" },
  indexer: { one: "indexer", many: "indexers" },
};

const lower = ({ one, many }: Noun): Noun => ({
  one: one.toLowerCase(),
  many: many.toLowerCase(),
});

/** The noun a run's kind names, a Work kind's from its Content Type. */
export function nounOf(kind: string, types: readonly WorksContentType[]): Noun {
  if (kind.startsWith(workPrefix)) {
    const type = types.find((candidate) => candidate.id === kind.slice(workPrefix.length));
    return type === undefined ? { one: kind, many: kind } : lower(type.work);
  }
  return kindNouns[kind] ?? { one: kind, many: kind };
}

export const capitalized = (words: string): string =>
  words.charAt(0).toUpperCase() + words.slice(1);

/** How many rows of each kind have the outcome, in the run's order. */
export function tally(counts: readonly IntakeCount[], outcome: IntakeCountOutcome) {
  const out = new Map<string, number>();
  for (const count of counts) {
    if (count.outcome === outcome) {
      out.set(count.kind, (out.get(count.kind) ?? 0) + count.n);
    }
  }
  return out;
}

// What the lead and the report name: each kind of Work, people, Requests and
// notification connections, a Member's own included.
function headline(counts: readonly IntakeCount[], types: readonly WorksContentType[]): string[] {
  const brought = tally(counts, "bring");
  const n = (kind: string) => brought.get(kind) ?? 0;
  const named: [number, Noun][] = [
    ...types.map((type): [number, Noun] => [n(`${workPrefix}${type.id}`), lower(type.work)]),
    [n("account"), people],
    [n("request"), requests],
    [n("connection") + n("member-connection"), connections],
  ];
  return named.filter(([count]) => count > 0).map(([count, noun]) => counted(count, noun));
}

/** "SlipStream will bring in 1,204 movies, … 3 movies and 4 settings stay behind. Details lists why." */
export function leadWords(
  counts: readonly IntakeCount[],
  types: readonly WorksContentType[],
): string {
  const brings = headline(counts, types);
  const stays = [...tally(counts, "stay")].filter(([, n]) => n > 0);
  const lead =
    brings.length === 0
      ? "SlipStream will bring in nothing from SlipStream v1."
      : `SlipStream will bring in ${listed(brings)}.`;
  if (stays.length === 0) {
    return lead;
  }
  const one = stays.length === 1 && stays[0]?.[1] === 1;
  const named = stays.map(([kind, n]) => counted(n, nounOf(kind, types)));
  return `${lead} ${listed(named)} ${one ? "stays" : "stay"} behind. Details lists why.`;
}

/** "Brought in 1,204 movies, … and 3 notification connections." */
export function broughtWords(
  counts: readonly IntakeCount[],
  types: readonly WorksContentType[],
): string {
  const brings = headline(counts, types);
  return brings.length === 0 ? "Brought in nothing." : `Brought in ${listed(brings)}.`;
}
