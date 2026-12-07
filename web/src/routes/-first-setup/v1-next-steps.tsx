import type { IntakeRun } from "../../api/gen/model";
import { counted, tally } from "../../intake/words";
import { useCounts } from "../../shell/counts";

const go = "text-text underline";

type Step = { readonly words: string; readonly href: string };

function useNextSteps(run: IntakeRun): Step[] {
  const stays = tally(run.counts, "stay");
  const pending = useCounts()?.pendingImports ?? 0;
  const noEmail = run.people.filter((person) => !person.you && person.email === "").length;
  const steps: Step[] = [
    {
      words: "Turn on automatic search when SlipStream v1 is stopped.",
      href: "/settings/automatic-search",
    },
  ];
  if (run.plex !== undefined) {
    steps.push({ words: "Connect Plex.", href: "/settings/media-servers" });
  }
  if ((stays.get("indexer") ?? 0) > 0) {
    steps.push({ words: "Add your indexers in Indexers.", href: "/settings/indexers" });
  }
  if (pending > 0) {
    steps.push({
      words: `${counted(pending, { one: "folder waits", many: "folders wait" })} in Pending imports.`,
      href: "/library/pending",
    });
  }
  if (noEmail > 0) {
    steps.push({
      words: `${counted(noEmail, { one: "person has", many: "people have" })} no email. Add one on their Account page.`,
      href: "/accounts",
    });
  }
  steps.push({ words: "Offer your Media Servers from each Account page.", href: "/accounts" });
  return steps;
}

/**
 * What the Admin does next after bringing in SlipStream v1. On the done
 * screen each opens its page through `leave`, which finishes setup first.
 */
export function V1NextSteps({
  run,
  leave,
}: {
  run: IntakeRun;
  leave?: ((href: string) => void) | undefined;
}) {
  const steps = useNextSteps(run);
  return (
    <ul aria-label="Next steps" className="flex flex-col gap-1">
      {steps.map(({ words, href }) => (
        <li key={words}>
          {leave === undefined ? (
            words
          ) : (
            <a
              href={href}
              className={go}
              onClick={(event) => {
                event.preventDefault();
                leave(href);
              }}
            >
              {words}
            </a>
          )}
        </li>
      ))}
    </ul>
  );
}
