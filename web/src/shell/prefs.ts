import { useSyncExternalStore } from "react";
import { z } from "zod";

import {
  MediaserversMemberPin as MemberPin,
  MediaserversPlexPin as PlexPin,
} from "../api/gen/zod/slipStream.schemas.zod";
import { resetsWithPage } from "./store";

type Area = "browser" | "tab";

type Values = {
  sidebarCollapsed: boolean;
  startupOff: boolean;
  startupPlayed: boolean;
  lastEmail: string;
  showHiddenFolders: boolean;
  /** Each Library's last view, by Content Type id or "all", in its address form; the Library parses it. */
  libraryViews: Readonly<Record<string, unknown>>;
  setupCode: string;
  /** The Plex sign-in this tab waits on, so a reload picks it up again. */
  plexPin: PlexPin | null;
  /** The Member's Plex sign-in this tab waits on, so a reload or plex.tv's redirect back picks it up again. */
  memberPlexPin: MemberPin | null;
  /** The seasons open in each series' Files section, by Work id; a Work left out opens its first season with a missing subtitle. */
  seasonFolds: Readonly<Record<string, readonly string[]>>;
  /** The Signup link token until it's redeemed, so a reload before the PIN keeps the link. */
  signupToken: string;
  /** Per Account id: Home's last visit (an ISO instant), Finish setting up hidden, the app gotten, the hint seen. */
  portalMarks: Readonly<Record<string, PortalMarks>>;
};

export type PortalMarks = {
  readonly lastVisit: string | null;
  readonly setupHidden: boolean;
  readonly haveApp: boolean;
  readonly hintSeen: boolean;
};

export type Pref = keyof Values;

type Kind<T> = {
  area: Area;
  fallback: T;
  parse: (raw: string) => T;
  serialize: (value: T) => string;
};

const flag = (area: Area): Kind<boolean> => ({
  area,
  fallback: false,
  parse: (raw) => raw === "true",
  serialize: String,
});

const text = (area: Area): Kind<string> => ({
  area,
  fallback: "",
  parse: (raw) => raw,
  serialize: (value) => value,
});

const views: Kind<Values["libraryViews"]> = {
  area: "browser",
  fallback: {},
  parse: (raw) => {
    const read: unknown = JSON.parse(raw);
    return typeof read === "object" && read !== null ? { ...read } : {};
  },
  serialize: (value) => JSON.stringify(value),
};

const plexPin: Kind<PlexPin | null> = {
  area: "tab",
  fallback: null,
  parse: (raw) => PlexPin.nullable().catch(null).parse(JSON.parse(raw)),
  serialize: (value) => JSON.stringify(value),
};

const memberPlexPin: Kind<MemberPin | null> = {
  area: "tab",
  fallback: null,
  parse: (raw) => MemberPin.nullable().catch(null).parse(JSON.parse(raw)),
  serialize: (value) => JSON.stringify(value),
};

const seasonFolds: Kind<Values["seasonFolds"]> = {
  area: "browser",
  fallback: {},
  parse: (raw) => {
    const read: unknown = JSON.parse(raw);
    if (typeof read !== "object" || read === null) {
      return {};
    }
    return Object.fromEntries(
      Object.entries(read).filter(
        (entry): entry is [string, string[]] =>
          Array.isArray(entry[1]) && entry[1].every((season) => typeof season === "string"),
      ),
    );
  },
  serialize: (value) => JSON.stringify(value),
};

const marks = z.object({
  lastVisit: z.iso.datetime().nullable(),
  setupHidden: z.boolean(),
  haveApp: z.boolean(),
  hintSeen: z.boolean(),
});

const portalMarks: Kind<Values["portalMarks"]> = {
  area: "browser",
  fallback: {},
  parse: (raw) => z.record(z.string(), marks).catch({}).parse(JSON.parse(raw)),
  serialize: (value) => JSON.stringify(value),
};

const kinds: { readonly [P in Pref]: Kind<Values[P]> } = {
  sidebarCollapsed: flag("browser"),
  startupOff: flag("browser"),
  startupPlayed: flag("tab"),
  lastEmail: text("browser"),
  showHiddenFolders: flag("browser"),
  libraryViews: views,
  setupCode: text("tab"),
  plexPin,
  memberPlexPin,
  seasonFolds,
  signupToken: text("tab"),
  portalMarks,
};

export const prefKey = (pref: Pref): string => `slipstream.${pref}`;

const storageOf = (pref: Pref): Storage =>
  kinds[pref].area === "browser" ? localStorage : sessionStorage;

let values: { [P in Pref]?: Values[P] } = {};
const listeners = new Map<Pref, Set<() => void>>();

resetsWithPage(() => {
  values = {};
});

function stored<P extends Pref>(pref: P): Values[P] {
  const kind: Kind<Values[P]> = kinds[pref];
  try {
    const raw = storageOf(pref).getItem(prefKey(pref));
    return raw === null ? kind.fallback : kind.parse(raw);
  } catch {
    return kind.fallback;
  }
}

// Private windows can refuse storage, so a failed read gives the fallback and
// a failed write holds for this page only.
export function readPref<P extends Pref>(pref: P): Values[P] {
  let value: Values[P] | undefined = values[pref];
  if (value === undefined) {
    value = stored(pref);
    values[pref] = value;
  }
  return value;
}

export function writePref<P extends Pref>(pref: P, value: Values[P]): void {
  values[pref] = value;
  const kind: Kind<Values[P]> = kinds[pref];
  try {
    storageOf(pref).setItem(prefKey(pref), kind.serialize(value));
  } catch {
    // The value holds for this page.
  }
  for (const listener of listeners.get(pref) ?? []) {
    listener();
  }
}

export function subscribePref(pref: Pref, listener: () => void): () => void {
  const set = listeners.get(pref) ?? new Set();
  listeners.set(pref, set);
  set.add(listener);
  return () => {
    set.delete(listener);
  };
}

export function usePref<P extends Pref>(pref: P): Values[P] {
  return useSyncExternalStore(
    (listener) => subscribePref(pref, listener),
    () => readPref(pref),
  );
}
