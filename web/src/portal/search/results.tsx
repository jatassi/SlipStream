import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { z } from "zod";

import { isProblem, sentenceOf } from "../../api/errors";
import { countWords } from "../../format";
import { useClockValue } from "../../ui/clock";
import { Empty } from "../../ui/empty";
import { Section } from "../../ui/section";
import { Skeleton } from "../../ui/skeleton";
import { useMemberContext } from "../context";
// oxlint-disable-next-line import/max-dependencies -- the results lay out both reads, their problems and the grids
import { keyOf } from "../mine";
import { MorePages, libraryPages } from "./library-grid";
import { PosterGrid } from "./poster-grid";
import { missingWords, requestableQuery } from "./suggestions";

const Carried = z.object({ seconds: z.number() });

const seconds = { one: "second", many: "seconds" } as const;

function Countdown({ wait }: { wait: number }) {
  const [until] = useState(() => Date.now() + wait * 1000);
  const left = useClockValue("second", (now) =>
    Math.max(0, Math.ceil((until - now.getTime()) / 1000)),
  );
  return (
    <>
      That&apos;s more searches than a minute allows.
      {left > 0 && ` Try again in ${countWords(left, seconds)}.`}
    </>
  );
}

/** Why the catalog search failed: S40 (Requests and approval)'s sentence, counting down at the search limit. */
export function SearchProblem({ error }: { error: unknown }) {
  const carried = isProblem(error, "searching_too_often")
    ? Carried.safeParse(error.body)
    : undefined;
  return carried?.success === true ? (
    <Countdown wait={carried.data.seconds} />
  ) : (
    <>{sentenceOf(error)}</>
  );
}

const loading = <Skeleton label="Loading the results" shape="grid" posters="small" />;

/**
 * The full results for the words: Works ready to watch from the library,
 * which works while the catalog is down, then Works to request that the
 * first section leaves out.
 */
export function Results({ q, type }: { q: string; type: string | undefined }) {
  const ctx = useMemberContext();
  const pages = useInfiniteQuery(
    libraryPages({ q, ...(type !== undefined && { contentType: type }) }),
  );
  const found = useQuery({
    ...requestableQuery(q, type),
    enabled: ctx.gate === "open",
  });
  const ready = pages.data?.pages.flatMap((page) => page.rows);
  const shown = new Set(ready?.map((row) => keyOf(row.contentType, row.key)));
  const requestable = found.data?.results.filter(
    (work) => !shown.has(keyOf(work.contentType, work.key)),
  );
  const missing = found.data === undefined ? null : missingWords(found.data.missing, ctx);
  const requestsDone = ctx.gate !== "open" || requestable !== undefined;
  const nothing = ready?.length === 0 && requestsDone && (requestable ?? []).length === 0;
  return (
    <>
      {ready === undefined &&
        (pages.isError ? <Empty look="sheet">{sentenceOf(pages.error)}</Empty> : loading)}
      {ready !== undefined && ready.length > 0 && (
        <Section title="Ready to watch">
          <PosterGrid works={ready} />
          <MorePages pages={pages} />
        </Section>
      )}
      {ctx.gate === "open" && found.isPending && loading}
      {found.isError && (
        <Section title="Request">
          <Empty look="sheet">
            <SearchProblem error={found.error} />
          </Empty>
        </Section>
      )}
      {requestable !== undefined && requestable.length > 0 && (
        <Section title="Request">
          <PosterGrid works={requestable} />
        </Section>
      )}
      {nothing && (
        <Empty look="sheet">
          {`Nothing matches "${q}". Check the spelling, or search for its original title.`}
        </Empty>
      )}
      {missing !== null && <p className="text-body text-muted">{missing}</p>}
    </>
  );
}
