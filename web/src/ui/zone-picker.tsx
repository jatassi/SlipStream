import { type KeyboardEvent, useId, useState } from "react";

import { Button } from "./button";
import { Empty } from "./empty";
import { Icon } from "./icon";
import { type Move, moveIndex } from "./move-index";
import { Popover } from "./popover";
import { type ControlProps, type Kind, defaultHint } from "./setting-kind";
import { Sheet } from "./sheet";
import { useShell } from "./shell-context";
import { VirtualListbox, optionId } from "./virtual-listbox";

const keys: Readonly<Record<string, Move>> = {
  ArrowDown: "next",
  ArrowUp: "prev",
  Home: "first",
  End: "last",
  PageDown: "pageDown",
  PageUp: "pageUp",
};

const page = 8;

const zones: readonly string[] = Intl.supportedValuesOf("timeZone");

/** The words for "", the Controller's own clock, whose zone is clock. */
export const clockWords = (clock: string) => `Use this Controller's clock (${clock})`;

const zoneWords = (clock: string, zone: string) =>
  zone === "" ? clockWords(clock) : zone.replaceAll("_", " ");

/** The rows a query shows: the clock first, then every zone whose name holds it. */
function rowsFor(query: string): readonly string[] {
  const words = query.trim().toLowerCase().replaceAll(" ", "_");
  return ["", ...zones.filter((zone) => zone.toLowerCase().includes(words))];
}

function Search({
  label,
  listId,
  active,
  query,
  onQuery,
  onKeyDown,
}: {
  label: string;
  listId: string;
  active: number;
  query: string;
  onQuery: (query: string) => void;
  onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => void;
}) {
  return (
    <div className="relative flex items-center">
      <Icon icon="search" className="pointer-events-none absolute left-3 text-muted" />
      <input
        type="search"
        role="combobox"
        aria-label={label}
        aria-autocomplete="list"
        aria-expanded
        aria-controls={listId}
        aria-activedescendant={active >= 0 ? optionId(listId, active) : undefined}
        placeholder="Search by city or region"
        autoComplete="off"
        spellCheck={false}
        value={query}
        onChange={(event) => {
          onQuery(event.target.value);
        }}
        onKeyDown={onKeyDown}
        className="h-(--control-height) w-full min-w-0 rounded-pill bg-btn2 pr-3.5 pl-9 text-body text-text ring-1 ring-line ring-inset placeholder:text-muted"
      />
    </div>
  );
}

/** The search's keys: arrows move through the rows, Enter picks the active one. */
function usePicking(rows: readonly string[], value: string, onPick: (zone: string) => void) {
  const [active, setActive] = useState(() => rows.indexOf(value));
  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    const move = keys[event.key];
    if (move !== undefined) {
      event.preventDefault();
      setActive((from) => moveIndex(from, move, rows.length, page));
      return;
    }
    const zone = rows[active];
    if (event.key === "Enter" && zone !== undefined) {
      event.preventDefault();
      onPick(zone);
    }
  };
  return { active, setActive, onKeyDown };
}

function Rows({
  listId,
  label,
  clock,
  rows,
  active,
  query,
  onPick,
}: {
  listId: string;
  label: string;
  clock: string;
  rows: readonly string[];
  active: number;
  query: string;
  onPick: (zone: string) => void;
}) {
  return (
    <div className="flex h-[min(50vh,360px)] flex-col overflow-hidden rounded-card bg-lift-content">
      {rows.length === 1 && <Empty look="row">{`No time zone matches ${query.trim()}.`}</Empty>}
      <VirtualListbox
        id={listId}
        label={label}
        rows={rows}
        rowKey={(zone) => zone}
        estimate={36}
        active={active}
        onChoose={(index) => {
          const zone = rows[index];
          if (zone !== undefined) {
            onPick(zone);
          }
        }}
        renderRow={(zone, isActive) => (
          <span
            className={`flex min-h-9 items-center px-3 text-body ${isActive ? "bg-hover" : ""}`}
          >
            {zoneWords(clock, zone)}
          </span>
        )}
      />
    </div>
  );
}

/** The search and the zones under it. Focus stays in the search. */
function Picking({
  label,
  clock,
  value,
  onPick,
}: {
  label: string;
  clock: string;
  value: string;
  onPick: (zone: string) => void;
}) {
  const listId = useId();
  const [query, setQuery] = useState("");
  const rows = rowsFor(query);
  const { active, setActive, onKeyDown } = usePicking(rows, value, onPick);
  return (
    <div className="flex flex-col gap-3">
      <Search
        label={`Search the time zones for ${label}`}
        listId={listId}
        active={active}
        query={query}
        onQuery={(next) => {
          setQuery(next);
          setActive(-1);
        }}
        onKeyDown={onKeyDown}
      />
      <Rows
        listId={listId}
        label={label}
        clock={clock}
        rows={rows}
        active={active}
        query={query}
        onPick={onPick}
      />
    </div>
  );
}

/**
 * A time zone by its name, or "" for the Controller's own clock, which the
 * first row offers. It opens a search over every zone the browser knows, in
 * a popover on desktop and a sheet on a phone.
 */
export function ZonePicker({
  label,
  clock,
  value,
  disabled,
  onChange,
}: {
  label: string;
  /** The abbreviation of the Controller's clock's zone, such as UTC. */
  clock: string;
  value: string;
  disabled: boolean;
  onChange: (zone: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const pick = (zone: string) => {
    setOpen(false);
    onChange(zone);
  };
  const trigger = (
    <Button disabled={disabled} aria-label={`${label}: ${zoneWords(clock, value)}`}>
      {zoneWords(clock, value)}
    </Button>
  );
  const picking = <Picking label={label} clock={clock} value={value} onPick={pick} />;
  return useShell() === "phone" ? (
    <Sheet fill trigger={trigger} title={label} open={open} onOpenChange={setOpen}>
      {picking}
    </Sheet>
  ) : (
    <Popover trigger={trigger} label={label} open={open} onOpenChange={setOpen}>
      {picking}
    </Popover>
  );
}

function ZoneControl({ field, busy, disabled, submit }: ControlProps<"zone">) {
  return (
    <ZonePicker
      label={field.label}
      clock={field.clock}
      value={field.value}
      disabled={disabled || busy}
      onChange={(zone) => {
        if (zone !== field.value) {
          submit({ value: zone });
        }
      }}
    />
  );
}

export const zoneKind: Kind<"zone"> = {
  words: (field) => zoneWords(field.clock, field.value),
  hints: (field) => [defaultHint(field, zoneWords(field.clock, field.default))],
  Control: ZoneControl,
};
