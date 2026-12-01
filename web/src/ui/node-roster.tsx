import { Chip, StatusMark, type Status, Tray, TrayRow } from "@jatassi/kit";
import { type ReactElement, type ReactNode, cloneElement } from "react";

/** One Role on a Node's row: held, covering for an away Node, or covered while its Node is away. */
export type RosterRole = {
  readonly key: string;
  readonly words: string;
  readonly state: "holding" | "covering" | "covered";
};

/** One Node as the roster shows it. `line` follows the state's word, and `activity` says what it is doing now. */
export type RosterNode = {
  readonly id: string;
  readonly name: string;
  readonly lamp: Status;
  readonly word: string;
  readonly line: ReactNode;
  readonly activity: string;
  readonly roles: readonly RosterRole[];
};

function Roles({ node, noRoles }: { node: RosterNode; noRoles: string }) {
  if (node.roles.length === 0) {
    return <span className="text-small text-muted">{noRoles}</span>;
  }
  return (
    <span className="flex flex-wrap justify-end gap-1.5 phone:justify-start">
      {node.roles.map((role) => (
        <span key={role.key} className={role.state === "covered" ? "opacity-60" : ""}>
          <Chip {...(role.state === "covering" && { status: "run" as const, dot: true })}>
            {role.words}
          </Chip>
        </span>
      ))}
    </span>
  );
}

function Words({ node, children }: { node: RosterNode; children: ReactNode }) {
  return (
    <span className="grid min-w-0 gap-1">
      <span className="flex min-w-0 items-center gap-2">
        <StatusMark status={node.lamp} shape="dot" />
        <span className="font-strong whitespace-nowrap text-text">{node.name}</span>
        <span className="min-w-0 truncate text-label text-muted phone:whitespace-normal">
          {node.word}
          {node.line !== "" && (
            <>
              {" "}
              <span aria-hidden="true" className="text-faint">
                ·
              </span>{" "}
              {node.line}
            </>
          )}
        </span>
      </span>
      {node.activity !== "" && <span className="pl-4 text-label text-muted">{node.activity}</span>}
      {children}
    </span>
  );
}

/**
 * One Node's row on the kit's Node roster pattern: its lamp, name, state and
 * how it is reached, what it is doing and `children` (such as what its checks
 * found) inside `link`, then its Role chips and `actions`.
 */
export function NodeRosterRow({
  node,
  link,
  actions,
  noRoles,
  children,
}: {
  readonly node: RosterNode;
  /** The link to the Node, which gets the row's words as its children. */
  readonly link: ReactElement<{ children?: ReactNode }>;
  readonly actions: ReactNode;
  /** Shown for a Node with no Roles. */
  readonly noRoles: string;
  readonly children?: ReactNode;
}) {
  return (
    <TrayRow
      // oxlint-disable-next-line jsx-a11y/prefer-tag-over-role -- the kit's TrayRow is a div, and its hairline needs rows to be siblings
      role="listitem"
      className="grid grid-cols-[minmax(0,1fr)_minmax(0,auto)_auto] items-center gap-x-6 gap-y-2 py-2.5 pr-2 pl-4 phone:grid-cols-[minmax(0,1fr)_auto] phone:items-start"
    >
      {cloneElement(link, undefined, <Words node={node}>{children}</Words>)}
      <span className="phone:col-start-1 phone:pl-4">
        <Roles node={node} noRoles={noRoles} />
      </span>
      <span className="phone:col-start-2 phone:row-start-1">{actions}</span>
    </TrayRow>
  );
}

/** Every Node in a tray, one NodeRosterRow each, with a footer band such as an offer to add the next one. */
export function NodeRoster({
  title,
  label,
  count,
  footer,
  children,
}: {
  readonly title: string;
  readonly label: string;
  readonly count: number;
  readonly footer?: ReactNode;
  readonly children: ReactNode;
}) {
  return (
    <Tray title={title} count={count} footer={footer}>
      {/* oxlint-disable-next-line jsx-a11y/prefer-tag-over-role -- the rows are the kit's TrayRow divs */}
      <div role="list" aria-label={label}>
        {children}
      </div>
    </Tray>
  );
}
