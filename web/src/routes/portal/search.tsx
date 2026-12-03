import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { getListContentTypesSuspenseQueryOptions } from "../../api/gen/query/works/works";
import { ensureQuery } from "../../api/query-client";
import { type RequestGate, memberStatus, useMemberContext } from "../../portal/context";
import { LimitLine } from "../../portal/limit-line";
import { LibraryGrid, libraryPages } from "../../portal/search/library-grid";
import { type PortalSearchParams, portalSearch, wordsOf } from "../../portal/search/params";
import { PortalSearch } from "../../portal/search/portal-search";
import { Results } from "../../portal/search/results";
// oxlint-disable-next-line import/max-dependencies -- the page lays out the field, the limit, the kinds of media and the library or the results
import { Page } from "../../shell/page";
import { Segmented } from "../../ui/segmented";
import { Skeleton } from "../../ui/skeleton";

export const Route = createFileRoute("/portal/search")({
  staticData: { title: "Search" },
  validateSearch: portalSearch,
  loaderDeps: ({ search }) => ({
    q: wordsOf(search),
    type: search.type,
    sort: search.sort,
  }),
  loader: ({ context: { queryClient }, deps: { q, type, sort } }) =>
    Promise.all([
      ensureQuery(queryClient, memberStatus()),
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
      q === undefined &&
        queryClient.infiniteQuery({
          ...libraryPages({
            sort: sort ?? "added",
            ...(type !== undefined && { contentType: type }),
          }),
          staleTime: "static",
        }),
    ]),
  pendingComponent: () => <Skeleton label="Loading Search" shape="grid" posters="small" />,
  component: Search,
});

/** Why a Member can't request, leading Search in place of its request actions. */
const closedWords: { readonly [G in Exclude<RequestGate, "open">]: string } = {
  off: "An Admin has turned Requests off. You can't request anything right now.",
  none: "You can't request anything right now.",
};

/** "Kinds of media": All, then each requestable type by its plural noun; none with one type. */
function KindsOfMedia({
  type,
  onType,
}: {
  type: string | undefined;
  onType: (type: string | undefined) => void;
}) {
  const { types } = useSuspenseQuery(memberStatus()).data;
  if (types.length < 2) {
    return null;
  }
  return (
    <Segmented
      label="Kinds of media"
      value={type ?? ""}
      onValueChange={(value) => {
        onType(value === "" ? undefined : value);
      }}
      options={[
        { value: "", label: "All" },
        ...types.map(({ contentType, noun }) => ({
          value: contentType,
          label: noun.many,
        })),
      ]}
    />
  );
}

function Search() {
  const params = Route.useSearch();
  const navigate = Route.useNavigate();
  const { gate } = useMemberContext();
  const q = wordsOf(params);
  const go = (next: PortalSearchParams) => {
    void navigate({ search: { ...params, ...next } });
  };
  return (
    <Page>
      <div className="flex flex-col gap-4">
        <PortalSearch at="page" params={params} />
        <LimitLine />
        {gate !== "open" && <p className="text-body text-text">{closedWords[gate]}</p>}
        <KindsOfMedia
          type={params.type}
          onType={(type) => {
            go({ type });
          }}
        />
        {q === undefined ? (
          <LibraryGrid
            params={params}
            onSort={(sort) => {
              go({ sort });
            }}
          />
        ) : (
          <Results q={q} type={params.type} />
        )}
      </div>
    </Page>
  );
}
