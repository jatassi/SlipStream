import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import type { TrashMark } from "../api/gen/model";
import { IconButton } from "../ui/icon-button";
import { List, ListRow } from "../ui/list";
import { Menu, type MenuEntry } from "../ui/menu";
import { Tray } from "../ui/tray";
import { appWords } from "../formats/paste-words";

export type MarkActions = {
  readonly reset: (mark: TrashMark) => void;
  readonly own: (mark: TrashMark) => void;
};

const link = "hover:underline";

function Title({ mark, name }: { mark: TrashMark; name: string }) {
  if (mark.targetId !== undefined) {
    return (
      <Link to="/settings/targets/$targetId" params={{ targetId: mark.targetId }} className={link}>
        {name}
      </Link>
    );
  }
  if (mark.formatId !== undefined) {
    return (
      <Link
        to="/settings/custom-formats/$formatId"
        params={{ formatId: mark.formatId }}
        className={link}
      >
        {name}
      </Link>
    );
  }
  return name;
}

const metaOf = (mark: TrashMark): string =>
  [
    appWords[mark.app],
    mark.removed ? "No longer in TRaSH Guides" : undefined,
    mark.changedHere.length > 0 ? `${String(mark.changedHere.length)} changed here` : undefined,
    mark.waiting > 0 ? `${String(mark.waiting)} waiting for your review` : undefined,
  ]
    .filter((part) => part !== undefined)
    .join(" · ");

function Actions({ mark, name, actions }: { mark: TrashMark; name: string; actions: MarkActions }) {
  const items: MenuEntry[] = [
    ...(mark.changedHere.length > 0 && !mark.removed
      ? [
          {
            label: "Reset to TRaSH Guides…",
            onSelect: () => {
              actions.reset(mark);
            },
          },
        ]
      : []),
    {
      label: "Keep as my own",
      onSelect: () => {
        actions.own(mark);
      },
    },
  ];
  return (
    <Menu
      label={`Actions for ${name}`}
      trigger={<IconButton icon="more" label={`Actions for ${name}`} />}
      items={items}
    />
  );
}

/** One kind of tracked thing, each with its app, its Changed here count and its actions. */
export function TrackedTray({
  title,
  marks,
  nameOf,
  actions,
  action,
}: {
  title: string;
  marks: readonly TrashMark[];
  nameOf: (mark: TrashMark) => string;
  actions: MarkActions;
  action?: ReactNode;
}) {
  return (
    <Tray title={title} count={marks.length} action={action}>
      {marks.length === 0 ? (
        <p className="text-muted">None from TRaSH Guides yet.</p>
      ) : (
        <List label={title}>
          {marks.map((mark) => (
            <ListRow
              key={mark.id}
              title={<Title mark={mark} name={nameOf(mark)} />}
              meta={metaOf(mark)}
              trailing={<Actions mark={mark} name={nameOf(mark)} actions={actions} />}
            />
          ))}
        </List>
      )}
    </Tray>
  );
}
