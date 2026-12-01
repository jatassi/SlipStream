import type { SettingLimitField } from "../api/gen/model";
import { type Noun, countWords } from "../format";

const list = new Intl.ListFormat("en", { type: "conjunction" });

export type TypeLimit = Pick<SettingLimitField, "unit" | "value">;

type Kind = "counted" | "unlimited" | "asked";

const kindOf = ({ value }: TypeLimit): Kind =>
  (value.noLimit ?? false) ? "unlimited" : value.count === 0 ? "asked" : "counted";

const lower = ({ one, many }: Noun): Noun => ({ one: one.toLowerCase(), many: many.toLowerCase() });

const ones = (limits: readonly TypeLimit[]) =>
  list.format(limits.map((each) => lower(each.unit).one));

const approvalWords: Readonly<Record<Kind, (limits: readonly TypeLimit[]) => string>> = {
  counted: (limits) => {
    const amounts = list.format(
      limits.map((each) => countWords(each.value.count, lower(each.unit))),
    );
    const verb = limits.length === 1 && limits[0]?.value.count === 1 ? "is" : "are";
    return `Up to ${amounts} a week from each Member with auto-approve ${verb} approved automatically.`;
  },
  unlimited: (limits) =>
    `Every ${ones(limits)} a Member with auto-approve requests is approved automatically.`,
  asked: (limits) =>
    `You approve each ${ones(limits)} Request yourself, even from a Member with auto-approve.`,
};

const kinds: readonly Kind[] = ["counted", "unlimited", "asked"];

/** The Requests section's lead, from Take Requests, each requestable type's default limit and whether Backlog search is on. */
export function leadSentence(
  open: boolean,
  limits: readonly TypeLimit[],
  backlogOn: boolean,
): string {
  const asking = open
    ? [
        `Members can request ${list.format(limits.map((each) => lower(each.unit).many))}.`,
        ...kinds.flatMap((kind) => {
          const these = limits.filter((each) => kindOf(each) === kind);
          return these.length === 0 ? [] : [approvalWords[kind](these)];
        }),
      ]
    : ["Members can't request anything while Take Requests is off."];
  const backlog = backlogOn
    ? []
    : ["Backlog search is off, so SlipStream searches for a Request only when it's approved."];
  return [...asking, ...backlog].join(" ");
}
