import {
  type AmbientOptions,
  type Device,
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
 * Lays the app out for one device whatever the window's width, or, with
 * undefined, for the width again. Tests render a phone or a desktop with it.
 */
export function forceDevice(device: Device | undefined) {
  configureStage({ theme, overrides: device === undefined ? {} : { device } });
  if (device === undefined) {
    delete document.documentElement.dataset["device"];
  } else {
    document.documentElement.dataset["device"] = device;
  }
}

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
