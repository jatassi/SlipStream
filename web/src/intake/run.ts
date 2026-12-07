import { queryOptions } from "@tanstack/react-query";

// oxlint-disable-next-line no-restricted-imports -- start and reset-links have no generated client until execute adds them
import { apiFetch } from "../api/fetch";
import { isProblem } from "../api/errors";
import type { IntakeRow, IntakeRowOutcome, IntakeRun } from "../api/gen/model";
import {
  getCurrentIntakeRun,
  getGetCurrentIntakeRunQueryKey,
  getListIntakeRowsQueryKey,
  listIntakeRows,
} from "../api/gen/query/intake/intake";

/** The open SlipStream v1 run, or the one brought in; null for none. */
export const intakeRunQuery = queryOptions({
  queryKey: getGetCurrentIntakeRunQueryKey(),
  queryFn: async ({ signal }): Promise<IntakeRun | null> => {
    try {
      return await getCurrentIntakeRun({ signal });
    } catch (error) {
      if (isProblem(error, "intake_run_not_found")) {
        return null;
      }
      throw error;
    }
  },
  staleTime: 0,
});

const page = 500;

async function rowsFrom(
  run: string,
  outcome: IntakeRowOutcome,
  signal: AbortSignal,
  after?: string,
): Promise<IntakeRow[]> {
  const got = await listIntakeRows(
    run,
    { outcome, limit: page, ...(after !== undefined && { after }) },
    { signal },
  );
  return got.next === undefined
    ? got.rows
    : [...got.rows, ...(await rowsFrom(run, outcome, signal, got.next))];
}

/** Every row of a run with the outcome, read page by page. */
export const intakeRowsQuery = (run: string, outcome: IntakeRowOutcome) =>
  queryOptions({
    queryKey: getListIntakeRowsQueryKey(run, { outcome }),
    queryFn: ({ signal }) => rowsFrom(run, outcome, signal),
    staleTime: 0,
  });

export const startRun = (run: string) =>
  apiFetch<IntakeRun>(`/api/v1/intake/runs/${run}/start`, { method: "POST" });

export const sendResetLinks = (run: string) =>
  apiFetch<unknown>(`/api/v1/intake/runs/${run}/reset-links`, { method: "POST" });
