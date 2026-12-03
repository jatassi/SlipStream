import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, useRouter } from "@tanstack/react-router";
import { useState } from "react";

import type { RequestsMemberWork } from "../../api/gen/model";
import { myAccess } from "../../media-servers/access/portal";
import { Button } from "../../ui/button";
import { Callout } from "../../ui/callout";
import { Section } from "../../ui/section";
import { Tray, flushInTray } from "../../ui/tray";
import { Overview } from "../../works/page/overview";
// oxlint-disable-next-line import/max-dependencies -- the page lays out the hero, Your Request, Where to watch, the levels, About and the sheet
import { closedWords, typeOf, useMemberContext } from "../context";
import { keyOf, usePortalMine } from "../mine";
import { MemberRequestRow } from "../request-row";
import { notOutWords } from "../sheet/facts";
import { RequestSheet } from "../sheet/request-sheet";
import { actionOf, placeOf } from "../standing";
import { About } from "./about";
import { MemberHero, outDayOf } from "./hero";
import { Seasons } from "./seasons";

/** The caller's own Request for the Work, or the one they follow, linking to its page. */
function YourRequest({ work }: { work: RequestsMemberWork }) {
  const router = useRouter();
  const request =
    work.requests.find(({ mine }) => mine) ?? work.requests.find(({ following }) => following);
  if (request === undefined) {
    return null;
  }
  const { href } = router.buildLocation({
    to: "/portal/requests/$id",
    params: { id: request.id },
  });
  return (
    <Tray title="Your Request">
      <div className={flushInTray}>
        <MemberRequestRow request={request} href={href} />
      </div>
    </Tray>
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
 * A Work's page as a Member sees it: the hero with its one ink action, Not
 * out yet, Your Request, Where to watch, the levels of a many-Item Work, and
 * About. The request sheet draws from this same read.
 */
export function WorkPage({ work }: { work: RequestsMemberWork }) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const type = typeOf(ctx, work.contentType);
  const place = placeOf(work.standing, keyOf(work.contentType, work.key), index);
  const placed = { contentType: work.contentType, standing: work.standing };
  const action = actionOf(place, placed, ctx);
  const closed =
    ctx.gate === "open" || actionOf(place, placed, { ...ctx, gate: "open" }).kind === "none"
      ? null
      : closedWords[ctx.gate];
  const [sheet, setSheet] = useState(false);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-4">
        <MemberHero
          work={work}
          type={type}
          action={action}
          closed={closed}
          onSheet={() => {
            setSheet(true);
          }}
        />
        {work.overview !== "" && <Overview text={work.overview} />}
        {work.standing.unreleased && (
          <Callout tone="wait" chip="Not out yet">
            {notOutWords(outDayOf(work), ctx.today, ctx.gate)}
          </Callout>
        )}
      </div>
      <YourRequest work={work} />
      {!ctx.admin && <WhereToWatch />}
      {type.items !== "one" && <Seasons levels={work.levels} type={type} today={ctx.today} />}
      <About type={type} work={work} />
      <RequestSheet work={work} open={sheet} onOpenChange={setSheet} />
    </div>
  );
}
