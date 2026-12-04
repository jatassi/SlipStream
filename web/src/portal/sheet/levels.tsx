import { useState } from "react";

import type { WorksContentType } from "../../api/gen/model";
import { Button } from "../../ui/button";
import { Checkbox } from "../../ui/checkbox";
import { IconButton } from "../../ui/icon-button";
import { Tray } from "../../ui/tray";
import { FollowButton } from "../work/follow-button";
import { inSentence } from "../words";
import type { ItemFacts, LevelFacts } from "./facts";
import type { PickEvent } from "./picks";

type Dispatch = (e: PickEvent) => void;

function Picked({
  label,
  line,
  checked,
  indeterminate = false,
  disabled,
  onCheckedChange,
}: {
  label: string;
  line: string;
  checked: boolean;
  indeterminate?: boolean;
  disabled: boolean;
  onCheckedChange: (on: boolean) => void;
}) {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-0.5">
      <Checkbox
        label={label}
        checked={checked}
        indeterminate={indeterminate}
        disabled={disabled}
        onCheckedChange={onCheckedChange}
      />
      {line !== "" && <span className="pl-[25px] text-small text-muted">{line}</span>}
    </div>
  );
}

function ItemRows({
  label,
  items,
  dispatch,
}: {
  label: string;
  items: readonly ItemFacts[];
  dispatch: Dispatch;
}) {
  return (
    <ul aria-label={label} className="flex flex-col gap-2 pl-[25px]">
      {items.map((item) => (
        <li key={item.key} className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <Picked
            label={item.label}
            line={item.line}
            checked={item.checked}
            disabled={!item.pickable}
            onCheckedChange={(on) => {
              dispatch({ item: item.key, on });
            }}
          />
          {item.follow !== null && <FollowButton id={item.follow} size="small" />}
        </li>
      ))}
    </ul>
  );
}

/** A level's row: its whole-level Checkbox, and a separate disclosure that opens its Items. */
function LevelRow({
  level,
  type,
  dispatch,
}: {
  level: LevelFacts;
  type: WorksContentType;
  dispatch: Dispatch;
}) {
  const [open, setOpen] = useState(false);
  const label = `${type.item.many} of ${inSentence(level.label, type)}`;
  return (
    <li className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <Picked
          label={level.label}
          line={level.line}
          checked={level.check === true}
          indeterminate={level.check === "mixed"}
          disabled={!level.pickable}
          onCheckedChange={(on) => {
            dispatch({ level: level.key, on });
          }}
        />
        <IconButton
          icon={open ? "chevron-up" : "chevron-down"}
          label={label}
          aria-expanded={open}
          className="size-11"
          onClick={() => {
            setOpen(!open);
          }}
        />
      </div>
      {open && <ItemRows label={label} items={level.items} dispatch={dispatch} />}
    </li>
  );
}

/** The levels to pick, with All and None; nothing for a type whose Works have no levels. */
export function Levels({
  levels,
  type,
  dispatch,
}: {
  levels: readonly LevelFacts[];
  type: WorksContentType;
  dispatch: Dispatch;
}) {
  const [top] = type.levels;
  if (top === undefined || levels.length === 0) {
    return null;
  }
  const all = (on: boolean) => () => {
    dispatch({ all: on });
  };
  return (
    <Tray
      title={top.many}
      action={
        <div className="flex gap-1">
          <Button look="ghost" size="small" onClick={all(true)}>
            All
          </Button>
          <Button look="ghost" size="small" onClick={all(false)}>
            None
          </Button>
        </div>
      }
    >
      <ul className="flex flex-col gap-3">
        {levels.map((level) => (
          <LevelRow key={level.key} level={level} type={type} dispatch={dispatch} />
        ))}
      </ul>
    </Tray>
  );
}
