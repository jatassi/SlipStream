import type { NodeRowView, NodeStanding } from "../../../../ui/node-roster";
import type { NodeState } from "../../../../nodes/state";
import { type NodeRow, shareDone } from "./view";

// The kit's roster has no standing for a Node on another version; its lamp reads amber, as offline's does.
const standings: { readonly [S in NodeState]: NodeStanding } = {
  online: "online",
  reconnecting: "reconnecting",
  offline: "offline",
  lapsed: "lapsed",
  mismatched: "offline",
  restarting: "restarting",
};

function activityOf({ torrents, roles }: NodeRow): string {
  if (torrents.length > 0) {
    return `Downloading ${torrents.map((torrent) => `${torrent.title}, ${shareDone(torrent)}`).join(" · ")}`;
  }
  return roles.length === 0 ? "No Roles yet" : "";
}

/** A Node as the kit's roster row shows it: its lamp, its state and reach, what it downloads and its Roles. */
export const rosterOf = (node: NodeRow): NodeRowView => ({
  id: node.id,
  name: node.name,
  standing: standings[node.state],
  word: node.facts[0] ?? "",
  line: [...(node.seenAt === undefined ? [] : [node.plaque]), ...node.facts.slice(1)].join(" · "),
  activity: activityOf(node),
  roles: node.roles.map((role) => ({
    key: role.role,
    label: role.words,
    state: role.state === "covering" ? "covering" : "holding",
  })),
});
