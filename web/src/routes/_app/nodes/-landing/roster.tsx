import { Link } from "@tanstack/react-router";

import { RoleChips } from "../../../../nodes/role-chips";
import { NodeLamp } from "../../../../nodes/state-mark";
import { PlainTime } from "../../../../ui/relative-time";
import type { Adding } from "../-add-node/add-node";
import { Findings } from "../-findings";
import type { Acting } from "../-manage/dialogs";
import { AddRow } from "./add-row";
import { RowMenu } from "./row-menu";
import { rosterGroup, rowKeys, rowShell, rowWash } from "./rows";
// oxlint-disable-next-line import/max-dependencies -- a Roster row draws its lamp, Roles, findings, age and menu
import { type Landing, type NodeRow, shareDone } from "./view";

const torrentsLine = ({ torrents }: NodeRow): string =>
  `Downloading ${torrents.map((torrent) => `${torrent.title}, ${shareDone(torrent)}`).join(" · ")}`;

function RosterRow({ node, act }: { node: NodeRow; act: (acting: Acting) => void }) {
  return (
    <li className={rowShell}>
      <div className="flex items-start gap-1 pr-2">
        <Link
          to="/nodes/$nodeId"
          params={{ nodeId: node.id }}
          {...rowKeys}
          className={`flex min-w-0 flex-1 items-start gap-3 px-4 py-3 ${rowWash}`}
        >
          <span className="flex h-(--body-line-height) items-center">
            <NodeLamp state={node.state} decorative />
          </span>
          <span className="flex min-w-0 flex-1 flex-col gap-1.5">
            <span className="text-(length:--body-size) leading-(--body-line-height) font-strong text-text in-data-[density=touch]:text-dialog-title in-data-[density=touch]:font-title">
              {node.name}
            </span>
            <span className="text-small text-muted">
              {node.facts[0]}
              {node.seenAt !== undefined && (
                <>
                  {" · Last seen "}
                  <PlainTime at={node.seenAt} form="age" />
                </>
              )}
              {node.facts.slice(1).map((fact) => ` · ${fact}`)}
            </span>
            <RoleChips roles={node.roles} />
            {node.torrents.length > 0 && (
              <span className="text-small text-muted">{torrentsLine(node)}</span>
            )}
            <Findings findings={node.findings} label={`What ${node.name} found`} />
          </span>
        </Link>
        <span className="pt-2">
          <RowMenu node={node} act={act} />
        </span>
      </div>
    </li>
  );
}

/**
 * Every Node as a row: its state, Roles, when it was last seen and how it is
 * reached. It says everything the Diagram draws, for a screen reader and for
 * a narrow window.
 */
export function Roster({
  landing,
  adding,
  act,
}: {
  landing: Landing;
  adding: Adding;
  act: (acting: Acting) => void;
}) {
  return (
    <ul
      aria-label="Nodes list"
      {...rosterGroup}
      className="rounded-card bg-panel ring-1 ring-line ring-inset"
    >
      {landing.nodes.map((node) => (
        <RosterRow key={node.id} node={node} act={act} />
      ))}
      {landing.nodes.length === 1 && <AddRow adding={adding} />}
    </ul>
  );
}
