import { Link } from "@tanstack/react-router";

import type { UpdatesNode } from "../../api/gen/model";
import { retryNodeUpdate } from "../../api/gen/query/updates/updates";
import { nodeRowWords } from "../../routes/_app/nodes/-overview/update-row";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { ReadOnlyField } from "../../ui/read-only-field";
import { Section } from "../../ui/section";

function RetryButton({ node }: { node: UpdatesNode }) {
  const retry = useAttempt(() => retryNodeUpdate(node.id));
  return (
    <div className="flex flex-col items-start gap-2">
      {retry.failure}
      <Button size="small" busy={retry.busy} aria-label={`Retry ${node.name}`} onClick={retry.run}>
        Retry
      </Button>
    </div>
  );
}

function NodeRow({ node }: { node: UpdatesNode }) {
  const { row } = node;
  return (
    <li aria-label={node.name} className="flex flex-col gap-2 px-4 py-3">
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <Link
          to="/nodes/$nodeId"
          params={{ nodeId: node.id }}
          className="font-medium text-ink-1 underline decoration-ink-3 underline-offset-4 hover:decoration-ink-1"
        >
          {node.name}
        </Link>
        {node.version !== null && <span className="text-ink-3 tabular-nums">{node.version}</span>}
        <span className="text-ink-2">{nodeRowWords(row)}</span>
      </div>
      {row.state === "failed" && <RetryButton node={node} />}
      {row.state === "manual" && <ReadOnlyField label="Pull command" value={row.pull} />}
    </li>
  );
}

/** Each Node's update, shown once the install has two or more. */
export function NodeRows({ nodes }: { nodes: readonly UpdatesNode[] }) {
  if (nodes.length < 2) {
    return null;
  }
  return (
    <Section title="Nodes">
      <ul
        aria-label="Nodes"
        className="flex flex-col rounded-card bg-glass ring-1 ring-hairline ring-inset *:not-first:shadow-[inset_0_1px_0_var(--color-hairline)]"
      >
        {nodes.map((node) => (
          <NodeRow key={node.id} node={node} />
        ))}
      </ul>
    </Section>
  );
}
