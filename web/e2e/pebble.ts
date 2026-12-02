import { type X509Certificate, createHash } from "node:crypto";
import { once } from "node:events";
import { readFile } from "node:fs/promises";
import type { IncomingMessage } from "node:http";
import { get } from "node:https";
import { connect } from "node:tls";

import { type Manifest, front } from "../harness/manifest.ts";
import { dialAsPlayer } from "./player.ts";

/** fake-acme's root, read from its GET /roots/0 over the run's own CA. */
async function pebbleRoot(m: Manifest): Promise<string> {
  const ca = await readFile(m.ca.file, "utf8");
  const res = await new Promise<IncomingMessage>((resolve, reject) => {
    get(`${front(m, "acme", "world")}/roots/0`, { ca }, resolve).on("error", reject);
  });
  res.setEncoding("utf8");
  let root = "";
  for await (const chunk of res) {
    root += String(chunk);
  }
  if (res.statusCode !== 200) {
    throw new Error(`fake-acme's /roots/0 answered ${String(res.statusCode)}`);
  }
  return root;
}

const spkiOf = (cert: X509Certificate): string =>
  createHash("sha256")
    .update(cert.publicKey.export({ type: "spki", format: "der" }))
    .digest("base64");

/**
 * The SPKI hash, as Chromium's --ignore-certificate-errors-spki-list takes
 * it, of the certificate host serves to player on port 443, once the chain
 * it serves verifies to fake-acme's root and names host. A browser that
 * pins it trusts Pebble's root for host alone.
 */
export async function pebbleTrusted(m: Manifest, player: string, host: string): Promise<string> {
  const ca = await pebbleRoot(m);
  const socket = await dialAsPlayer(m, player, host, 443);
  const tls = connect({ socket, servername: host, ca });
  await once(tls, "secureConnect");
  const leaf = tls.getPeerX509Certificate();
  tls.destroy();
  if (leaf === undefined) {
    throw new Error(`${host} served no certificate`);
  }
  return spkiOf(leaf);
}
