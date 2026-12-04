import type { TargetsStepsView } from "../api/gen/model";
import { languageName } from "../subtitles/settings-words";
import { dolbyVision7 } from "../conversions/install-mkvtoolnix";
import type { Term } from "../ui/defined";
import type { TargetDraft } from "./draft";
import { type StepsDraft, stepsOn } from "./steps-draft";

type Added = "stereo" | "ac3";

/** The languages dropped audio is weighed against: the Only list it keeps, or the Not list it drops. */
type Languages = { readonly keeps: readonly string[] } | { readonly drops: readonly string[] };

export type LeadFacts =
  | {
      readonly kind: "advice";
      readonly surroundOnlyLossless: number;
      readonly works: number;
      readonly plays: number | null;
      readonly suggest: Added;
    }
  | {
      readonly kind: "on";
      readonly container: "mp4" | "mkv" | null;
      readonly languages: Languages | null;
      readonly commentary: boolean;
      readonly adds: readonly Added[];
      readonly dolbyVision: boolean;
    }
  | { readonly kind: "nothing" };

/** The languages the Target's Audio language filter names, original left out; null with no filter. */
function languagesOf(draft: TargetDraft): Languages | null {
  const rule = draft.filters.language;
  if (rule.mode === "any") {
    return null;
  }
  const names = rule.values.filter((key) => key !== "original").map((key) => languageName(key));
  return rule.mode === "only" ? { keeps: names } : { drops: names };
}

/** What the section's lead says: the choices that are on, else the advice the files earn, else nothing. */
export function leadFacts(view: TargetsStepsView | undefined, draft: TargetDraft): LeadFacts {
  const { steps } = draft;
  if (stepsOn(steps)) {
    return {
      kind: "on",
      container: steps.container === "keep" ? null : steps.container,
      languages: steps.dropLanguages ? languagesOf(draft) : null,
      commentary: steps.dropCommentary,
      adds: [
        ...(steps.addStereo ? ["stereo" as const] : []),
        ...(steps.addAc3 ? ["ac3" as const] : []),
      ],
      dolbyVision: steps.dolbyVision7To81,
    };
  }
  const advice = view?.advice;
  if (advice?.suggest === null || advice === undefined) {
    return { kind: "nothing" };
  }
  return {
    kind: "advice",
    surroundOnlyLossless: advice.surroundOnlyLossless,
    works: advice.works,
    plays: advice.transcodedPlays,
    suggest: advice.suggest,
  };
}

/**
 * The Profile 7 choice is on, a converting Node lacks MKVToolNix, and none has
 * proved the conversion yet. With no Node listed, the test run is still pending.
 */
export const installPrompted = (steps: StepsDraft, view: TargetsStepsView): boolean =>
  steps.dolbyVision7To81 && !view.dolbyVision7Proved && view.mkvmergeMissing.length > 0;

const grouped = new Intl.NumberFormat("en");
const both = new Intl.ListFormat("en", { type: "conjunction" });
const either = new Intl.ListFormat("en", { type: "disjunction" });

export const counted = (count: number, one: string, many: string) =>
  `${grouped.format(count)} ${count === 1 ? one : many}`;

const addedWords: Readonly<Record<Added, string>> = {
  stereo: "a stereo track",
  ac3: "a 5.1 Dolby Digital track",
};

const containerWords = {
  mp4: "changes the container to MP4 where MP4 can hold the tracks",
  mkv: "changes the container to MKV",
} as const;

function languageWords(languages: Languages | null): string | null {
  if (languages === null) {
    return null;
  }
  if ("keeps" in languages) {
    return `drops audio that isn't ${either.format([...languages.keeps, "each Work's original language"])}`;
  }
  return `drops ${both.format(languages.drops)} audio unless it's the Work's original language`;
}

const playsWords = (plays: number | null) =>
  plays === null || plays === 0
    ? ""
    : ` Players transcoded their audio on ${counted(plays, "play", "plays")} in the last 30 days.`;

export function leadWords(facts: LeadFacts): string {
  if (facts.kind === "nothing") {
    return "SlipStream keeps downloaded files as they arrive.";
  }
  if (facts.kind === "advice") {
    return facts.suggest === "ac3"
      ? `${grouped.format(facts.surroundOnlyLossless)} of this Target's ${counted(facts.works, "Work has", "Works have")} surround sound only in TrueHD or DTS.${playsWords(facts.plays)} Add a 5.1 Dolby Digital track to play them without a transcode.`
      : `Players transcoded the audio of this Target's files on ${counted(facts.plays ?? 0, "play", "plays")} in the last 30 days. Add a stereo track to play them without a transcode.`;
  }
  const does = [
    facts.container === null ? null : containerWords[facts.container],
    languageWords(facts.languages),
    facts.commentary ? "drops commentary tracks" : null,
    facts.adds.length === 0
      ? null
      : `adds ${both.format(facts.adds.map((add) => addedWords[add]))}`,
    facts.dolbyVision ? "converts Dolby Vision Profile 7 to Profile 8.1" : null,
  ].filter((clause) => clause !== null);
  return `SlipStream adjusts each downloaded file. It ${both.format(does)}. While a torrent seeds, its adjusted file is a second copy on disk.`;
}

export function dropLanguagesHelp(draft: TargetDraft): string {
  const languages = languagesOf(draft);
  if (languages === null) {
    return "This Target has no Audio language filter, so every language stays. Add one in Filters to choose the languages.";
  }
  if ("keeps" in languages) {
    return `Keeps ${both.format([...languages.keeps, "each Work's original language", "tracks with no language"])}.`;
  }
  return `Drops ${both.format(languages.drops)} audio. Keeps each Work's original language and tracks with no language.`;
}

export const staysMkvWords = (staysMkv: number, works: number) =>
  `${grouped.format(staysMkv)} of this Target's ${counted(works, "Work", "Works")} would stay MKV.`;

export const olderFilesWords = (older: number) =>
  `${counted(older, "downloaded file was", "downloaded files were")} adjusted before these changes.`;

export const notAdjustedWords = (works: number) =>
  `${counted(works, "Work isn't", "Works aren't")} adjusted yet.`;

export const allOffWords = (adjusted: number) =>
  `The ${counted(adjusted, "file", "files")} SlipStream adjusted stay${adjusted === 1 ? "s" : ""} as ${adjusted === 1 ? "it is" : "they are"}. Tracks it dropped don't come back.`;

export const profile81: Term = {
  word: "Profile 8.1",
  definition:
    "The Dolby Vision of streaming services, which most players can show, with HDR10 for players that can't.",
};

export const dolbyDigital: Term = {
  word: "Dolby Digital",
  definition:
    "A surround sound format, also called AC-3, that nearly every player and TV can play.",
};

export const trueHD: Term = {
  word: "TrueHD",
  definition:
    "Dolby's lossless surround sound format from Blu-ray discs, which many players and TVs can't play.",
};

export const dts: Term = {
  word: "DTS",
  definition: "A surround sound format from Blu-ray discs, which many players and TVs can't play.",
};

/** The technical words the section's sentences name, each defined on hover and tap. */
export const stepsTerms: readonly Term[] = [
  dolbyVision7,
  profile81,
  {
    word: "the enhancement layer",
    definition:
      "The second picture layer of a Profile 7 file, which adds detail only on players that can read it.",
  },
  dolbyDigital,
  trueHD,
  dts,
  {
    word: "AAC",
    definition: "A compressed audio format that every phone, laptop and browser can play.",
  },
  {
    word: "LUFS",
    definition: "Loudness units relative to full scale, the unit of a track's average loudness.",
  },
];
