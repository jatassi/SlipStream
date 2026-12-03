import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { sentenceOf } from "../api/errors";
import type { RequestsMade, RequestsMemberWork } from "../api/gen/model";
import {
  getGetMemberWorkSuspenseQueryOptions,
  getListMemberLibrarySuspenseQueryOptions,
} from "../api/gen/query/requests/requests";
import { ensureQuery } from "../api/query-client";
import { myAccess } from "../media-servers/access/portal";
import { typeOf, useMemberContext } from "../portal/context";
import { keyOf, usePortalMine } from "../portal/mine";
// oxlint-disable-next-line import/max-dependencies -- What's here lays out the library's posters and the sheets a pick opens
import { PosterTile } from "../portal/poster-tile";
import { RequestSheet } from "../portal/sheet/request-sheet";
import { actionOf, placeOf } from "../portal/standing";
import { OpenInButtons } from "../portal/work/hero";
import { Button } from "../ui/button";
import { Sheet } from "../ui/sheet";
import { useShell } from "../ui/shell-context";
import { toast } from "../ui/toast";
import { factsLine } from "../works/page/facts";
import { Overview } from "../works/page/overview";
import { StepActions, StepHead } from "./frame";
import type { WelcomeStepProps } from "./steps";

type Picked = { readonly contentType: string; readonly key: string };

/** A Work's facts, overview and Open in, beside the step. */
function PeekSheet({
  work,
  open,
  onOpenChange,
}: {
  work: RequestsMemberWork;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const type = typeOf(useMemberContext(), work.contentType);
  return (
    <Sheet
      title={work.label}
      description={factsLine(type, work.fields)}
      open={open}
      onOpenChange={onOpenChange}
    >
      <div className="flex flex-col gap-4">
        {work.overview !== "" && <Overview text={work.overview} />}
        {work.openIn.length > 0 && (
          <div className="flex flex-wrap gap-2">
            <OpenInButtons links={work.openIn} />
          </div>
        )}
      </div>
    </Sheet>
  );
}

/**
 * The sheet a pick opens: the request sheet where the Work offers Request,
 * when `requesting`, else the peek. The read is cached before it opens.
 */
function WorkSheet({
  picked,
  requesting,
  open,
  onOpenChange,
  onMade,
}: {
  picked: Picked;
  requesting: boolean;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onMade?: ((made: RequestsMade) => void) | undefined;
}) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const work = useSuspenseQuery(
    getGetMemberWorkSuspenseQueryOptions(picked.contentType, picked.key),
  ).data;
  const action = actionOf(
    placeOf(work.standing, keyOf(work.contentType, work.key), index),
    work,
    ctx,
  );
  const offers = action.kind === "request" || action.kind === "request-more";
  if (requesting && offers) {
    return <RequestSheet work={work} open={open} onOpenChange={onOpenChange} onMade={onMade} />;
  }
  return <PeekSheet work={work} open={open} onOpenChange={onOpenChange} />;
}

/**
 * A Work's sheet over a Joining step. `pick` reads the Work first, and a
 * read that fails shows its problem as a toast in place of the sheet.
 */
export function useWorkSheet({
  requesting,
  onMade,
}: {
  requesting: boolean;
  onMade?: ((made: RequestsMade) => void) | undefined;
}) {
  const queryClient = useQueryClient();
  const [picked, setPicked] = useState<Picked | null>(null);
  const [open, setOpen] = useState(false);
  const pick = async (work: Picked) => {
    try {
      await ensureQuery(
        queryClient,
        getGetMemberWorkSuspenseQueryOptions(work.contentType, work.key),
      );
      setPicked(work);
      setOpen(true);
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    }
  };
  const sheet =
    picked === null ? null : (
      <WorkSheet
        key={keyOf(picked.contentType, picked.key)}
        picked={picked}
        requesting={requesting}
        open={open}
        onOpenChange={setOpen}
        onMade={onMade}
      />
    );
  return { pick, sheet };
}

const grid = "grid grid-cols-3 gap-x-3 gap-y-5";

/** Joining's Library chapter: the newest Works ready to watch, each opening its peek. */
export function WhatsHereStep({ next, ahead }: WelcomeStepProps) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const { rows } = useSuspenseQuery(
    getListMemberLibrarySuspenseQueryOptions({ sort: "added" }),
  ).data;
  const app = useSuspenseQuery(myAccess()).data.rows[0]?.server.label;
  const see = useShell() === "phone" ? "Tap one to see it." : "Click one to see it.";
  const { pick, sheet } = useWorkSheet({ requesting: false });
  return (
    <>
      <StepHead
        title="Here's what's ready to watch"
        lead={app === undefined ? see : `${see} Open in ${app} to play it.`}
      />
      <ul aria-label="Ready to watch" className={grid}>
        {rows.map((work) => {
          const key = keyOf(work.contentType, work.key);
          return (
            <PosterTile
              key={key}
              work={work}
              place={placeOf(work.standing, key, index)}
              ctx={ctx}
              link={
                <Link
                  to="/portal/works/$contentType/$key"
                  params={{ contentType: work.contentType, key: work.key }}
                  onClick={(event) => {
                    event.preventDefault();
                    void pick(work);
                  }}
                />
              }
            />
          );
        })}
      </ul>
      {sheet}
      <StepActions>
        <Button look="primary" onClick={next}>
          Next: {ahead}
        </Button>
      </StepActions>
    </>
  );
}
