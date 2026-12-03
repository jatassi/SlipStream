import { outDayWords } from "../format/days";
import type { JourneyView } from "../ui/request-row";
import type { TrailStep } from "../ui/step-trail";
import type { PosterView } from "../ui/work";
import { type MemberContext, typeOf } from "./context";
import type { Out, Place } from "./standing";
import { readyWords } from "./words";

export type PosterFacts = {
  readonly tone: PosterView["tone"];
  readonly met: number;
  readonly progress: number | null;
};

/** A journey's facts; the row adds the Request's own key, title, art and facts. */
export type JourneyFacts = Pick<JourneyView, "track" | "tone" | "step" | "line" | "brief">;

export type RowState =
  | { kind: "pending" }
  | { kind: "approved"; journey: JourneyFacts }
  | { kind: "denied"; reason: string };

export type PlaceView = {
  /** Under every portal poster. */
  readonly caption: string | null;
  /** The poster's accessible name, in the caption's words. */
  readonly label: (title: string) => string;
  readonly poster: PosterFacts;
  /** A suggestion row's tag. */
  readonly tag: string;
  readonly row: { readonly state: RowState; readonly limit: string } | null;
  /** A Request page's steps and status line; no steps for a denied or gone Request. */
  readonly trail: { readonly steps: readonly TrailStep[]; readonly line: string } | null;
};

const stops = ["Searching", "Downloading", "Processing", "Available"] as const;
type Stop = (typeof stops)[number];

/** A journey stopped at `at`, every stop before it done; null at means all done. */
function journey(
  at: Stop | null,
  line: string,
  tone: JourneyFacts["tone"],
  current: { progress?: number; waiting?: boolean } = {},
): RowState {
  const index = at === null ? stops.length : stops.indexOf(at);
  return {
    kind: "approved",
    journey: {
      track: stops.map((stop, each) => {
        if (each < index) {
          return { stop, state: "done", progress: 1, waiting: false, tip: `${stop} · done` };
        }
        if (each > index) {
          return { stop, state: "ahead", progress: 0, waiting: false, tip: stop };
        }
        return {
          stop,
          state: "current",
          progress: current.progress ?? 0,
          waiting: current.waiting ?? false,
          tip: line.startsWith(stop) ? line : `${stop} · ${line}`,
        };
      }),
      tone,
      step: `${at ?? "done"}:${tone}`,
      line,
      brief: line,
    },
  };
}

const trailStops = [
  "Pending",
  "Approved",
  "Searching",
  "Downloading",
  "Processing",
  "Available",
] as const;
type TrailStop = (typeof trailStops)[number];

/** A Request page's steps stopped at `at` in `state`; null at means all done. */
function steps(at: TrailStop | null, state: TrailStep["state"], meta?: string): TrailStep[] {
  const index = at === null ? trailStops.length : trailStops.indexOf(at);
  return trailStops.map((label, each) => {
    if (each === index) {
      return meta === undefined ? { label, state } : { label, state, meta };
    }
    return { label, state: each < index ? "done" : "waiting" };
  });
}

const percent = (progress: number) => `${Math.floor(progress * 100)}%`;

const labelled = (caption: string | null) => (title: string) =>
  caption === null ? title : `${title}, ${caption}`;

const waiting: PosterFacts = { tone: "missing", met: 0, progress: null };
const whole: PosterFacts = { tone: "complete", met: 1, progress: null };

const outTag = ({ day }: Out, { today }: MemberContext) =>
  day === null ? "Not out yet" : `Out ${outDayWords(day, today, "tag")}`;

const outSentence = ({ day }: Out, { today }: MemberContext) =>
  day === null ? undefined : outDayWords(day, today, "sentence");

const delayedStops = {
  searching: "Searching",
  downloading: "Downloading",
  processing: "Processing",
} as const satisfies { readonly [A in Extract<Place, { kind: "delayed" }>["at"]]: Stop };

type Views = {
  readonly [K in Place["kind"]]: (
    place: Extract<Place, { kind: K }>,
    ctx: MemberContext,
  ) => PlaceView;
};

