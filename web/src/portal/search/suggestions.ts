import { queryOptions } from "@tanstack/react-query";
import type { ReactNode } from "react";

import type {
  RequestsFound,
  RequestsLibraryPage,
  RequestsLibraryRow,
  RequestsSearchResults,
} from "../../api/gen/model";
import {
  getListMemberLibraryQueryKey,
  getSearchRequestableQueryKey,
  listMemberLibrary,
  searchRequestable,
} from "../../api/gen/query/requests/requests";
import type { AutocompleteGroup, AutocompleteRow } from "../../ui/autocomplete";
import { type MemberContext, typeOf } from "../context";
import { type MineIndex, keyOf } from "../mine";
import { placeOf } from "../standing";
import { viewOf } from "../views";

const readyRows = 4;
const requestRows = 6;

/** The Works ready to watch whose titles match, which never spends a search. */
export const readyQuery = (q: string, contentType: string | undefined, limit?: number) => {
  const params = {
    q,
    ...(contentType !== undefined && { contentType }),
    ...(limit !== undefined && { limit }),
  };
  return queryOptions({
    queryKey: getListMemberLibraryQueryKey(params),
    queryFn: ({ signal }) => listMemberLibrary(params, { signal }),
  });
};

/** Works to request from the catalog. A miss of the server's cache spends one of the caller's searches. */
export const requestableQuery = (query: string, contentType: string | undefined) => {
  const params = { query, ...(contentType !== undefined && { contentType }) };
  return queryOptions({
    queryKey: getSearchRequestableQueryKey(params),
    queryFn: ({ signal }) => searchRequestable(params, { signal }),
    retry: false,
  });
};

/** A suggestion, with the Work its page opens. */
export type Suggestion = AutocompleteRow & {
  readonly contentType: string;
  readonly workKey: string;
};

type Shown = RequestsLibraryRow | RequestsFound;

/** Whether something of the Work is ready to watch, which puts it under "Ready to watch" whichever read found it. */
const watchable = ({ standing }: Shown) =>
  standing.availability === "playable" || standing.availability === "partly";

/**
 * The Works under "Ready to watch" and under "Request": the library's
 * matches, then the catalog's that something of is ready to watch, which
 * the library's title match can miss, then the rest of the catalog's.
 */
export function sectionsOf(
  library: readonly RequestsLibraryRow[],
  found: readonly RequestsFound[],
): { watch: readonly Shown[]; request: readonly RequestsFound[] } {
  const listed = new Set(library.map((work) => keyOf(work.contentType, work.key)));
  const more = found.filter((work) => !listed.has(keyOf(work.contentType, work.key)));
  return {
    watch: [...library, ...more.filter((work) => watchable(work))],
    request: more.filter((work) => !watchable(work)),
  };
}

const list = new Intl.ListFormat("en", { type: "conjunction" });

/** Why some types' results are missing; null when none are. */
export function missingWords(missing: readonly string[], ctx: Pick<MemberContext, "types">) {
  if (missing.length === 0) {
    return null;
  }
  const nouns = list.format(missing.map((id) => typeOf(ctx, id).work.one.toLowerCase()));
  return `Some ${nouns} results are missing because the metadata source isn't responding. Try again later.`;
}

function suggestionOf(work: Shown, ctx: MemberContext, mine: MineIndex): Suggestion {
  const key = keyOf(work.contentType, work.key);
  const kind = typeOf(ctx, work.contentType).work.one;
  return {
    key,
    title: work.label,
    meta: work.year === null ? kind : `${kind} · ${work.year}`,
    tag: viewOf(placeOf(work.standing, key, mine), ctx).tag,
    poster: work.poster,
    contentType: work.contentType,
    workKey: work.key,
  };
}

/** A group's rows, each tag left out where it repeats the group's heading. */
const under = (label: string, rows: readonly Suggestion[]) =>
  rows.map((row) => (row.tag === label ? { ...row, tag: "" } : row));

/**
 * The suggestions under the field: up to 4 Works ready to watch, then up to
 * 6 to request. A failed catalog read puts its problem in place of the
 * second group's rows.
 */
export function suggestionGroups(
  ready: RequestsLibraryPage | undefined,
  found: RequestsSearchResults | undefined,
  problem: ReactNode,
  ctx: MemberContext,
  mine: MineIndex,
): readonly AutocompleteGroup<Suggestion>[] {
  const { watch, request } = sectionsOf(ready?.rows ?? [], found?.results ?? []);
  const groups: AutocompleteGroup<Suggestion>[] = [];
  if (watch.length > 0) {
    groups.push({
      key: "ready",
      label: "Ready to watch",
      rows: under(
        "Ready to watch",
        watch.slice(0, readyRows).map((work) => suggestionOf(work, ctx, mine)),
      ),
    });
  }
  if (problem !== null && problem !== undefined) {
    groups.push({ key: "request", label: "Request", rows: [], note: problem });
    return groups;
  }
  if (found === undefined) {
    return groups;
  }
  const rows = under(
    "Request",
    request.slice(0, requestRows).map((work) => suggestionOf(work, ctx, mine)),
  );
  const note = missingWords(found.missing, ctx);
  if (rows.length > 0 || note !== null) {
    groups.push({
      key: "request",
      label: "Request",
      rows,
      ...(note !== null && { note }),
    });
  }
  return groups;
}
