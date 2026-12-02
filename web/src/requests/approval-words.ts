import type { WorksContentType } from "../api/gen/model";
import { countWords } from "../format";
import { lowered } from "../works/monitoring/labels";

/** How an approval searches: at once, or by the Admin in Manual search. */
export type ApprovalSearch = "now" | "by-hand";

export type ApprovalFacts = {
  readonly type: Pick<WorksContentType, "work" | "item" | "levels" | "items">;
  /** null for a Former Member. */
  readonly requester: string | null;
  readonly label: string;
  /** How many top levels and Items the Request picked; none of either is the whole Work. */
  readonly picked: { readonly levels: number; readonly items: number };
  /** Whether the Admin removed any pick, which leaves searchItems counting the whole Request. */
  readonly trimmed: boolean;
  /** The Profile a new Work gets, or undefined for a Work in the library. */
  readonly newWork: { readonly profile: string | undefined } | undefined;
  readonly searchItems: number;
};

function askedFor({ type, label, picked }: ApprovalFacts): string {
  const [top] = type.levels;
  const parts = [
    ...(top === undefined || picked.levels === 0 ? [] : [countWords(picked.levels, lowered(top))]),
    ...(picked.items === 0 ? [] : [countWords(picked.items, lowered(type.item))]),
  ];
  return parts.length === 0 ? label : `${parts.join(" and ")} of ${label}`;
}

function adds({ type, newWork }: ApprovalFacts): string[] {
  if (newWork === undefined) {
    return [];
  }
  const work = `adds the ${lowered(type.work).one}`;
  return [newWork.profile === undefined ? work : `${work} with the ${newWork.profile} Profile`];
}

function searches(facts: ApprovalFacts, search: ApprovalSearch): string[] {
  const items = lowered(facts.type.item);
  if (search === "by-hand") {
    return ["opens Manual search for you to pick the releases"];
  }
  if (facts.trimmed) {
    return [`searches now for the ${items.many} still checked`];
  }
  if (facts.searchItems === 0) {
    return [];
  }
  return facts.type.items === "one"
    ? ["searches for it now"]
    : [`searches for ${countWords(facts.searchItems, items)} now`];
}

/**
 * The approval sheet's lead: who requested what, then what approving does,
 * as "Sam requested 2 seasons of Severance. Approving adds the series with
 * the HD Profile and searches for 19 episodes now."
 */
export function leadSentence(facts: ApprovalFacts, search: ApprovalSearch): string {
  const asked = `${facts.requester ?? "A Former Member"} requested ${askedFor(facts)}.`;
  const does = [...adds(facts), ...searches(facts, search)];
  return does.length === 0
    ? `${asked} Nothing in this Request needs a search now.`
    : `${asked} Approving ${does.join(" and ")}.`;
}
