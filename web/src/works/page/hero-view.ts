import type { FilesSummary, WorksContentType, WorksWorkView } from "../../api/gen/model";
import { posterArt } from "../../ui/artwork";
import type { ChipTone, HeroView } from "../../ui/work";
import { factsLine } from "./facts";
import { ratingValue } from "./fields-format";
import { artOf } from "./hero-art";
import { type PillTone, pillsOf } from "./pills";

const chipTones: { readonly [T in PillTone]: ChipTone | undefined } = {
  met: "ok",
  plain: undefined,
  fail: "bad",
  live: "run",
};

/** The facts line with the first rating after it: "2001 · Movie · 2h 2m · R · IMDb 8.2". */
function factsOf(type: WorksContentType, work: WorksWorkView): string {
  const [rating] = work.ratings;
  const facts = factsLine(type, work.fields);
  return rating === undefined ? facts : `${facts} · ${rating.label} ${ratingValue(rating)}`;
}

/** The hero's view: the poster, the facts, and what the Work's cells or Items add up to as chips. */
export function heroView(
  type: WorksContentType,
  work: WorksWorkView,
  summary: FilesSummary,
  failed: boolean,
): HeroView {
  const { pills, rest } = pillsOf(summary, type.items);
  return {
    title: work.label,
    facts: factsOf(type, work),
    overview: "",
    art: posterArt(artOf(work, type.art.poster)),
    failed,
    chips: [
      ...pills.map(({ tone, words }) => ({ label: words, tone: chipTones[tone] })),
      ...rest.map((words) => ({ label: words })),
    ],
  };
}
