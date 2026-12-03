import { useQuery } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { z } from "zod";

import { isProblem, sentenceOf } from "../api/errors";
import type { HandoverPreview } from "../api/gen/model";
import { startHandover } from "../api/gen/query/handover/handover";
import { HandoverRefusal } from "../api/gen/zod/slipStream.schemas.zod";
import { statusQuery } from "../session/session";
import { refusalWords } from "./words";

const statusPoll = 1000;

const Refused = z.object({ refusal: HandoverRefusal });

/** What a failed start says: the refusal by its reason, or the problem's own sentence. */
function failureOf(error: unknown, preview: HandoverPreview): string {
  if (isProblem(error, "handover_refused")) {
    const carried = Refused.safeParse(error.body);
    if (carried.success) {
      return refusalWords(carried.data.refusal, preview);
    }
  }
  return sentenceOf(error);
}

// Once the paused start answers status with the change, the gate opens the page that shows it.
function useFollowTheChange(started: boolean) {
  const router = useRouter();
  const moving =
    useQuery({ ...statusQuery, enabled: started, refetchInterval: statusPoll, retry: false }).data
      ?.handover !== undefined;
  useEffect(() => {
    if (started && moving) {
      void router.invalidate();
    }
  }, [started, moving, router]);
}

/**
 * Start the change. A refusal reads the preview again, since what it found
 * has changed; a start stays busy until the restarted Controller says so.
 */
export function useStart(nodeId: string, preview: HandoverPreview, reread: () => unknown) {
  const [busy, setBusy] = useState(false);
  const [started, setStarted] = useState(false);
  const [failure, setFailure] = useState<string>();
  useFollowTheChange(started);
  const start = async (continueWithout: string[], timeZone: string | undefined) => {
    setBusy(true);
    setFailure(undefined);
    try {
      await startHandover(nodeId, {
        continueWithout,
        ...(timeZone !== undefined && { timeZone }),
      });
      setStarted(true);
    } catch (error) {
      setFailure(failureOf(error, preview));
      setBusy(false);
      reread();
    }
  };
  return { busy: busy || started, failure, start };
}
