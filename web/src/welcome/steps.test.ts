import { expect, test } from "vitest";

import type {
  IdentityLiveLink,
  MediaserversMyAccess,
  NotificationsMine,
  RequestsLibraryPage,
  RequestsMemberStatus,
} from "../api/gen/model";
import { myAccess, myRows } from "../test/media-server-access";
import { barOf } from "./bar";
import { linkFacts, memberFacts } from "./facts";
import {
  type StepId,
  type WelcomeRow,
  backWelcome,
  placeWelcome,
  shownWelcome,
  skipFrom,
  welcomeSteps,
} from "./steps";

/** What the Node knows about the person joining, which both pages read in their own form. */
type World = {
  readonly passkeys: boolean;
  readonly platformAuthenticator: boolean;
  readonly server: "Plex" | "Jellyfin" | null;
  readonly requests: boolean;
  readonly library: boolean;
  readonly mail: boolean;
};

const noun = { one: "film", many: "films" };

const linkOf = (world: World): IdentityLiveLink => ({
  state: "live",
  email: "jo@example.test",
  serverName: "forge",
  expiresAt: "2026-12-10T10:00:00Z",
  mail: world.mail,
  mediaServers: world.server === null ? [] : [{ kind: world.server, name: "Den" }],
  requests: world.requests,
  library: [{ contentType: "films", noun, works: world.library ? 12 : 0 }],
});

const statusOf = (world: World): RequestsMemberStatus => ({
  autoApprove: false,
  open: world.requests,
  types: [{ contentType: "films", limit: 3, noun, renewsAt: "2026-12-07T00:00:00Z", used: 0 }],
  zone: "UTC",
});

const mineOf = (world: World): NotificationsMine => ({
  mailSetUp: world.mail,
  switches: [],
  connections: [],
  email: {
    events: [],
    status: {
      shown: "ok",
      reason: "",
      since: null,
      until: null,
      lastSent: null,
      givenUp: 0,
      waiting: 0,
    },
  },
});

const servers = { Plex: myRows.plexWaiting, Jellyfin: myRows.jellyfinOffered };

const accessOf = (world: World): MediaserversMyAccess => ({
  ...myAccess,
  rows: world.server === null ? [] : [servers[world.server]],
});

const libraryOf = (world: World): RequestsLibraryPage => ({
  rows: world.library
    ? [
        {
          addedAt: "2026-12-01T10:00:00Z",
          contentType: "films",
          cuts: [],
          key: "salt-road",
          label: "The Salt Road",
          poster: null,
          year: 2024,
          standing: {
            workId: "w1",
            availability: "playable",
            ready: { levels: [], items: 1, playable: 0, released: 0 },
            unreleased: false,
            releaseDay: null,
            request: null,
          },
        },
      ]
    : [],
});

/** A step as the table expects it: its bar as "label percent", the current chapter starred. */
type Expected = readonly [StepId, bar: string | null, back: StepId | null, skip: StepId | null];

const drawn = (shown: readonly WelcomeRow[], at: WelcomeRow, world: World) => {
  const bar = barOf(
    shown,
    at,
    linkFacts(linkOf(world), world.passkeys, world.platformAuthenticator),
  );
  return bar === null
    ? null
    : bar
        .map((s) => `${s.label} ${String(Math.round(s.filled * 100))}${s.current ? "*" : ""}`)
        .join(" | ");
};

