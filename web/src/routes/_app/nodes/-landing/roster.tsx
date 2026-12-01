import { Link } from "@tanstack/react-router";

import { NodeRoster, NodeRosterRow } from "../../../../ui/node-roster";
import type { Adding } from "../-add-node/add-node";
import { Findings } from "../-findings";
import type { Acting } from "../-manage/dialogs";
import { AddRow } from "./add-row";
import { RowMenu } from "./row-menu";
import { rosterGroup, rowKeys } from "./rows";
import { rosterOf } from "./roster-view";
import type { Landing } from "./view";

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
    <div {...rosterGroup}>
      <NodeRoster
        title="Nodes"
        label="Nodes list"
        count={landing.nodes.length}
        footer={landing.nodes.length === 1 ? <AddRow adding={adding} /> : undefined}
      >
        {landing.nodes.map((node) => (
          <NodeRosterRow
            key={node.id}
            node={rosterOf(node)}
            noRoles="No Roles yet"
            link={
              <Link
                to="/nodes/$nodeId"
                params={{ nodeId: node.id }}
                {...rowKeys}
                className="min-w-0 rounded-field py-0.5"
              />
            }
            actions={<RowMenu node={node} act={act} />}
          >
            <span className="pl-4">
              <Findings findings={node.findings} label={`What ${node.name} found`} />
            </span>
          </NodeRosterRow>
        ))}
      </NodeRoster>
    </div>
  );
}
