import { Link } from "@tanstack/react-router";

import type { IntakeRootMatching, IntakeRun } from "../../api/gen/model";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { amount, counted, nounOf } from "../../intake/words";
import { listed } from "../../targets/words";
import { Section } from "../../ui/section";
import { enabledTypes } from "../../works/fields";

const noFiles = { one: "has no files", many: "have no files" };

function RootMatched({ root }: { root: IntakeRootMatching }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const matched = `${root.label}: ${amount(root.matched)} of ${counted(root.works, nounOf(`work:${root.contentType}`, types))} matched`;
  const missing = root.works - root.matched;
  if (!root.compared) {
    return (
      <li className="flex flex-col">
        <span>{matched}</span>
        {root.waiting !== undefined && (
          <span className="text-small text-muted">Waiting for {root.waiting}</span>
        )}
      </li>
    );
  }
  return (
    <li>
      {matched}.{" "}
      {missing > 0 && (
        <Link
          to="/library/wanted/$contentType"
          params={{ contentType: root.contentType }}
          className="text-text underline"
        >
          {counted(missing, noFiles)}
        </Link>
      )}
      {missing > 0 && "."}
    </li>
  );
}

/** How the first comparison of each library root goes after bringing in. */
export function V1Matching({ run }: { run: IntakeRun }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const kinds = listed(enabledTypes(types).map((type) => type.work.many.toLowerCase()));
  return (
    <Section title="Matching files">
      <div className="flex flex-col gap-3">
        <p>
          Automatic searches for a root&apos;s {kinds} wait until its files are matched. A large
          library can take a few hours.
        </p>
        {run.roots.length > 0 && (
          <ul aria-label="Matching files" className="flex flex-col gap-1">
            {run.roots.map((root) => (
              <RootMatched key={root.root} root={root} />
            ))}
          </ul>
        )}
      </div>
    </Section>
  );
}
