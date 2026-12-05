import type { QueryClient } from "@tanstack/react-query";

import type { TrashStatus } from "../api/gen/model";
import { getGetTrashGuidesQueryKey } from "../api/gen/query/trash/trash";

/** A settings save answers with where the library stands against TRaSH Guides, so each field shows it at once. */
export function adoptTrashStatus(queryClient: QueryClient, status: TrashStatus) {
  queryClient.setQueryData(getGetTrashGuidesQueryKey(), status);
}
