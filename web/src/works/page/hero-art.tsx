import type { WorksArt } from "../../api/gen/model";

/** The artwork route of a Work's image of a kind, without a size. */
export const artOf = (
  holder: { readonly artwork: readonly WorksArt[] },
  kind: string | null,
): string | undefined => holder.artwork.find((art) => art.kind === kind)?.url;
