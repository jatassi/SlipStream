import type { Plan, Plane, Point3 } from "@anatomy/iso-kit";

/**
 * The canonical tile: the Controller's site, centred on its anchor, standing
 * on the floor at z = 0. A Worker's tile is the same tile at WORKER_SCALE.
 */
export const TILE: Plan = { x: -170, y: -120, w: 340, d: 240, r: 12 };
export const FEET = 10;
export const SLAB = 14;
export const TOP = FEET + SLAB;
export const WORKER_SCALE = 0.72;

/** The camera every Diagram is drawn from, as in the prototype. */
export const AZIMUTH = 45;

/** The glass conduit of a link: it lies on the floor and runs under each tile's slab to a riser. */
export const CONDUIT = 2.6;
export const RISER = 10;
const RISER_AT = { controller: 64, worker: 44 };

const RING_1 = 600;
const RING_2 = 1160;

// A ray at one of these angles clears the tiles' feet at both ends, and
// ring 2's rays pass between ring 1's tiles.
const SLOTS: readonly { readonly radius: number; readonly degrees: number }[] = [
  ...[-22.5, 157.5, 22.5, -157.5, -67.5, 112.5, 67.5, -112.5].map((degrees) => ({
    radius: RING_1,
    degrees,
  })),
  ...[0, 180, 45, -135, -45, 135].map((degrees) => ({ radius: RING_2, degrees })),
];

/** The most Nodes the Diagram draws: the Controller and a slot for each Worker. */
export const MOST_NODES = SLOTS.length + 1;

export type Placement = {
  readonly id: string;
  readonly at: Plane;
  readonly scale: number;
};

/** A riser a conduit stands on: its centre on the floor, the way it runs, and its tile's scale. */
export type Riser = {
  readonly at: Plane;
  readonly degrees: number;
  readonly scale: number;
};

export type Route = {
  readonly worker: string;
  /** The Relay Node the link runs through, whose tile it starts from; undefined while it runs straight to the Controller. */
  readonly via: string | undefined;
  readonly points: readonly [Point3, Point3];
  /** The riser each end stands on. */
  readonly risers: readonly [Riser, Riser];
};

export type Layout = {
  /** Every tile, back to front. */
  readonly tiles: readonly Placement[];
  readonly links: readonly Route[];
  /** The Workers past MOST_NODES, which only the Roster lists. */
  readonly unplaced: number;
};

const depth = ([x, y]: Plane): number => x + y;

const degreesFrom = ([x0, y0]: Plane, [x1, y1]: Plane): number =>
  (Math.atan2(y1 - y0, x1 - x0) * 180) / Math.PI;

const step = ([x, y]: Plane, degrees: number, distance: number): Plane => {
  const radians = (degrees * Math.PI) / 180;
  return [x + Math.cos(radians) * distance, y + Math.sin(radians) * distance];
};

/** A tile a conduit ends under: its centre, how far from it the riser stands, and its scale. */
type End = { readonly at: Plane; readonly riser: number; readonly scale: number };

function routeOf(worker: string, via: string | undefined, from: End, to: End): Route {
  const out = degreesFrom(from.at, to.at);
  const back = degreesFrom(to.at, from.at);
  const [ax, ay] = step(from.at, out, from.riser + (RISER * from.scale) / 2);
  const [bx, by] = step(to.at, back, to.riser + (RISER * to.scale) / 2);
  return {
    worker,
    via,
    points: [
      [ax, ay, CONDUIT],
      [bx, by, CONDUIT],
    ],
    risers: [
      { at: step(from.at, out, from.riser), degrees: out, scale: from.scale },
      { at: step(to.at, back, to.riser), degrees: out, scale: to.scale },
    ],
  };
}

const workerEnd = (at: Plane): End => ({
  at,
  riser: RISER_AT.worker * WORKER_SCALE,
  scale: WORKER_SCALE,
});

/**
 * Where each Node stands: the Controller at the centre, then each Worker in
 * pairing order on the slots around it. A straight conduit on the floor
 * links each Worker to the Controller, or to the Relay Node's tile while its
 * link runs through the Relay Node, whose own conduit carries it on.
 */
export function layoutOf(
  controller: string,
  workers: readonly string[],
  vias: ReadonlyMap<string, string>,
): Layout {
  const placed = workers.slice(0, SLOTS.length);
  const tiles: Placement[] = [
    { id: controller, at: [0, 0], scale: 1 },
    ...placed.map((worker, index): Placement => {
      const slot = SLOTS[index];
      if (slot === undefined) {
        throw new Error(`no slot ${String(index)}`);
      }
      const radians = (slot.degrees * Math.PI) / 180;
      return {
        id: worker,
        at: [Math.cos(radians) * slot.radius, Math.sin(radians) * slot.radius],
        scale: WORKER_SCALE,
      };
    }),
  ];
  const byId = new Map(tiles.map((tile) => [tile.id, tile]));
  const centre: End = { at: [0, 0], riser: RISER_AT.controller, scale: 1 };
  const links = tiles.slice(1).map(({ id, at }) => {
    const relay = vias.get(id);
    const via = relay === undefined ? undefined : byId.get(relay);
    return via === undefined || via.id === controller
      ? routeOf(id, undefined, centre, workerEnd(at))
      : routeOf(id, via.id, workerEnd(via.at), workerEnd(at));
  });
  return {
    tiles: tiles.toSorted((a, b) => depth(a.at) - depth(b.at)),
    links,
    unplaced: workers.length - placed.length,
  };
}

/** The corners of a tile's plan, placed: for fitting and for depth. */
export function planOf({ at: [x, y], scale }: Placement): Plan {
  return {
    x: x + TILE.x * scale,
    y: y + TILE.y * scale,
    w: TILE.w * scale,
    d: TILE.d * scale,
    r: TILE.r * scale,
  };
}
