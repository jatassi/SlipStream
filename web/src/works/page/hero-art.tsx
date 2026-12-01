import type { WorksArt, WorksContentType, WorksWorkView } from "../../api/gen/model";
import { useShellSlots } from "../../shell/page";
import { Artwork, sized } from "../../ui/artwork";
import { useTint } from "../../ui/stage";

/** The artwork route of a Work's image of a kind, without a size. */
export const artOf = (
  holder: { readonly artwork: readonly WorksArt[] },
  kind: string | null,
): string | undefined => holder.artwork.find((art) => art.kind === kind)?.url;

/**
 * The title treatment as the h1's image, the label its accessible name; the label in text without one.
 * The image holds its full height before it loads, so the actions under it stay where a tap lands.
 */
export function TitleHeading({
  label,
  treatment,
}: {
  label: string;
  treatment: string | undefined;
}) {
  // A pushed page's nav bar holds its h1, so the hero's title shows without repeating it.
  const Title = useShellSlots().heading.kind === "bar" ? "p" : "h1";
  const hidden = Title === "p" ? { "aria-hidden": true } : {};
  return (
    <Title className="text-large-title font-title text-text" {...hidden}>
      <Artwork use="logo" size="title" url={treatment} label={label} />
    </Title>
  );
}

/** The Work's poster tints the field, neutral while it has none or its cells have failed. */
export function useWorkTint(type: WorksContentType, work: WorksWorkView, failed: boolean) {
  const poster = artOf(work, type.art.poster);
  useTint(poster === undefined || failed ? undefined : sized(poster, "medium"));
}
