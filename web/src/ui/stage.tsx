import {
  type AmbientOptions,
  StageCanvas,
  configureStage,
  imageArtwork,
  useAmbient,
  useAmbientPalette,
} from "@jatassi/kit";
import { useMemo } from "react";

const theme = "dark";

document.documentElement.dataset["theme"] = theme;
configureStage({ theme });

/**
 * The kit's colour field behind the app. It sits in a stacking context under
 * the page, so the page and every popup portalled into body paint over it.
 */
export function Stage() {
  return (
    <div aria-hidden="true" className="pointer-events-none fixed inset-0 -z-10">
      <StageCanvas />
    </div>
  );
}

/**
 * Tints the field from an image route on SlipStream's origin for as long as
 * the caller is mounted, the last caller mounted winning. With no image the
 * field is neutral.
 */
export function useTint(image: string | undefined, options?: AmbientOptions) {
  const source = useMemo(
    () =>
      image === undefined
        ? ({ kind: "neutral" } as const)
        : ({ kind: "artwork", id: imageArtwork(image) } as const),
    [image],
  );
  useAmbient(source, options);
}

/** The artwork the field shows now: a tintSource, or "neutral". */
export const useTintSource = (): string => useAmbientPalette().source;

/** The source an image route tints the field as. */
export const tintSource = (image: string): string => imageArtwork(image);
