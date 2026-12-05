import { HttpResponse, http } from "msw";

import type {
  CertificatesCertificate,
  ReachabilityCard,
  ReachabilityRelaySeat,
  ReachabilityRelaySetup,
} from "../api/gen/model";
import { cards } from "./remote-access";

export const relayFraId = "0199f3c0-4444-7000-8000-000000000001";
export const uiExposureId = "0199f3c0-4444-7000-8000-000000000002";
export const plexExposureId = "0199f3c0-4444-7000-8000-000000000003";

export const relayFra: ReachabilityRelaySeat = {
  nodeId: relayFraId,
  name: "relay-fra",
  public4: "198.51.100.8",
  global6: "2001:db8:8::8",
  standing: "online",
};

/** The Needs a relay card with its Set up a Relay Node button. */
export const needsRelayCard: ReachabilityCard = {
  ...cards.fail,
  fix: { ...cards.fail.fix, action: { kind: "set-up-relay", label: "Set up a Relay Node" } },
};

/** relay-fra holds Relaying and listens on every port, with the UI and portal relayed and its name not set yet. */
export function relaySetup(over: Partial<ReachabilityRelaySetup> = {}): ReachabilityRelaySetup {
  return {
    lead: "node-address",
    candidates: [{ nodeId: relayFraId, name: "relay-fra", public4: "198.51.100.8", caveats: [] }],
    holder: relayFra,
    draining: null,
    listeners: [{ forward: uiExposureId, family: "ipv4", bound: true }],
    exposures: [
      {
        id: uiExposureId,
        kind: "ui-portal",
        label: "SlipStream",
        relayed: true,
        needsRelay: false,
        port: null,
        ipv6Enough: false,
      },
    ],
    dns: null,
    plex: [],
    address: { current: "" },
    status: {
      counts: { work: 0, lookRight: 0, untested: 0, fix: 0, relay: 1 },
      parts: [{ tone: "fail", text: "SlipStream needs a relay" }],
    },
    recheckMs: 30_000,
    ...over,
  };
}

export const certificate = (
  over: Partial<CertificatesCertificate> = {},
): CertificatesCertificate => ({
  name: "slipstream.example.com",
  source: "lets-encrypt",
  stage: "waiting-for-name",
  ...over,
});

/**
 * The dialog's reads and writes: each read of the relay setup takes the next
 * answer, the last one repeating, and each Plex URL write is recorded.
 */
export function relaySetupServer(
  answers: readonly ReachabilityRelaySetup[],
  cert: CertificatesCertificate = certificate(),
) {
  let reads = 0;
  let shown = 0;
  const plexWrites: string[] = [];
  return {
    plexWrites,
    reads: () => reads,
    /** Moves every later read on to the next answer. */
    advance: () => {
      shown += 1;
      return reads;
    },
    handlers: [
      http.get("*/api/v1/remote-access/relay-setup", () => {
        reads += 1;
        return HttpResponse.json(answers[Math.min(shown, answers.length - 1)]);
      }),
      http.get("*/api/v1/certificates", () => HttpResponse.json(cert)),
      http.post("*/api/v1/remote-access/exposures/:id/plex-urls", ({ params }) => {
        plexWrites.push(String(params["id"]));
        return HttpResponse.json({ wrote: true, manual: [] });
      }),
    ],
  };
}
