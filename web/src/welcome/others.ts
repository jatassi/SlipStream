import type { RequestsMemberRequest } from "../api/gen/model";
import { type WorkKey, keyOf } from "../portal/mine";

const othersShown = 6;

/** The Works other Members requested most recently, each once by its newest Request, at most 6. */
export function othersRequested(
  rows: readonly RequestsMemberRequest[],
): readonly RequestsMemberRequest[] {
  const seen = new Set<WorkKey>();
  return rows
    .filter((request) => !request.mine && !request.gone)
    .toSorted((a, b) => b.madeAt.localeCompare(a.madeAt))
    .filter((request) => {
      const work = keyOf(request.contentType, request.key);
      const first = !seen.has(work);
      seen.add(work);
      return first;
    })
    .slice(0, othersShown);
}
