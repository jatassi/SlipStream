import type { IconName } from "../ui/icon";
import { useQuery } from "@tanstack/react-query";
import type { RegisteredRouter } from "@tanstack/react-router";

import type { WorksContentType } from "../api/gen/model";
import { getListContentTypesQueryKey, listContentTypes } from "../api/gen/query/works/works";
import type { AlertKey, CountKey, FillKey } from "./counts";
import { contentTypeIcons } from "./icons";

export type RoutePath = RegisteredRouter["routeTree"]["types"]["fileRouteTypes"]["to"];

export type AppPath = Exclude<RoutePath, `${string}$${string}`>;

/** A path that holds pages without being one, such as `/portal/works` above each Work's page. */
type PathRoot = RoutePath extends infer P
  ? P extends `${infer Root}/$${string}`
    ? Root
    : never
  : never;

export type NavId =
  | "library"
  | "activity"
  | "nodes"
  | "health"
  | "accounts"
  | "settings"
  | "tasks"
  | "home"
  | "search"
  | "requests"
  | "account";

export type NavRow = {
  id: NavId;
  label: string;
  icon: IconName;
  to: AppPath;
  audience: "admin" | "member";
  place: "main" | "system";
  tab?: { order: number };
  count?: CountKey;
  /** The progress in the shell's counts drawn behind the row. */
  fill?: FillKey;
  /** The alert in the shell's counts whose dot the row carries, with no number. */
  alert?: AlertKey;
  children?: "content-types";
  /**
   * The row stays current on every page below `to`, such as a Node's
   * sections under Nodes, or only on the listed pages and those below them,
   * such as Wanted under Library.
   */
  within?: true | readonly (AppPath | PathRoot)[];
};

const contentTypeLibrary = "/library/$contentType";

export type NavChild = {
  id: string;
  label: string;
  icon: IconName;
  to: typeof contentTypeLibrary;
  params: { contentType: string };
};

export type ShownRow = Omit<NavRow, "children"> & { children: readonly NavChild[] };

export type NavTable = readonly [NavRow, ...NavRow[]];

export const adminNav: NavTable = [
  {
    id: "home",
    label: "Home",
    icon: "home",
    to: "/",
    audience: "admin",
    place: "main",
    tab: { order: 0 },
  },
  {
    id: "library",
    label: "Library",
    icon: "library",
    to: "/library",
    audience: "admin",
    place: "main",
    tab: { order: 1 },
    count: "pendingImports",
    children: "content-types",
    within: ["/library/pending", "/library/wanted", "/library/calendar"],
  },
  {
    id: "activity",
    label: "Activity",
    icon: "activity",
    to: "/activity",
    audience: "admin",
    place: "main",
    tab: { order: 2 },
    count: "activity",
    fill: "downloads",
    alert: "conversions",
    within: true,
  },
  {
    id: "requests",
    label: "Requests",
    icon: "task",
    to: "/requests/pending",
    audience: "admin",
    place: "main",
    count: "pendingRequests",
    within: ["/requests"],
  },
  {
    id: "nodes",
    label: "Nodes",
    icon: "nodes",
    to: "/nodes",
    within: true,
    alert: "nodes",
    audience: "admin",
    place: "system",
  },
  {
    id: "health",
    label: "Health",
    icon: "health",
    to: "/health",
    alert: "health",
    audience: "admin",
    place: "system",
  },
  {
    id: "accounts",
    label: "Accounts",
    icon: "users",
    to: "/accounts",
    audience: "admin",
    place: "system",
  },
  {
    id: "settings",
    label: "Settings",
    icon: "sliders",
    to: "/settings",
    audience: "admin",
    place: "system",
    within: true,
  },
  {
    id: "tasks",
    label: "Tasks",
    icon: "clock",
    to: "/tasks",
    alert: "tasks",
    audience: "admin",
    place: "system",
  },
];

export const portalNav: NavTable = [
  {
    id: "home",
    label: "Home",
    icon: "home",
    to: "/portal",
    audience: "member",
    place: "main",
    tab: { order: 1 },
  },
  {
    id: "search",
    label: "Search",
    icon: "search",
    to: "/portal/search",
    audience: "member",
    place: "main",
    tab: { order: 2 },
    within: ["/portal/works"],
  },
  {
    id: "requests",
    label: "Requests",
    icon: "task",
    to: "/portal/requests",
    audience: "member",
    place: "main",
    tab: { order: 3 },
    within: true,
  },
  {
    id: "account",
    label: "Account",
    icon: "user",
    to: "/portal/account",
    audience: "member",
    place: "main",
    tab: { order: 4 },
  },
];

export const portalRows: readonly ShownRow[] = portalNav.map((row) => ({ ...row, children: [] }));

export function useContentTypes(): readonly WorksContentType[] {
  return (
    useQuery({
      queryKey: getListContentTypesQueryKey(),
      queryFn: ({ signal }) => listContentTypes({ signal }),
    }).data?.contentTypes ?? []
  );
}

function useContentTypeChildren(): NavChild[] {
  return useContentTypes()
    .filter((type) => type.enabled)
    .map((type) => ({
      id: type.id,
      label: type.name,
      icon: contentTypeIcons[type.icon],
      to: contentTypeLibrary,
      params: { contentType: type.id },
    }));
}

export function useAdminNav(): ShownRow[] {
  const contentTypes = useContentTypeChildren();
  return adminNav.map((row) => ({
    ...row,
    children: row.children === "content-types" ? contentTypes : [],
  }));
}

const below = (pathname: string, path: string) =>
  pathname === path || pathname.startsWith(`${path}/`);

/** Whether a page on pathname keeps a row with listed pages current, besides `to` itself. */
export const keepsCurrent = (paths: readonly (AppPath | PathRoot)[], pathname: string): boolean =>
  paths.some((path) => below(pathname, path));

/** The deepest of a row's paths that holds pathname: `to`, or a page listed in `within`. */
export const holdOf = (row: Pick<NavRow, "to" | "within">, pathname: string): string | undefined =>
  [row.to, ...(row.within === true || row.within === undefined ? [] : row.within)]
    .filter((path) => below(pathname, path))
    .toSorted((a, b) => b.length - a.length)
    .at(0);

export const tabRows = (rows: readonly ShownRow[]): ShownRow[] =>
  rows
    .filter((row) => row.tab !== undefined)
    .toSorted((a, b) => (a.tab?.order ?? 0) - (b.tab?.order ?? 0));

/** The paths a nav row or child leads to: the phone's top-level pages. */
export const navPaths: ReadonlySet<string> = new Set([
  ...adminNav.map((row) => row.to),
  ...portalNav.map((row) => row.to),
  contentTypeLibrary,
]);
