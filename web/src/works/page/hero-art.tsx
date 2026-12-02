import type { WorksArt, WorksContentType } from "../../api/gen/model";
import { sized } from "../../ui/artwork";

/** The artwork route of a Work's image of a kind, without a size. */
export const artOf = (
  holder: { readonly artwork: readonly WorksArt[] },
  kind: string | null,
): string | undefined => holder.artwork.find((art) => art.kind === kind)?.url;

/** The Work's title treatment, a logo the hero shows in its title's place. */
export function titleImageOf(
  type: WorksContentType,
  holder: { readonly artwork: readonly WorksArt[] },
): string | undefined {
  const treatment = artOf(holder, type.art.title);
  return treatment === undefined ? undefined : sized(treatment, "medium");
}
