import {
  type InfiniteData,
  type UseInfiniteQueryResult,
  infiniteQueryOptions,
  useSuspenseInfiniteQuery,
  useSuspenseQuery,
} from "@tanstack/react-query";

import type {
  ListMemberLibraryParams,
  RequestsLibraryPage,
  RequestsMemberStatus,
} from "../../api/gen/model";
import {
  getListMemberLibraryQueryKey,
  listMemberLibrary,
} from "../../api/gen/query/requests/requests";
import { Button } from "../../ui/button";
import { Empty } from "../../ui/empty";
import { NextOnScroll } from "../../ui/next-on-scroll";
import { Section } from "../../ui/section";
import { Select } from "../../ui/select";
import { memberStatus } from "../context";
import type { PortalSearchParams } from "./params";
// oxlint-disable-next-line import/max-dependencies -- the library lays out its order, its grid and its paging
import { PosterGrid } from "./poster-grid";

type Sort = NonNullable<ListMemberLibraryParams["sort"]>;

// The key extends the generated one, so files.ready-changed starts every loaded page again.

/** The Works ready to watch, a page at a time. */
export const libraryPages = (params: Omit<ListMemberLibraryParams, "cursor" | "limit">) =>
  infiniteQueryOptions({
    queryKey: [...getListMemberLibraryQueryKey(params), "pages"],
    queryFn: ({ pageParam, signal }) =>
      listMemberLibrary({ ...params, ...(pageParam !== "" && { cursor: pageParam }) }, { signal }),
    initialPageParam: "",
    getNextPageParam: (page: RequestsLibraryPage) => page.next,
  });

/** The next page as the end of the grid scrolls into view, or a retry row when it failed. */
export function MorePages({
  pages,
}: {
  pages: Pick<
    UseInfiniteQueryResult<InfiniteData<RequestsLibraryPage>>,
    "hasNextPage" | "isFetchingNextPage" | "isFetchNextPageError" | "fetchNextPage"
  >;
}) {
  if (!pages.hasNextPage) {
    return null;
  }
  const next = () => {
    void pages.fetchNextPage();
  };
  if (pages.isFetchNextPageError) {
    return (
      <Empty
        look="row"
        action={
          <Button busy={pages.isFetchingNextPage} onClick={next}>
            Try again
          </Button>
        }
      >
        The next page didn&apos;t load.
      </Empty>
    );
  }
  return <NextOnScroll onNext={next} />;
}

const orList = new Intl.ListFormat("en", { type: "disjunction" });

/** "Search for a movie or series to request it.", by the requestable types' nouns; empty with none. */
export const searchToRequest = ({ types }: RequestsMemberStatus) =>
  types.length === 0
    ? ""
    : ` Search for a ${orList.format(types.map(({ noun }) => noun.one.toLowerCase()))} to request it.`;

const sorts = [
  { value: "added", label: "Recently added" },
  { value: "title", label: "Title" },
] as const satisfies readonly { value: Sort; label: string }[];

/** Search with no words: every Work ready to watch, in the chosen order. */
export function LibraryGrid({
  params,
  onSort,
}: {
  params: PortalSearchParams;
  onSort: (sort: Sort) => void;
}) {
  const sort = params.sort ?? "added";
  const pages = useSuspenseInfiniteQuery(
    libraryPages({
      sort,
      ...(params.type !== undefined && { contentType: params.type }),
    }),
  );
  const rows = pages.data.pages.flatMap((page) => page.rows);
  const status = useSuspenseQuery(memberStatus()).data;
  return (
    <Section
      title="Ready to watch"
      action={<Select label="Sort by" options={sorts} value={sort} onValueChange={onSort} />}
    >
      {rows.length === 0 ? (
        <Empty look="sheet">{`Nothing is ready to watch yet.${searchToRequest(status)}`}</Empty>
      ) : (
        <>
          <PosterGrid works={rows} />
          <MorePages pages={pages} />
        </>
      )}
    </Section>
  );
}
