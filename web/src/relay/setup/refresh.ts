import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";

import { getGetCertificateQueryKey } from "../../api/gen/query/certificates/certificates";
import { getGetRelaySetupQueryKey } from "../../api/gen/query/reachability/reachability";
import { refresh } from "../../live/refresh";

/** Reads the dialog's steps and the page under it again after a change made in a step. */
export function useRelayRefresh(): () => Promise<void> {
  const queryClient = useQueryClient();
  const router = useRouter();
  return async () => {
    await Promise.all([
      refresh(queryClient, { queryKey: getGetRelaySetupQueryKey() }),
      refresh(queryClient, { queryKey: getGetCertificateQueryKey() }),
      router.invalidate(),
    ]);
  };
}
