import { once } from "node:events";
import { type AddressInfo, type Socket, connect, createServer } from "node:net";

import type { Manifest } from "../harness/manifest.ts";

// SOCKS5's version, its no-auth and username methods and CONNECT with a
// domain name (RFC 1928), and the username sub-negotiation's version (RFC
// 1929).
const socks = 5;
const noAuth = 0;
const username = 2;
const authVersion = 1;
const cmdConnect = 1;
const atypDomain = 3;
const replyLength = 10;

async function take(socket: Socket, n: number): Promise<Buffer> {
  const chunk: unknown = socket.read(n);
  if (Buffer.isBuffer(chunk)) {
    return chunk;
  }
  if (socket.readableEnded || socket.destroyed) {
    throw new Error("the connection closed during the SOCKS5 greeting");
  }
  await once(socket, "readable");
  return take(socket, n);
}

/** The outside dialer's SOCKS5 front, which the run's players connect through. */
function outsideOf(m: Manifest): { host: string; port: number } {
  const front = m.fronts.find((f) => f.target === "outside" && f.node === "world");
  if (front === undefined) {
    throw new Error("the run has no outside dialer");
  }
  const at = front.address.lastIndexOf(":");
  return {
    host: front.address.slice(0, at),
    port: Number(front.address.slice(at + 1)),
  };
}

/** A connection to the outside dialer, signed in as player and ready for its request. */
async function signedIn(m: Manifest, player: string): Promise<Socket> {
  const up = connect(outsideOf(m));
  up.pause();
  await once(up, "connect");
  up.write(Buffer.from([socks, 1, username]));
  await take(up, 2);
  const name = Buffer.from(player);
  up.write(Buffer.concat([Buffer.from([authVersion, name.length]), name, Buffer.from([0])]));
  const [, status] = await take(up, 2);
  if (status !== 0) {
    up.destroy();
    throw new Error(`the outside dialer has no player ${player}`);
  }
  return up;
}

/** A connection to host and port as the player makes it, through the outside dialer. */
export async function dialAsPlayer(
  m: Manifest,
  player: string,
  host: string,
  port: number,
): Promise<Socket> {
  const up = await signedIn(m, player);
  const name = Buffer.from(host);
  const at = Buffer.alloc(2);
  at.writeUInt16BE(port);
  up.write(Buffer.concat([Buffer.from([socks, cmdConnect, 0, atypDomain, name.length]), name, at]));
  const reply = await take(up, replyLength);
  if (reply[1] !== 0) {
    up.destroy();
    throw new Error(
      `the outside dialer refused ${host}:${String(port)} with code ${String(reply[1])}`,
    );
  }
  return up;
}

/** Answers the browser's greeting, then copies its connection to the outside dialer, signed in as player. */
async function bridge(
  browser: Socket,
  m: Manifest,
  player: string,
  track: (socket: Socket) => void,
): Promise<void> {
  browser.pause();
  try {
    const [, methods = 0] = await take(browser, 2);
    await take(browser, methods);
    browser.write(Buffer.from([socks, noAuth]));
    const up = await signedIn(m, player);
    track(up);
    up.on("error", () => {
      browser.destroy();
    });
    browser.on("error", () => {
      up.destroy();
    });
    browser.pipe(up);
    up.pipe(browser);
  } catch {
    browser.destroy();
  }
}

/**
 * A SOCKS5 front for a browser playing the Scenario's player: Chromium
 * signs in to no SOCKS5 proxy, so this one takes its connections without
 * a username and opens each on the outside dialer signed in as the player,
 * which resolves the relayed names as fake-dns answers them.
 */
export async function playerProxy(
  m: Manifest,
  player: string,
): Promise<{ server: string; close: () => Promise<void> }> {
  const sockets = new Set<Socket>();
  const track = (socket: Socket) => {
    sockets.add(socket);
    socket.on("close", () => {
      sockets.delete(socket);
    });
  };
  const proxy = createServer((browser) => {
    track(browser);
    void bridge(browser, m, player, track);
  });
  proxy.listen(0, "127.0.0.1");
  await once(proxy, "listening");
  const bound: AddressInfo | string | null = proxy.address();
  if (bound === null || typeof bound === "string") {
    throw new Error("the player's proxy has no TCP address");
  }
  const { port } = bound;
  return {
    server: `socks5://127.0.0.1:${String(port)}`,
    close: async () => {
      for (const socket of sockets) {
        socket.destroy();
      }
      proxy.close();
      await once(proxy, "close");
    },
  };
}
