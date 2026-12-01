import type { NodesProbe } from "../../../api/gen/model";
import { StatusMark } from "../../../ui/status-mark";

/** What a probe that doesn't fit found. */
export type Finding = { readonly fit: "weak" | "fails"; readonly words: string };

export const findingsOf = (probes: readonly NodesProbe[]): Finding[] =>
  probes.flatMap(({ fit, words }) =>
    fit === "fits" || words === undefined ? [] : [{ fit, words }],
  );

const looks = {
  weak: { status: "warn", word: "Weak" },
  fails: { status: "bad", word: "Fails" },
} as const;

/** The probes a Node runs on itself that found it weak or failing, each in words. */
export function Findings({ findings, label }: { findings: readonly Finding[]; label: string }) {
  if (findings.length === 0) {
    return null;
  }
  return (
    <ul aria-label={label} className="flex flex-col gap-1">
      {findings.map(({ fit, words }) => (
        <li key={words} className="flex items-start gap-1.5 text-small text-muted">
          <span className="mt-0.5 flex shrink-0">
            <StatusMark status={looks[fit].status} size={14} />
          </span>
          <span>
            <span className="sr-only">{looks[fit].word}: </span>
            {words}
          </span>
        </li>
      ))}
    </ul>
  );
}
