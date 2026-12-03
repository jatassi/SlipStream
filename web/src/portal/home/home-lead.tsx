import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import type { RequestsMemberRequest } from "../../api/gen/model";
import { getGetMemberWorkQueryKey, getMemberWork } from "../../api/gen/query/requests/requests";
import { Button } from "../../ui/button";
import type { Lead } from "./lead";

/** Some of the Member's Requests out of all In progress or Pending: "your Request", "your 2 Requests", "1 of your 2 Requests". */
function yours(n: number, of: number, your: "your" | "Your" = "your"): string {
  if (n < of) {
    return `${String(n)} of your ${String(of)} Requests`;
  }
  return of === 1 ? `${your} Request` : `${your} ${String(of)} Requests`;
}

const words: { readonly [K in Lead["kind"]]: (lead: Extract<Lead, { kind: K }>) => string } = {
  sharing: ({ admin, server }) => `${admin} is sharing ${server} with you.`,
  ready: ({ request, more }) =>
    more === 0
      ? `${request.label} is ready to watch.`
      : `${request.label} and ${String(more)} more are ready to watch.`,
  downloading: ({ n, of }) => `SlipStream is downloading ${yours(n, of)}.`,
  delayed: ({ n, of }) => `${yours(n, of, "Your")} ${n === 1 ? "is" : "are"} Delayed.`,
  searching: ({ n, of }) => `SlipStream is searching for ${yours(n, of)}.`,
  pending: ({ n, of }) =>
    n === 1
      ? `${yours(n, of, "Your")} waits for an Admin to approve it.`
      : `${yours(n, of, "Your")} wait for an Admin to approve them.`,
  find: () => "Find something to watch.",
};

function wordsOf<K extends Lead["kind"]>(lead: Extract<Lead, { kind: K }>): string {
  const say: (typeof words)[K] = words[lead.kind];
  return say(lead);
}

// The Work is in the library once its Request is Available, so reading it
// spends no search.
function OpenIn({ request }: { request: RequestsMemberRequest }) {
  const [first] =
    useQuery({
      queryKey: getGetMemberWorkQueryKey(request.contentType, request.key),
      queryFn: ({ signal }) => getMemberWork(request.contentType, request.key, { signal }),
    }).data?.openIn ?? [];
  if (first === undefined) {
    return null;
  }
  return (
    <Button
      look="primary"
      icon="external"
      nativeButton={false}
      // oxlint-disable-next-line jsx-a11y/control-has-associated-label -- the Button fills the link with its label
      render={<a href={first.url} target="_blank" rel="noreferrer" />}
    >
      Open in {first.app}
    </Button>
  );
}

function LeadAction({ lead }: { lead: Lead }) {
  if (lead.kind === "ready" && lead.more === 0) {
    return <OpenIn request={lead.request} />;
  }
  if (lead.kind === "find") {
    return (
      <Button look="primary" nativeButton={false} render={<Link to="/portal/search" />}>
        Search
      </Button>
    );
  }
  return null;
}

/** Home's one sentence about what matters now, and at most one action. */
export function HomeLead({ lead }: { lead: Lead }) {
  return (
    <div className="mb-6 flex flex-wrap items-center gap-x-4 gap-y-3">
      <p className="text-title text-text">{wordsOf(lead)}</p>
      <LeadAction lead={lead} />
    </div>
  );
}
