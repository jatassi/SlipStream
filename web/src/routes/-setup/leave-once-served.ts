import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";

import { statusQuery } from "../../session/session";

const recheckMs = 5000;

/**
 * A Serving Worker answers for itself until its Serving starts, as after it
 * stops being the Controller, and its Worker page goes to the Controller's
 * app once getStatus answers from there.
 */
export function useLeaveOnceServed(): void {
  const claim = useQuery({ ...statusQuery, refetchInterval: recheckMs, retry: false }).data?.claim;
  const navigate = useNavigate();
  useEffect(() => {
    if (claim !== undefined && claim !== "worker") {
      void navigate({ to: "/", replace: true });
    }
  }, [claim, navigate]);
}
