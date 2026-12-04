import { useState } from "react";
import { z } from "zod";

import { isProblem, sentenceOf } from "../api/errors";
import type { RequestsFollowable, RequestsMade, RequestsOpenIn } from "../api/gen/model";
import { followRequest } from "../api/gen/query/requests/requests";
import { RequestsFollowable as Followable } from "../api/gen/zod/slipStream.schemas.zod";
import { type IsoDay, isoDay, outDayWords } from "../format/days";
import { Button } from "../ui/button";
import { toast } from "../ui/toast";
import { type LimitFacts, overLimitWords } from "./limit-line";

/** What a create answered, worded: approved reads done, everything else info. */
export type Answer = {
  readonly kind: "done" | "info";
  readonly words: string;
  /** The active Requests that already name some of it, to follow. */
  readonly follow: readonly RequestsFollowable[];
  /** It's ready to watch already, so Open in leads. */
  readonly watch: boolean;
  /** Requesting again can still help: the create was refused and the answer offers nothing in its place. */
  readonly retry: boolean;
  /** It says more than the Request's row shows: a limit, a release day or who already requested it. */
  readonly news: boolean;
};

/** The facts an answer reads beside the made Request: the limits before it, and the day the page says it comes out. */
export type AnswerFacts = LimitFacts & {
  readonly outDay: IsoDay | null;
  readonly today: IsoDay;
};

const list = new Intl.ListFormat("en", { type: "conjunction" });

const names = (covered: readonly RequestsFollowable[]) =>
  list.format([...new Set(covered.map(({ requester }) => requester ?? "Someone"))]);

const overLimit = ({ request }: RequestsMade, facts: AnswerFacts) =>
  overLimitWords(request.contentType, "This one", facts);

function pendingWords(made: RequestsMade, facts: AnswerFacts) {
  const lead = overLimit(made, facts) ?? "Your Request waits for an Admin to approve it.";
  return facts.outDay === null
    ? lead
    : `${lead} It comes out on ${outDayWords(facts.outDay, facts.today, "sentence")}.`;
}

function approvedWords({ request }: RequestsMade, { today }: AnswerFacts) {
  if (!request.unreleased) {
    return "Your Request is approved.";
  }
  return request.releaseDay === null
    ? "Your Request is approved. It doesn't have a release date yet."
    : `Your Request is approved. It comes out on ${outDayWords(isoDay(request.releaseDay), today, "sentence")}.`;
}

/** A made Request's answer, with who already requested some of it. */
export function madeAnswer(made: RequestsMade, facts: AnswerFacts): Answer {
  const pending = made.request.stage === "pending";
  const lead = pending ? pendingWords(made, facts) : approvedWords(made, facts);
  const covered =
    made.covered.length === 0 ? "" : ` ${names(made.covered)} already requested some of this.`;
  return {
    kind: pending ? "info" : "done",
    words: `${lead}${covered}`,
    follow: made.covered.filter(({ following }) => !following),
    watch: false,
    retry: false,
    news:
      made.covered.length > 0 ||
      made.request.unreleased ||
      (pending && (facts.outDay !== null || overLimit(made, facts) !== undefined)),
  };
}

const Carried = z.object({ requests: z.array(Followable).nullish() });

/** A refused create's answer: the problem's own sentence, with the Requests to follow or Open in. */
export function refusedAnswer(error: unknown): Answer {
  const carried = isProblem(error, "already_requested") ? Carried.safeParse(error.body) : undefined;
  const requests = carried?.success === true ? (carried.data.requests ?? []) : [];
  const watch = isProblem(error, "already_available");
  return {
    kind: "info",
    words: sentenceOf(error),
    follow: requests,
    watch,
    retry: requests.length === 0 && !watch,
    news: true,
  };
}

async function follow(id: string): Promise<boolean> {
  try {
    await followRequest(id);
    return true;
  } catch (error) {
    toast(sentenceOf(error), { kind: "fail" });
    return false;
  }
}

const openInWords = (link: RequestsOpenIn) => `Open in ${link.app}`;

/** The answer as a toast, from a poster grid: its one action is Follow, else Open in. */
export function toastAnswer(answer: Answer, openIn: readonly RequestsOpenIn[]): void {
  const [only] = answer.follow;
  const [first] = openIn;
  if (answer.follow.length === 1 && only !== undefined) {
    toast(answer.words, {
      kind: answer.kind,
      action: { label: "Follow", onClick: () => void follow(only.id) },
    });
    return;
  }
  if (answer.watch && first !== undefined) {
    toast(answer.words, {
      kind: answer.kind,
      action: {
        label: openInWords(first),
        onClick: () => {
          window.open(first.url, "_blank", "noopener");
        },
      },
    });
    return;
  }
  toast(answer.words, { kind: answer.kind });
}

function FollowButton({ request, many }: { request: RequestsFollowable; many: boolean }) {
  const [busy, setBusy] = useState(false);
  const [followed, setFollowed] = useState(false);
  const act = async () => {
    setBusy(true);
    setFollowed(await follow(request.id));
    setBusy(false);
  };
  if (followed) {
    return <Button disabled>Following</Button>;
  }
  return (
    <Button
      busy={busy}
      onClick={() => {
        void act();
      }}
    >
      {many ? `Follow ${request.requester ?? "Former Member"}'s Request` : "Follow"}
    </Button>
  );
}

/** The answer as a line under a Work page's action or in the request sheet, with Follow for each covered Request and Open in. */
export function AnswerLine({
  answer,
  openIn,
}: {
  answer: Answer;
  openIn: readonly RequestsOpenIn[];
}) {
  const links = answer.watch ? openIn : [];
  return (
    <div className="flex flex-col gap-2">
      <p className="text-body text-text">{answer.words}</p>
      {answer.follow.length + links.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {answer.follow.map((request) => (
            <FollowButton key={request.id} request={request} many={answer.follow.length > 1} />
          ))}
          {links.map((link) => (
            <Button
              key={link.url}
              nativeButton={false}
              // oxlint-disable-next-line jsx-a11y/control-has-associated-label -- the Button fills the link with its label
              render={<a href={link.url} target="_blank" rel="noreferrer" />}
            >
              {openInWords(link)}
            </Button>
          ))}
        </div>
      )}
    </div>
  );
}
