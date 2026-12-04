import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { useState } from "react";

import { sentenceOf } from "../../api/errors";
import type { RequestsFound, RequestsLibraryRow, RequestsMemberWork } from "../../api/gen/model";
import {
  getGetMemberWorkSuspenseQueryOptions,
  makeRequest,
} from "../../api/gen/query/requests/requests";
import { ensureQuery } from "../../api/query-client";
import { isoDay } from "../../format/days";
import { useClock } from "../../ui/clock";
import { toast } from "../../ui/toast";
import { madeAnswer, refusedAnswer, toastAnswer } from "../answer";
// oxlint-disable-next-line import/max-dependencies -- a request from a grid makes it, words its answer or reads the Work for the sheet
import { memberStatus, useMemberContext } from "../context";

export type GridWork = RequestsLibraryRow | RequestsFound;

/** Requests a Work from a grid: in one tap with the answer as a toast, or through the request sheet. */
export function useGridRequest(work: GridWork) {
  const queryClient = useQueryClient();
  const status = useSuspenseQuery(memberStatus()).data;
  const clock = useClock(status.zone);
  const { today } = useMemberContext();
  const [sheet, setSheet] = useState<RequestsMemberWork | null>(null);
  const [busy, setBusy] = useState(false);
  const { standing } = work;
  const outDay =
    standing.unreleased && standing.releaseDay !== null ? isoDay(standing.releaseDay) : null;
  const oneTap = async () => {
    try {
      const made = await makeRequest({
        contentType: work.contentType,
        key: work.key,
      });
      toastAnswer(madeAnswer(made, { status, clock, outDay, today }), []);
    } catch (error) {
      toastAnswer(refusedAnswer(error), []);
    }
  };
  const openSheet = async () => {
    try {
      const read = getGetMemberWorkSuspenseQueryOptions(work.contentType, work.key);
      setSheet(await ensureQuery(queryClient, read));
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    }
  };
  const run = async (act: () => Promise<void>) => {
    setBusy(true);
    await act();
    setBusy(false);
  };
  return {
    busy,
    sheet,
    closeSheet: () => {
      setSheet(null);
    },
    request: (one: boolean) => run(one ? oneTap : openSheet),
  };
}
