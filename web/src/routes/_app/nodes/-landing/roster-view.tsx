import { nodeStates } from "../../../../nodes/state";
import type { RosterNode, RosterRole } from "../../../../ui/node-roster";
import { PlainTime } from "../../../../ui/relative-time";
import type { Status } from "../../../../ui/status-mark";
import { type NodeRow, type RoleChip, shareDone } from "./view";

const torrentsLine = ({ torrents }: NodeRow): string =>
  torrents.length === 0
    ? ""
    : `Downloading ${torrents.map((torrent) => `${torrent.title}, ${shareDone(torrent)}`).join(" · ")}`;

const lamps = { ok: "ok", warn: "warn", fail: "bad", live: "info" } as const satisfies Record<
  (typeof nodeStates)[keyof typeof nodeStates]["lamp"],
  Status
>;

const roleState = ({ state }: RoleChip): RosterRole["state"] =>
  state === "covering"
    ? "covering"
    : state === "holding" || state === "keeping"
      ? "holding"
      : "covered";

function lineOf(node: NodeRow) {
  const reach = node.facts.slice(1).join(" · ");
  if (node.seenAt === undefined) {
    return reach;
  }
  return (
    <>
      Last seen <PlainTime at={node.seenAt} form="age" />
      {reach !== "" && ` · ${reach}`}
    </>
  );
}

/** A Node as the roster row shows it: its lamp, its state and reach, what it downloads and its Roles. */
export const rosterOf = (node: NodeRow): RosterNode => ({
  id: node.id,
  name: node.name,
  lamp: lamps[nodeStates[node.state].lamp],
  word: node.facts[0] ?? nodeStates[node.state].word,
  line: lineOf(node),
  activity: torrentsLine(node),
  roles: node.roles.map((role) => ({ key: role.role, words: role.words, state: roleState(role) })),
});
