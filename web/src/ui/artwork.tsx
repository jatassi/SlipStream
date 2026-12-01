import {
  type AmbientOptions,
  Artwork as KitArtwork,
  ArtworkSkeleton,
  type ArtworkId,
  imageArtwork,
  useAmbient,
  useAmbientPalette,
} from "@jatassi/kit";
import { type ReactNode, useMemo, useState } from "react";

export type { ArtworkId } from "@jatassi/kit";

export type ArtSize = "small" | "medium" | "large";

/** An artwork route at a size, the one place a `?size=` is written. */
export const sized = (route: string, size: ArtSize): string => `${route}?size=${size}`;

/** A poster route as the kit's artwork, at the size a Library poster and a Work's hero draw it; null without one. */
export const posterArt = (route: string | undefined): ArtworkId | null =>
  route === undefined ? null : imageArtwork(sized(route, "medium"));

/** A backdrop route as the kit's artwork, at the size the field samples it from; null without one. */
export const backdropArt = (route: string | null | undefined): ArtworkId | null =>
  route === undefined || route === null ? null : imageArtwork(sized(route, "large"));

/**
 * The artwork claims the kit's field for as long as the caller is mounted,
 * the last caller mounted winning. With no artwork, or a failed Work's, the
 * field is neutral.
 */
export function useArtworkField(art: ArtworkId | null, failed: boolean, options?: AmbientOptions) {
  const source = useMemo(
    () =>
      art === null
        ? ({ kind: "neutral" } as const)
        : ({ kind: "artwork", id: art, failed } as const),
    [art, failed],
  );
  useAmbient(source, options);
}

/** The artwork the field shows now, or "neutral". */
export const useFieldSource = (): string => useAmbientPalette().source;

type Placeholder = "nothing" | "title" | "initials";

type Fade = "artwork" | "none";

type Look = {
  readonly box: string;
  readonly image: string;
  readonly art: ArtSize;
  readonly loading: "lazy" | "eager";
  readonly placeholder: Placeholder;
  readonly fade: Fade;
};

const framed = "relative block shrink-0 overflow-hidden bg-content ring-1 ring-line ring-inset";

const cover = "absolute inset-0 size-full object-cover";

const looks = {
  option: {
    box: `${framed} h-9 w-6 rounded-[4px]`,
    image: cover,
    art: "small",
    loading: "lazy",
    placeholder: "nothing",
    fade: "artwork",
  },
  row: {
    box: `${framed} h-12 w-8 rounded-field`,
    image: cover,
    art: "small",
    loading: "lazy",
    placeholder: "nothing",
    fade: "artwork",
  },
  wide: {
    box: `${framed} aspect-video w-full rounded-field`,
    image: cover,
    art: "medium",
    loading: "eager",
    placeholder: "title",
    fade: "artwork",
  },
  tile: {
    box: `${framed} aspect-2/3 w-24 rounded-field`,
    image: cover,
    art: "medium",
    loading: "lazy",
    placeholder: "initials",
    fade: "artwork",
  },
  mark: {
    box: "flex shrink-0",
    image: "h-5 max-w-24 object-contain",
    art: "small",
    loading: "lazy",
    placeholder: "nothing",
    fade: "none",
  },
} as const satisfies Record<string, Look>;

const fades: { readonly [F in Fade]: string } = {
  artwork: "transition-opacity duration-(--t-state) ease-kit motion-reduce:transition-none",
  none: "",
};

/** "Timothée Chalamet" → "TC", "Zendaya" → "Z": the first letters of the first and last words. */
export function initialsOf(name: string): string {
  const words = name
    .trim()
    .split(/\s+/u)
    .filter((word) => word !== "");
  const ends = words.length > 1 ? [words[0], words.at(-1)] : words;
  return ends
    .map((word) => Array.from(word ?? "")[0] ?? "")
    .join("")
    .toLocaleUpperCase();
}

// Each draws with or without an image in the slot. Initials sit behind a
// headshot so the photo fades in over them, and the title only fills a slot
// known to have no image.
const placeholders: {
  readonly [P in Placeholder]: (label: string, imaged: boolean) => ReactNode;
} = {
  nothing: () => null,
  title: (label, imaged) =>
    imaged ? null : (
      <span className="absolute inset-0 flex items-center justify-center px-3 text-center">
        <span className="line-clamp-3 text-small font-title text-balance text-muted">{label}</span>
      </span>
    ),
  initials: (label) => (
    <span className="absolute inset-0 flex items-center justify-center text-label text-muted">
      {initialsOf(label)}
    </span>
  ),
};

type Seen = { readonly url: string; readonly as: "faded" | "at-once" | "failed" };

/** One image's lifecycle: no image, waiting for it, shown with or without its fade, or failed. */
type ArtPhase = "none" | "loading" | Seen["as"];

const phaseOf = (url: string | undefined, seen: Seen | undefined): ArtPhase => {
  if (url === undefined) {
    return "none";
  }
  return seen?.url === url ? seen.as : "loading";
};

export type ArtworkProps =
  | { use: "poster"; size: "option" | "row"; url: string | undefined }
  | { use: "still"; size: "wide"; url: string; label: string }
  | { use: "headshot"; size: "tile"; url: string | undefined; label: string }
  | { use: "logo"; size: "mark"; url: string | undefined };

/**
 * A small image from an artwork route without a size, in the slot its use and
 * size name. A Library poster and a Work's hero are the kit's, drawn from
 * posterArt. The slot holds its shape while the image loads, fades the image
 * in, shows an image the browser has already decoded at once, and keeps the
 * slot's placeholder when there is no image or it fails.
 */
export function Artwork(props: ArtworkProps) {
  const { url, size, use } = props;
  const look: Look = looks[size];
  const [seen, setSeen] = useState<Seen>();
  const phase = phaseOf(url, seen);
  const imaged = url !== undefined && phase !== "failed";
  const label = "label" in props ? props.label : "";
  const fade = phase === "at-once" ? "" : fades[look.fade];
  return (
    <span aria-hidden data-art={use} data-art-state={phase} className={look.box}>
      {placeholders[look.placeholder](label, imaged)}
      {imaged && (
        <img
          key={url}
          ref={(image) => {
            if (phase === "loading" && image?.complete === true && image.naturalWidth > 0) {
              setSeen({ url, as: "at-once" });
            }
          }}
          src={sized(url, look.art)}
          alt=""
          loading={look.loading}
          decoding="async"
          className={`${look.image} ${phase === "loading" ? "opacity-0" : ""} ${fade}`}
          onLoad={() => {
            setSeen((prior) => (prior?.url === url ? prior : { url, as: "faded" }));
          }}
          onError={() => {
            setSeen({ url, as: "failed" });
          }}
        />
      )}
    </span>
  );
}

const frames = {
  card: "block w-full",
  hero: "block w-30 shrink-0 phone:w-23",
  preview: "block w-30 shrink-0",
} as const;

/** A poster the kit draws from posterArt, its label the image's name; a title card without art. */
export function PosterArtwork({ art, label }: { art: ArtworkId | null; label: string }) {
  return (
    <span className={frames.preview}>
      <KitArtwork id={art} title={label} />
    </span>
  );
}

/** A poster's empty frame, for a skeleton standing in for a card or the hero. */
export function ArtworkFrame({ size }: { size: "card" | "hero" }) {
  return (
    <span className={frames[size]}>
      <ArtworkSkeleton />
    </span>
  );
}
