import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import type {
  NodesRoleBoard,
  ReachabilityRelayCandidate,
  ReachabilityRelaySetup,
} from "../../api/gen/model";
import { getGetRoleBoardQueryKey, getRoleBoard } from "../../api/gen/query/nodes/nodes";
import { assignmentOf, draftOf, seatOf, withRole } from "../../nodes/roles";
import { ReviewDialog } from "../../routes/_app/nodes/-roles/review";
import { Button } from "../../ui/button";
import { Holder } from "./holder";
import type { SetupMode } from "./mode";
import { useRelayRefresh } from "./refresh";

type Change = Parameters<typeof ReviewDialog>[0]["change"];

/** Relaying on the chosen server, and off the Relay Node it replaces. */
function changeOf(board: NodesRoleBoard, chosen: string, holder: string | undefined): Change {
  const to = seatOf(board, chosen);
  const set = [assignmentOf(chosen, withRole(draftOf(board, to), "relaying", true))];
  if (holder !== undefined) {
    set.unshift(
      assignmentOf(holder, withRole(draftOf(board, seatOf(board, holder)), "relaying", false)),
    );
  }
  return { basis: board.basis, set };
}

function Assign({
  label,
  chosen,
  holder,
  onApplied,
}: {
  label: string;
  chosen: string;
  holder: string | undefined;
  onApplied: () => void;
}) {
  const refresh = useRelayRefresh();
  const board = useQuery({
    queryKey: getGetRoleBoardQueryKey(),
    queryFn: ({ signal }) => getRoleBoard({ signal }),
  }).data;
  const [reviewing, setReviewing] = useState<Change>();
  return (
    <div>
      <Button
        disabled={board === undefined}
        onClick={() => {
          if (board !== undefined) {
            setReviewing(changeOf(board, chosen, holder));
          }
        }}
      >
        {label}
      </Button>
      {reviewing !== undefined && (
        <ReviewDialog
          change={reviewing}
          onClose={() => {
            setReviewing(undefined);
          }}
          onApplied={async () => {
            setReviewing(undefined);
            onApplied();
            await refresh();
          }}
        />
      )}
    </div>
  );
}

/**
 * Step 2: the Relaying Role on the chosen server through the Review, which
 * refuses with the probe's reason, then the ports the Relay Node couldn't
 * listen on. A replace moves the Role from the Relay Node in one change.
 */
export function RoleStep({
  setup,
  mode,
  chosen,
  moved,
  onMoved,
}: {
  setup: ReachabilityRelaySetup;
  mode: SetupMode;
  chosen: ReachabilityRelayCandidate | undefined;
  moved: boolean;
  onMoved: () => void;
}) {
  const assigned = mode === "set-up" ? setup.holder !== null : moved || setup.draining !== null;
  if (assigned) {
    return <Holder setup={setup} />;
  }
  if (chosen === undefined) {
    return null;
  }
  return mode === "set-up" ? (
    <Assign
      label={`Give ${chosen.name} the Relaying Role`}
      chosen={chosen.nodeId}
      holder={undefined}
      onApplied={onMoved}
    />
  ) : (
    <Assign
      label={`Move the Relaying Role to ${chosen.name}`}
      chosen={chosen.nodeId}
      holder={setup.holder?.nodeId}
      onApplied={onMoved}
    />
  );
}
