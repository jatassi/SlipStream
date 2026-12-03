import { useSuspenseQueries, useSuspenseQuery } from "@tanstack/react-query";
import { Link, useNavigate, useSearch } from "@tanstack/react-router";
import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type { RequestsMemberRequest } from "../api/gen/model";
import {
  getGetMyRequestSuspenseQueryOptions,
  getListMyRequestsQueryKey,
  listMyRequests,
  setMyRequestEmails,
} from "../api/gen/query/requests/requests";
import { myAccess } from "../media-servers/access/portal";
import { memberStatus, useMemberContext } from "../portal/context";
import { LimitLine } from "../portal/limit-line";
import { keyOf, usePortalMine } from "../portal/mine";
// oxlint-disable-next-line import/max-dependencies -- the Request chapter lays out search, the limit, others' Requests, the made Request and the email choice
import { PosterTile } from "../portal/poster-tile";
import { MemberRequestRow } from "../portal/request-row";
import { PortalSearch } from "../portal/search/portal-search";
import { placeOf, standingOfRequest } from "../portal/standing";
import { useAccount } from "../session/session";
import { Button } from "../ui/button";
import { Section } from "../ui/section";
import { Switch } from "../ui/switch";
import { toast } from "../ui/toast";
import { StepActions, StepHead } from "./frame";
import { useWorkSheet } from "./library-steps";
import type { WelcomeStepProps } from "./steps";

const othersShown = 6;

function othersOf(view: "pending" | "in-progress") {
  const params = { scope: "all", view, sort: "newest" } as const;
  return {
    queryKey: getListMyRequestsQueryKey(params),
    queryFn: ({ signal }: { signal: AbortSignal }) => listMyRequests(params, { signal }),
  };
}

/** The active Requests other Members made most recently. */
function useOthersRequested(): readonly RequestsMemberRequest[] {
  const [pending, inProgress] = useSuspenseQueries({
    queries: [othersOf("pending"), othersOf("in-progress")],
  });
  return [...pending.data.rows, ...inProgress.data.rows]
    .filter((request) => !request.mine && !request.gone)
    .toSorted((a, b) => b.madeAt.localeCompare(a.madeAt))
    .slice(0, othersShown);
}

function OthersRequested({ onPick }: { onPick: (request: RequestsMemberRequest) => void }) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const others = useOthersRequested();
  if (others.length === 0) {
    return null;
  }
  return (
    <Section title="Others requested">
      <ul className="grid grid-cols-3 gap-x-3 gap-y-5">
        {others.map((request) => {
          const key = keyOf(request.contentType, request.key);
          return (
            <PosterTile
              key={request.id}
              work={{ ...request, year: null }}
              place={placeOf(standingOfRequest(request), key, index)}
              ctx={ctx}
              link={
                <Link
                  to="/portal/works/$contentType/$key"
                  params={{ contentType: request.contentType, key: request.key }}
                  onClick={(event) => {
                    event.preventDefault();
                    onPick(request);
                  }}
                />
              }
            />
          );
        })}
      </ul>
    </Section>
  );
}

const orList = new Intl.ListFormat("en", { type: "disjunction" });

/** Joining's Request step: search, the limit, and what others requested. A made Request moves on to Requested. */
export function RequestStep() {
  const navigate = useNavigate();
  const status = useSuspenseQuery(memberStatus()).data;
  const admin = useSuspenseQuery(myAccess()).data.rows[0]?.adminName;
  const nouns = orList.format(status.types.map(({ noun }) => noun.one.toLowerCase()));
  const grows =
    admin === undefined
      ? "The library grows with your Requests."
      : `${admin}'s library grows with your Requests.`;
  const { pick, sheet } = useWorkSheet({
    requesting: true,
    onMade: ({ request }) => {
      void navigate({
        to: "/welcome/$step",
        params: { step: "requested" },
        search: { request: request.id },
      });
    },
  });
  return (
    <>
      <StepHead
        title="Now request something that isn't here"
        lead={`${grows} Try a ${nouns} you've wanted to see.`}
      />
      <div className="flex flex-col gap-2">
        <PortalSearch
          at="page"
          onPick={({ contentType, workKey }) => {
            void pick({ contentType, key: workKey });
          }}
        />
        <LimitLine />
      </div>
      <OthersRequested
        onPick={({ contentType, key }) => {
          void pick({ contentType, key });
        }}
      />
      {sheet}
    </>
  );
}

function EmailSwitch() {
  const { emailWhenReady } = useSuspenseQuery(memberStatus()).data;
  const { email } = useAccount();
  const [chosen, setChosen] = useState<boolean | null>(null);
  const choose = async (on: boolean) => {
    setChosen(on);
    try {
      await setMyRequestEmails({ on });
    } catch (error) {
      setChosen(null);
      toast(sentenceOf(error), { kind: "fail" });
    }
  };
  return (
    <div className="flex flex-col gap-1">
      <Switch
        label="Email me when it's ready to watch"
        checked={chosen ?? emailWhenReady}
        onCheckedChange={(on) => {
          void choose(on);
        }}
      />
      <p className="text-small text-muted">To {email}. Change this in Your Account.</p>
    </div>
  );
}

/** Joining's Requested step: the Request just made with its live stage, and the email choice. */
export function RequestedStep({ next, ahead }: WelcomeStepProps) {
  const { request: id } = useSearch({ from: "/welcome/$step" });
  if (id === undefined) {
    throw new Error("Requested shows only with the Request in its address");
  }
  const request = useSuspenseQuery(getGetMyRequestSuspenseQueryOptions(id)).data;
  const { mailSetUp } = useSuspenseQuery(memberStatus()).data;
  return (
    <>
      <StepHead
        title={`You requested ${request.label}`}
        lead="Here's where it is. You can check any time under Requests."
      />
      <MemberRequestRow request={request} />
      {mailSetUp && <EmailSwitch />}
      <StepActions>
        <Button look="primary" onClick={next}>
          Next: {ahead}
        </Button>
      </StepActions>
    </>
  );
}
