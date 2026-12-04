import { z } from "zod";

import type { ListMemberLibrarySort } from "../../api/gen/model";

/** Search's address: the words, the Content Type, and the library's order. */
export const portalSearch = z.object({
  q: z.string().optional().catch(undefined),
  type: z.string().optional().catch(undefined),
  sort: z
    .enum(["added", "title"] satisfies ListMemberLibrarySort[])
    .optional()
    .catch(undefined),
});

export type PortalSearchParams = z.infer<typeof portalSearch>;

/** The words to search for; undefined for none, which shows the library. */
export const wordsOf = ({ q }: PortalSearchParams): string | undefined =>
  q === undefined || q.trim() === "" ? undefined : q.trim();
