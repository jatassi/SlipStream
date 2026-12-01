import {
  Alert02Icon,
  Calendar03Icon,
  CircleArrowUp01Icon,
  DashedLineCircleIcon,
  Download04Icon,
  Exchange01Icon,
  Tick02Icon,
} from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";
import type { Status } from "@jatassi/kit";

import type { FilesState } from "../api/gen/model";
import { FilesState as wireStates } from "../api/gen/zod/slipStream.schemas.zod";
import type { Defines, Term } from "./defined";

/** A state's tone is the kit's status, which picks its mark and ink. */
export type Tone = Status;

/** A state's word, with its definition when it's a technical state, which opens on hover and tap. */
export type StatusMark = Term & {
  readonly icon: IconSvgElement;
  readonly tone: Tone;
};

/**
 * Every state of S in the term the rest of the industry uses, with tones
 * limited to T. Each state has a definition except the Plain ones, whose word
 * needs none. Write one beside a screen's model, `as const satisfies
 * TermsFor<WireState>`, and draw a state with `<Mark mark={terms[state]} />`.
 * A wire state added later fails the build until it has a row.
 */
export type TermsFor<S extends string, T extends Tone = Tone, Plain extends S = never> = Defines<
  S,
  StatusMark & { readonly tone: T },
  Plain
>;

/** A state's mark with its 16px square and its state bar segment, as DESIGN.md draws them. */
export type StateMark = StatusMark & { readonly square: string; readonly bar: string };

export type MarksFor<S extends string> = { readonly [K in S]: StateMark };

const hatch =
  "bg-[repeating-linear-gradient(135deg,var(--muted)_0_1.5px,transparent_1.5px_4px)] ring-1 ring-line-float ring-inset";
const hairline = "ring-1 ring-line-float ring-inset";

/** Every state in the wire's order, what needs attention first, which the bar, sort, filter and hero follow. */
export const stateOrder: readonly FilesState[] = wireStates.options;

export const statusMarks = {
  failed: { word: "Failed", icon: Alert02Icon, tone: "bad", square: "bg-bad", bar: "bg-bad" },
  missing: {
    word: "Missing",
    icon: DashedLineCircleIcon,
    tone: "info",
    square: hatch,
    bar: hatch,
  },
  downloading: {
    word: "Downloading",
    icon: Download04Icon,
    tone: "run",
    square:
      "overflow-hidden ring-1 ring-line-float ring-inset after:absolute after:inset-x-0 after:bottom-0 after:h-1/2 after:bg-linear-to-t after:from-text after:to-ink",
    bar: "bg-linear-to-r from-text to-ink",
  },
  converting: {
    word: "Converting",
    icon: Exchange01Icon,
    tone: "run",
    square:
      "overflow-hidden ring-1 ring-line-float ring-inset after:absolute after:inset-y-0 after:left-0 after:w-1/2 after:bg-linear-to-r after:from-text after:to-ink",
    bar: "bg-linear-to-r from-ink to-text",
  },
  upgradable: {
    word: "Upgrade available",
    icon: CircleArrowUp01Icon,
    tone: "info",
    square:
      "ring-2 ring-ink ring-inset after:absolute after:inset-1.25 after:rounded-pill after:bg-ink",
    bar: "ring-1 ring-ink ring-inset",
  },
  unreleased: {
    word: "Unreleased",
    icon: Calendar03Icon,
    tone: "wait",
    square: hairline,
    bar: hairline,
  },
  met: { word: "Met", icon: Tick02Icon, tone: "ok", square: "bg-ink", bar: "bg-ink" },
} as const satisfies MarksFor<FilesState>;
