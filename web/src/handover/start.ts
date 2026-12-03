import { useQuery, useQueryClient } from "@tanstack/react-query";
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

// Once the paused start answers status with the change, the gate opens the
// page that shows it. A tab that misses the whole pause, as a backgrounded
// one does, next reads a later process with no change running, as /moving
// does, and the change is over.
function useFollowTheChange(since: string | undefined, onOver: () => void) {
  const router = useRouter();
  const status = useQuery({
    ...statusQuery,
    enabled: since !== undefined,
    refetchInterval: statusPoll,
    retry: false,
  }).data;
  const moving = status?.handover !== undefined;
  const over =
    since !== undefined &&
    status !== undefined &&
    !moving &&
    Date.parse(status.startedAt) > Date.parse(since);
  useEffect(() => {
    if (over) {
      onOver();
    }
    if (moving || over) {
      void router.invalidate();
    }
  }, [moving, over, onOver, router]);
}

/**
 * Start the change. A refusal reads the preview again, since what it found
 * has changed; a start stays busy until the restarted Controller says so,
 * and closes once the change is over.
 */
export function useStart(
  nodeId: string,
  preview: HandoverPreview,
  reread: () => unknown,
  onOver: () => void,
) {
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [since, setSince] = useState<string>();
  const [failure, setFailure] = useState<string>();
  useFollowTheChange(since, onOver);
  const start = async (continueWithout: string[], timeZone: string | undefined) => {
    setBusy(true);
    setFailure(undefined);
    try {
      const { startedAt } = await queryClient.query(statusQuery);
      await startHandover(nodeId, {
        continueWithout,
        ...(timeZone !== undefined && { timeZone }),
      });
      setSince(startedAt);
    } catch (error) {
      setFailure(failureOf(error, preview));
      setBusy(false);
      reread();
    }
  };
  return { busy: busy || since !== undefined, failure, start };
}
