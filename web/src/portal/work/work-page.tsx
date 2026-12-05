import { useSuspenseQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import type { RequestsMemberWork } from "../../api/gen/model";
import { myAccess } from "../../media-servers/access/portal";
import { Button } from "../../ui/button";
import { Section } from "../../ui/section";
import { Overview } from "../../works/page/overview";
import { closedWords, typeOf, useMemberContext } from "../context";
import { type MineIndex, keyOf, usePortalMine } from "../mine";
// oxlint-disable-next-line import/max-dependencies -- the page lays out the hero, Your Request, Where to watch, the levels, About and the sheet
import { MemberRequestRow } from "../request-row";
import { RequestTray } from "../request-tray";
import { leftToPick } from "../sheet/facts";
import { RequestSheet } from "../sheet/request-sheet";
import { type Action, actionOf, placeOf } from "../standing";
import { useMemberSubtitles } from "../subtitles/report-button";
import { About } from "./about";
import { MemberHero } from "./hero";
import { Seasons } from "./seasons";

/**
 * The Request the page is about for the caller: their own or the one they
 * follow, from the live lists the hero's action reads and then the Work
 * read, which a Work the library doesn't hold never reads again, else the
 * one they can follow.
 */
function YourRequest({
  work,
  action,
  index,
}: {
  work: RequestsMemberWork;
  action: Action;
  index: MineIndex;
}) {
  const offered = action.kind === "follow" ? action.id : null;
  const request =
    index.get(keyOf(work.contentType, work.key)) ??
    work.requests.find(({ mine }) => mine) ??
    work.requests.find(({ following }) => following) ??
    work.requests.find(({ id }) => id === offered);
  if (request === undefined) {
    return null;
  }
  const title = request.mine
    ? "Your Request"
    : request.following
      ? "Request you follow"
      : "Request you can follow";
  return (
    <RequestTray title={title}>
      <MemberRequestRow request={request} />
    </RequestTray>
  );
}

/** A line to the Watch step while the Member's access to a Media Server isn't ready. */
function WhereToWatch() {
  const pending = useSuspenseQuery(myAccess()).data.rows.filter((row) => row.pending);
  if (pending.length === 0) {
    return null;
  }
  return (
    <Section title="Where to watch">
      <div className="flex flex-wrap items-center gap-3">
        <p className="text-text">Your access to watch isn&apos;t ready yet.</p>
        <Button
          nativeButton={false}
          render={<Link to="/welcome/$step" params={{ step: "watch" }} />}
        >
          See what&apos;s next
        </Button>
      </div>
    </Section>
  );
}

/**
 * A Work's page as a Member sees it: the hero with its one ink action, Your
 * Request, Where to watch, the levels of a many-Item Work, and About. The
 * request sheet draws from this same read; Report subtitles draws from the
 * Member's subtitles read beside it.
 */
export function WorkPage({ work }: { work: RequestsMemberWork }) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const type = typeOf(ctx, work.contentType);
  const place = placeOf(work.standing, keyOf(work.contentType, work.key), index);
  const placed = {
    contentType: work.contentType,
    standing: work.standing,
    more: leftToPick(work),
  };
  const action = actionOf(place, placed, ctx);
  const closed =
    ctx.gate === "open" || actionOf(place, placed, { ...ctx, gate: "open" }).kind === "none"
      ? null
      : closedWords[ctx.gate];
  const [sheet, setSheet] = useState(false);
  const subtitles = useMemberSubtitles(work.contentType, work.key, work.inLibrary);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-4">
        <MemberHero
          work={work}
          type={type}
          action={action}
          closed={closed}
          subtitles={subtitles}
          onSheet={() => {
            setSheet(true);
          }}
        />
        {work.overview !== "" && <Overview text={work.overview} />}
      </div>
      <YourRequest work={work} action={action} index={index} />
      {!ctx.admin && <WhereToWatch />}
      {type.items !== "one" && (
        <Seasons levels={work.levels} type={type} today={ctx.today} subtitles={subtitles} />
      )}
      <About type={type} work={work} />
      <RequestSheet work={work} open={sheet} onOpenChange={setSheet} />
    </div>
  );
}