test.each<[string, World, Expected[]]>([
  [
    "a passkey device, mail, Plex, Requests and a library",
    {
      passkeys: true,
      platformAuthenticator: true,
      server: "Plex",
      requests: true,
      library: true,
      mail: true,
    },
    [
      ["invite", null, null, null],
      ["name", "Account 25* | Plex 0 | Library 0 | Request 0", "invite", null],
      ["pin", "Account 50* | Plex 0 | Library 0 | Request 0", "name", null],
      ["passkey", "Account 75* | Plex 0 | Library 0 | Request 0", null, null],
      ["email", "Account 100* | Plex 0 | Library 0 | Request 0", "passkey", null],
      ["sign-in", "Account 100 | Plex 50* | Library 0 | Request 0", "email", "whats-here"],
      ["get-app", "Account 100 | Plex 100* | Library 0 | Request 0", "sign-in", "whats-here"],
      ["whats-here", "Account 100 | Plex 100 | Library 100* | Request 0", "get-app", "request"],
      ["request", "Account 100 | Plex 100 | Library 100 | Request 50*", "whats-here", "map"],
      ["requested", "Account 100 | Plex 100 | Library 100 | Request 100*", "request", "map"],
      ["map", "Account 100 | Plex 100 | Library 100 | Request 100", "requested", null],
    ],
  ],
  [
    "passkeys without a device authenticator, and nothing else",
    {
      passkeys: true,
      platformAuthenticator: false,
      server: null,
      requests: false,
      library: false,
      mail: false,
    },
    [
      ["invite", null, null, null],
      ["name", "Account 50*", "invite", null],
      ["pin", "Account 100*", "name", null],
      ["map", "Account 100", null, null],
    ],
  ],
  [
    "no passkeys at this address, mail, Jellyfin and Requests",
    {
      passkeys: false,
      platformAuthenticator: true,
      server: "Jellyfin",
      requests: true,
      library: false,
      mail: true,
    },
    [
      ["invite", null, null, null],
      ["name", "Account 33* | Jellyfin 0 | Request 0", "invite", null],
      ["pin", "Account 67* | Jellyfin 0 | Request 0", "name", null],
      ["email", "Account 100* | Jellyfin 0 | Request 0", null, null],
      ["sign-in", "Account 100 | Jellyfin 50* | Request 0", "email", "request"],
      ["get-app", "Account 100 | Jellyfin 100* | Request 0", "sign-in", "request"],
      ["request", "Account 100 | Jellyfin 100 | Request 50*", "get-app", "map"],
      ["requested", "Account 100 | Jellyfin 100 | Request 100*", "request", "map"],
      ["map", "Account 100 | Jellyfin 100 | Request 100", "requested", null],
    ],
  ],
  [
    "a library and no Media Server or Requests",
    {
      passkeys: false,
      platformAuthenticator: false,
      server: null,
      requests: false,
      library: true,
      mail: false,
    },
    [
      ["invite", null, null, null],
      ["name", "Account 50* | Library 0", "invite", null],
      ["pin", "Account 100* | Library 0", "name", null],
      ["whats-here", "Account 100 | Library 100*", null, "map"],
      ["map", "Account 100 | Library 100", "whats-here", null],
    ],
  ],
])("with %s, both pages show the same steps and bars", (_, world, expected) => {
  const facts = linkFacts(linkOf(world), world.passkeys, world.platformAuthenticator);
  expect(
    memberFacts(
      statusOf(world),
      accessOf(world),
      libraryOf(world),
      mineOf(world),
      world.passkeys,
      world.platformAuthenticator,
    ),
  ).toEqual(facts);

  const shown = shownWelcome(welcomeSteps, facts);
  const have = { name: true, request: true };
  expect(
    shown.map((row) => [
      row.id,
      drawn(shown, row, world),
      backWelcome(shown, row)?.id ?? null,
      skipFrom(shown, row)?.id ?? null,
    ]),
  ).toEqual(expected);

  const firstOn = (page: WelcomeRow["page"]) => shown.find((row) => row.page === page)?.id;
  for (const row of welcomeSteps) {
    expect(placeWelcome(shown, row.page, row.id, have).id).toBe(
      shown.includes(row) ? row.id : firstOn(row.page),
    );
  }
  expect(placeWelcome(shown, "signup", "pin", {}).id).toBe("name");
  if (world.requests) {
    expect(placeWelcome(shown, "welcome", "requested", {}).id).toBe("request");
  }
  expect(placeWelcome(shown, "signup", undefined, {}).id).toBe("invite");
  expect(placeWelcome(shown, "welcome", "nowhere", {}).id).toBe(firstOn("welcome"));
});
