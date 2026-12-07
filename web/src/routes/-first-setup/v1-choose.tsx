import { useState } from "react";

import type { IntakeFoundNode, IntakeRun } from "../../api/gen/model";
import { createIntakeRun, useGetIntakeFoundSuspense } from "../../api/gen/query/intake/intake";
import { FolderBrowser } from "../../folders/folder-browser";
import type { FolderCheck } from "../../folders/verdict";
import { refusalOf } from "../../targets/attempt";
import { listed } from "../../targets/words";
import { Button } from "../../ui/button";
import { Data } from "../../ui/data";
import { List, ListRow } from "../../ui/list";
// oxlint-disable-next-line import/max-dependencies -- the face offers what each Node found and the browser for any other file
import { ProgressBar } from "../../ui/progress";
import { Select } from "../../ui/select";
import { SignalLine } from "../../ui/signal-line";
import { StepFooter, type StepNav } from "./frame";

const source = "slipstream-v1";

// A database is a file the browser picks itself, so no folder is judged.
const anyFile: FolderCheck = {
  rules: ["database"],
  judge: () => Promise.resolve({ usable: false, sentence: "" }),
};

type Chooser = {
  readonly busy: string | undefined;
  readonly choose: (node: string, path: string) => void;
};

function useChoose() {
  const [busy, setBusy] = useState<string>();
  const [failure, setFailure] = useState<string>();
  const choose = async (node: string, path: string) => {
    setBusy(`${node} ${path}`);
    setFailure(undefined);
    try {
      await createIntakeRun({ source, node, path });
    } catch (error) {
      setFailure(refusalOf(error));
    } finally {
      setBusy(undefined);
    }
  };
  return {
    failure,
    chooser: {
      busy,
      choose: (node: string, path: string) => void choose(node, path),
    } satisfies Chooser,
  };
}

function noneFound(nodes: readonly IntakeFoundNode[]): string {
  const accounts = [...new Set(nodes.map((node) => node.account))];
  return `SlipStream v1 isn't in its usual place for ${listed(accounts, "or")} on any Node. Choose its database file.`;
}

/** The path cut in its folders when it can't fit, so the file name always shows. */
function FilePath({ path }: { path: string }) {
  const cut = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\")) + 1;
  return (
    <Data className="inline-flex max-w-full min-w-0 align-bottom">
      <span className="truncate">{path.slice(0, cut)}</span>
      <span className="shrink-0">{path.slice(cut)}</span>
    </Data>
  );
}

function Found({
  nodes,
  chooser,
  disabled,
}: {
  nodes: readonly IntakeFoundNode[];
  chooser: Chooser;
  disabled: boolean;
}) {
  const found = nodes.flatMap((node) => node.paths.map((path) => ({ node, path })));
  if (found.length === 0) {
    return <p>{noneFound(nodes)}</p>;
  }
  return (
    <List label="SlipStream v1 databases found">
      {found.map(({ node, path }) => (
        <ListRow
          key={`${node.node} ${path}`}
          wrap
          title={
            <>
              Found on {node.name}: <FilePath path={path} />
            </>
          }
          trailing={
            <Button
              size="small"
              busy={chooser.busy === `${node.node} ${path}`}
              disabled={disabled}
              onClick={() => {
                chooser.choose(node.node, path);
              }}
            >
              Use this file
            </Button>
          }
        />
      ))}
    </List>
  );
}

function ChooseAnother({
  nodes,
  chooser,
  disabled,
}: {
  nodes: readonly IntakeFoundNode[];
  chooser: Chooser;
  disabled: boolean;
}) {
  const [node, setNode] = useState(nodes[0]?.node ?? "");
  const [open, setOpen] = useState(false);
  const chosen = nodes.find((candidate) => candidate.node === node);
  return (
    <div className="flex flex-wrap items-end gap-2">
      {nodes.length > 1 && (
        <Select
          label="Node"
          value={node}
          options={nodes.map((candidate) => ({ value: candidate.node, label: candidate.name }))}
          onValueChange={setNode}
        />
      )}
      <Button
        disabled={disabled || chosen === undefined}
        onClick={() => {
          setOpen(true);
        }}
      >
        Choose another file
      </Button>
      {chosen !== undefined && (
        <FolderBrowser
          nodeId={chosen.node}
          nodeName={chosen.name}
          open={open}
          onOpenChange={setOpen}
          startPath=""
          check={anyFile}
          purpose="database"
          confirmVerb="Use"
          allowNewFolder={false}
          onPick={(path) => {
            chooser.choose(chosen.node, path);
          }}
        />
      )}
    </div>
  );
}

/** v1's database where v1 keeps it on each Node, any other file through the browser, and why a file was refused. */
export function V1Choose({ run, nav }: { run: IntakeRun | null; nav: StepNav }) {
  const { nodes } = useGetIntakeFoundSuspense({ source }).data;
  const { failure, chooser } = useChoose();
  const reading = run?.state === "reading";
  const disabled = chooser.busy !== undefined || reading;
  return (
    <>
      <Found nodes={nodes} chooser={chooser} disabled={disabled} />
      <ChooseAnother nodes={nodes} chooser={chooser} disabled={disabled} />
      {reading && (
        <ProgressBar label="Reading SlipStream v1's database" value={null} motion="live" />
      )}
      {run?.refusal !== undefined && (
        <SignalLine tone="fail" announce>
          {run.refusal.text}
        </SignalLine>
      )}
      {failure !== undefined && (
        <SignalLine tone="fail" announce>
          {failure}
        </SignalLine>
      )}
      <StepFooter nav={nav} primary={false} />
    </>
  );
}
