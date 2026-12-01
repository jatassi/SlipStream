import { Link } from "@tanstack/react-router";

import { NodeRoster } from "../../../../ui/node-roster";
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
        roles="Roles"
        footer={landing.nodes.length === 1 ? <AddRow adding={adding} /> : undefined}
        entries={landing.nodes.map((node) => ({
          view: rosterOf(node),
          link: <Link to="/nodes/$nodeId" params={{ nodeId: node.id }} {...rowKeys} />,
          actions: <RowMenu node={node} act={act} />,
          detail: <Findings findings={node.findings} label={`What ${node.name} found`} />,
        }))}
      />
    </div>
  );
}
