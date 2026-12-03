import { useSuspenseQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { MakeRequestInputBody, RequestsMade, RequestsMemberWork } from "../../api/gen/model";
import { makeRequest } from "../../api/gen/query/requests/requests";
import type { IsoDay } from "../../format/days";
import { useClock } from "../../ui/clock";
import { type Answer, madeAnswer, refusedAnswer } from "../answer";
import { memberStatus, useMemberContext } from "../context";

export type Ask = Omit<MakeRequestInputBody, "contentType" | "key">;

/**
 * Makes a Request for the Work and words its answer as a line. The limits
 * are read as they stood before the Request, which is what the answer says.
 */
export function useAsk(
  work: Pick<RequestsMemberWork, "contentType" | "key">,
  onMade?: (made: RequestsMade) => void,
) {
  const status = useSuspenseQuery(memberStatus()).data;
  const clock = useClock(status.zone);
  const { today } = useMemberContext();
  const [answer, setAnswer] = useState<Answer | null>(null);
  const [busy, setBusy] = useState(false);
  const ask = async (body: Ask, outDay: IsoDay | null): Promise<boolean> => {
    const facts = { status, clock, outDay, today };
    setBusy(true);
    try {
      const made = await makeRequest({ contentType: work.contentType, key: work.key, ...body });
      setAnswer(madeAnswer(made, facts));
      onMade?.(made);
      return true;
    } catch (error) {
      setAnswer(refusedAnswer(error));
      return false;
    } finally {
      setBusy(false);
    }
  };
  return { ask, answer, busy };
}
