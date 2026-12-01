import { useSuspenseInfiniteQuery } from "@tanstack/react-query";
import {
  Link,
  Outlet,
  createFileRoute,
  useChildMatches,
  useNavigate,
} from "@tanstack/react-router";

import type { ListRequestsView, RequestsViewCounts } from "../../../api/gen/model";
import { loadQueueSettings, queueQuery, useQueueSettings } from "../../../requests/queue";
import { Page, PagePending, useShellSlots } from "../../../shell/page";
import { Callout } from "../../../ui/callout";
import { PageTabs, pageTab } from "../../../ui/page-tabs";
import { SegmentCount, Segmented } from "../../../ui/segmented";
import { useShell } from "../../../ui/shell-context";

const queueViews = [
  {
    id: "pending",
    label: "Pending",
    to: "/requests/pending",
    route: "/_app/requests/pending",
    count: "pending",
  },
  {
    id: "in-progress",
    label: "In progress",
    to: "/requests/in-progress",
    route: "/_app/requests/in-progress",
    count: "inProgress",
  },
  {
    id: "available",
    label: "Available",
    to: "/requests/available",
    route: "/_app/requests/available",
    count: "available",
  },
  {
    id: "denied",
    label: "Denied",
    to: "/requests/denied",
    route: "/_app/requests/denied",
    count: "denied",
  },
] as const satisfies readonly {
  id: ListRequestsView;
  label: string;
  to: string;
  route: string;
  count: keyof RequestsViewCounts;
}[];

export const Route = createFileRoute("/_app/requests")({
  staticData: { title: "Requests" },
  loader: ({ context: { queryClient } }) => loadQueueSettings(queryClient),
  pendingComponent: () => <PagePending label="Loading Requests" shape="rows" lines={2} />,
  component: RequestsLayout,
});

function useCurrentView() {
  const shown = useChildMatches({ select: (matches) => matches[0]?.routeId });
  const current = queueViews.find((view) => view.route === shown);
  if (current === undefined) {
    throw new Error("Requests rendered outside its views");
  }
  return current;
}

const useCounts = (view: ListRequestsView): RequestsViewCounts => {
  const [first] = useSuspenseInfiniteQuery(queueQuery(view)).data.pages;
  if (first === undefined) {
    throw new Error("The Requests queue loaded no page");
  }
  return first.counts;
};

function OffBanner() {
  const navigate = useNavigate();
  if (useQueueSettings().open) {
    return null;
  }
  return (
    <div className="mb-4">
      <Callout
        tone="warn"
        chip="Off"
        subject="Requests are off"
        action={{
          label: "Open Requests settings",
          onClick: () => {
            void navigate({ to: "/settings/$section", params: { section: "requests" } });
          },
        }}
      >
        Members can&apos;t request anything until you turn on Take Requests. SlipStream keeps
        searching for approved Requests.
      </Callout>
    </div>
  );
}

function RequestsLayout() {
  const pushed = useShellSlots().heading.kind === "bar";
  const current = useCurrentView();
  const counts = useCounts(current.id);
  if (useShell() === "phone") {
    return (
      <Page
        title="Requests"
        beside={pushed ? undefined : <PhoneViews current={current.to} counts={counts} />}
      >
        <OffBanner />
        <Outlet />
      </Page>
    );
  }
  return (
    <Page title="Requests">
      <PageTabs label="Requests">
        {queueViews.map((view) => (
          <Link key={view.id} to={view.to} className={pageTab}>
            {view.label}
            <SegmentCount count={counts[view.count]} />
          </Link>
        ))}
      </PageTabs>
      <OffBanner />
      <Outlet />
    </Page>
  );
}

function PhoneViews({
  current,
  counts,
}: {
  current: (typeof queueViews)[number]["to"];
  counts: RequestsViewCounts;
}) {
  const navigate = useNavigate();
  return (
    <Segmented
      label="View"
      options={queueViews.map(({ to, label, count }) => ({
        value: to,
        label,
        count: counts[count],
      }))}
      value={current}
      onValueChange={(to) => {
        void navigate({ to });
      }}
    />
  );
}
