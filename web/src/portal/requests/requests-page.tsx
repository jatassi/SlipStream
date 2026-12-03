import { Link } from "@tanstack/react-router";

import type { ListMyRequestsScope, ListMyRequestsSort } from "../../api/gen/model";
import { Page } from "../../shell/page";
import { PageTabs, pageTab } from "../../ui/page-tabs";
import { SegmentCount, Segmented } from "../../ui/segmented";
import { Select } from "../../ui/select";
import { usePortalMine } from "../mine";
import { type Asked, type RequestsParams, requestViews, sorts } from "./lists";
import { NothingRequested, Rows } from "./request-rows";

const scopes = [
  { value: "mine", label: "Mine" },
  { value: "all", label: "All" },
] as const satisfies readonly { value: ListMyRequestsScope; label: string }[];

/**
 * The views as links. The view the page opened on stays out of its own
 * link, so the router marks it current while the address names none.
 */
function Views({ params, asked }: { params: RequestsParams; asked: Asked }) {
  const { counts } = usePortalMine();
  return (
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
    <div className="flex flex-wrap items-end gap-3">
      <Segmented
        label="Whose Requests"
        options={scopes}
        value={params.scope}
        onValueChange={(scope) => {
          onParams({ scope });
        }}
      />
      <Select<ListMyRequestsSort>
        label="Sort by"
        options={sorts}
        value={params.sort}
        onValueChange={(sort) => {
          onParams({ sort });
        }}
      />
    </div>
  );
  return (
    <Page beside={controls}>
      <Views params={params} asked={asked} />
      {params.scope === "mine" && counts.total === 0 ? (
        <NothingRequested />
      ) : (
        <Rows params={params} />
      )}
    </Page>
  );
}
