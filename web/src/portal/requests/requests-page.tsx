import { Link } from "@tanstack/react-router";

import type { ListMyRequestsScope } from "../../api/gen/model";
import { Page } from "../../shell/page";
import { PageTabs, pageTab } from "../../ui/page-tabs";
import { SegmentCount, Segmented } from "../../ui/segmented";
import { usePortalMine } from "../mine";
import { type Asked, type RequestsParams, requestViews } from "./lists";
import { NothingRequested, Rows } from "./request-rows";
import { SortMenu } from "./sort-menu";

const scopes = [
  { value: "mine", label: "Mine" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: ListMyRequestsScope; label: string }[];

/**
 * The views as links. The view the page opened on stays out of its own
 * link, so the router marks it current while the address names none.
 */
function Views({
  params,
  asked,
  onParams,
}: {
  params: RequestsParams;
  asked: Asked;
  onParams: (params: Asked) => void;
}) {
  const { counts } = usePortalMine();
  return (
    <div className="flex max-w-narrow items-start gap-3">
      <div className="min-w-0 flex-1">
        <PageTabs label="Views">
          {requestViews.map(({ view, label, count }) => (
            <Link
              key={view}
              to="/portal/requests"
              search={{
                ...asked,
                view: asked.view === undefined && view === params.view ? undefined : view,
              }}
              className={pageTab}
            >
              {label}
              {params.scope === "mine" && <SegmentCount count={counts[count]} />}
            </Link>
          ))}
        </PageTabs>
      </div>
      <SortMenu
        sort={params.sort}
        onSort={(sort) => {
          onParams({ sort });
        }}
      />
    </div>
  );
}

/**
 * Requests: Mine or All in an order, one view of them at a time, 50 rows to
 * a page and more on scroll. Each row opens its Request's page.
 */
export function RequestsPage({
  params,
  asked,
  onParams,
}: {
  params: RequestsParams;
  asked: Asked;
  onParams: (params: Asked) => void;
}) {
  const { counts } = usePortalMine();
  const controls = (
    <Segmented
      label="Whose Requests"
      options={scopes}
      value={params.scope}
      onValueChange={(scope) => {
        onParams({ scope });
      }}
    />
  );
  return (
    <Page beside={controls}>
      <Views params={params} asked={asked} onParams={onParams} />
      {params.scope === "mine" && counts.total === 0 ? (
        <NothingRequested />
      ) : (
        <Rows params={params} />
      )}
    </Page>
  );
}
