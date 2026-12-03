import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import type { RequestsMemberRequest } from "../../api/gen/model";
import { getGetMemberWorkQueryKey, getMemberWork } from "../../api/gen/query/requests/requests";
import { Button } from "../../ui/button";
import type { Lead } from "./lead";

const requests = (n: number) => (n === 1 ? "Request" : "Requests");

const words: { readonly [K in Lead["kind"]]: (lead: Extract<Lead, { kind: K }>) => string } = {
  sharing: ({ admin, server }) => `${admin} is sharing ${server} with you.`,
  ready: ({ request, more }) =>
    more === 0
      ? `${request.label} is ready to watch.`
      : `${request.label} and ${String(more)} more are ready to watch.`,
  downloading: ({ n }) => `SlipStream is downloading ${String(n)} of your ${requests(n)}.`,
  delayed: ({ n }) =>
    n === 1 ? "1 of your Requests is Delayed." : `${String(n)} of your Requests are Delayed.`,
  searching: ({ n }) => `SlipStream is searching for ${String(n)} of your ${requests(n)}.`,
  pending: ({ n }) =>
    n === 1
      ? "1 of your Requests waits for an Admin to approve it."
      : `${String(n)} of your Requests wait for an Admin to approve them.`,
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