/** Everything a screen draws for a Place: S41 (Member portal)'s view of each stage. */
export const placeViews: Views = {
  absent: ({ out }, ctx) => ({
    caption: null,
    label: labelled(null),
    poster: whole,
    tag: out === null ? "Request" : outTag(out, ctx),
    row: null,
    trail: null,
  }),
  pending: ({ out }, ctx) => {
    const day = out === null ? undefined : outSentence(out, ctx);
    const caption = out === null ? "Pending" : `Pending · ${outTag(out, ctx)}`;
    return {
      caption,
      label: labelled(caption),
      poster: waiting,
      tag: "Pending",
      row: { state: { kind: "pending" }, limit: "Waits for an Admin to approve it" },
      trail: {
        steps: steps("Pending", "running"),
        line: `This waits for an Admin to approve it.${day === undefined ? "" : ` It comes out on ${day}.`}`,
      },
    };
  },
  searching: () => ({
    caption: "Searching",
    label: labelled("Searching"),
    poster: waiting,
    tag: "Searching",
    row: { state: journey("Searching", "Searching", "run"), limit: "" },
    trail: { steps: steps("Searching", "running"), line: "SlipStream is searching for it." },
  }),
  unreleased: ({ out }, ctx) => {
    const tag = outTag(out, ctx);
    const day = outSentence(out, ctx);
    return {
      caption: tag,
      label: labelled(tag),
      poster: waiting,
      tag,
      row: { state: journey("Searching", tag, "wait", { waiting: true }), limit: "" },
      trail: {
        steps: steps("Searching", "waiting", tag),
        line:
          day === undefined
            ? "This doesn't have a release date yet. SlipStream downloads it as soon as it's out."
            : `This comes out on ${day}. SlipStream downloads it as soon as it can.`,
      },
    };
  },
  downloading: ({ progress }) => {
    const caption = progress === null ? "Downloading" : `Downloading ${percent(progress)}`;
    return {
      caption,
      label: labelled(caption),
      poster: { tone: "downloading", met: 0, progress },
      tag: caption,
      row: {
        state: journey("Downloading", caption, "run", { progress: progress ?? 0 }),
        limit: "",
      },
      trail: {
        steps: steps("Downloading", "running", progress === null ? undefined : percent(progress)),
        line: "SlipStream is downloading it.",
      },
    };
  },
  processing: () => ({
    caption: "Processing",
    label: labelled("Processing"),
    poster: { tone: "importing", met: 0, progress: null },
    tag: "Processing",
    row: { state: journey("Processing", "Processing", "run"), limit: "" },
    trail: { steps: steps("Processing", "running"), line: "SlipStream is processing it." },
  }),
  delayed: ({ at }) => ({
    caption: "Delayed",
    label: labelled("Delayed"),
    poster: waiting,
    tag: "Delayed",
    row: { state: journey(delayedStops[at], "Delayed", "wait", { waiting: true }), limit: "" },
    trail: {
      steps: steps(delayedStops[at], "waiting", "Delayed"),
      line: "This is taking longer than usual. SlipStream keeps searching, and an Admin can see it on the Requests page.",
    },
  }),
  partly: ({ ready, type }, ctx) => {
    const caption = readyWords(ready, typeOf(ctx, type));
    return {
      caption,
      label: labelled(caption),
      poster: {
        tone: "missing",
        met: ready.released === 0 ? 0 : ready.playable / ready.released,
        progress: null,
      },
      tag: "Ready to watch",
      row: null,
      trail: null,
    };
  },
  ready: () => ({
    caption: "Ready to watch",
    label: labelled("Ready to watch"),
    poster: whole,
    tag: "Ready to watch",
    row: { state: journey(null, "Ready to watch", "done"), limit: "" },
    trail: { steps: steps(null, "done"), line: "Ready to watch" },
  }),
  denied: ({ reason }) => ({
    caption: "Denied",
    label: labelled("Denied"),
    poster: whole,
    tag: "Request",
    row: { state: { kind: "denied", reason }, limit: "" },
    trail: {
      steps: [],
      line:
        reason === "" ? "An Admin denied this Request." : `An Admin denied this Request. ${reason}`,
    },
  }),
  gone: ({ type }, ctx) => ({
    caption: null,
    label: labelled(null),
    poster: whole,
    tag: "Request",
    row: { state: journey(null, "No longer in the library", "done"), limit: "" },
    trail: {
      steps: [],
      line: `This ${typeOf(ctx, type).work.one.toLowerCase()} is no longer in the library. You can request it again.`,
    },
  }),
};

export function viewOf<K extends Place["kind"]>(
  place: Extract<Place, { kind: K }>,
  ctx: MemberContext,
): PlaceView {
  const view: Views[K] = placeViews[place.kind];
  return view(place, ctx);
}
