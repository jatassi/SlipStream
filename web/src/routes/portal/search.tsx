import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { closedWords, memberStatus, useMemberContext } from "../../portal/context";
import { LimitLine } from "../../portal/limit-line";
import { LibraryGrid, libraryPages } from "../../portal/search/library-grid";
import { type PortalSearchParams, portalSearch, wordsOf } from "../../portal/search/params";
import { PortalSearch } from "../../portal/search/portal-search";
import { Results } from "../../portal/search/results";
import { Page, PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";
// oxlint-disable-next-line import/max-dependencies -- the page lays out the field, a used-up limit, the kinds of media and the library or the results
import { Segmented } from "../../ui/segmented";

export const Route = createFileRoute("/portal/search")({
  staticData: { title: "Search" },
  validateSearch: portalSearch,
  loaderDeps: ({ search }) => ({
    q: wordsOf(search),
    type: search.type,
    sort: search.sort,
  }),
  loader: async ({ context: { queryClient }, deps: { q, type, sort } }) => {
    if (q === undefined) {
      await queryClient.infiniteQuery({
        ...libraryPages({
          sort: sort ?? "added",
          ...(type !== undefined && { contentType: type }),
        }),
        staleTime: "static",
      });
    }
  },
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading Search" shape="grid" posters="small" />,
  component: Search,
});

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
