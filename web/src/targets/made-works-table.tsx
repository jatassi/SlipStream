import { type ReactNode, useState } from "react";

import type { TargetsAdjustWork, TargetsMadeRow } from "../api/gen/model";
import { bytes, spanWords } from "../format";
import { Checkbox } from "../ui/checkbox";
import { useNow } from "../ui/clock";
import { PlainTime } from "../ui/relative-time";
import { SearchField } from "../ui/search-field";
import { Select } from "../ui/select";
import { Switch } from "../ui/switch";
import { type Column, Table } from "../ui/table";

/** A Work a save would make files for, or one whose downloaded files it would adjust. */
type Pickable = TargetsMadeRow | TargetsAdjustWork;

const isMade = (row: Pickable): row is TargetsMadeRow => "addedAt" in row;

const addedOf = (row: Pickable) => (isMade(row) ? row.addedAt : "");

type Sort = "title" | "added" | "seconds" | "bytes";

const madeSorts: readonly { value: Sort; label: string }[] = [
  { value: "title", label: "Title" },
  { value: "added", label: "Recently added" },
  { value: "seconds", label: "Longest to make" },
  { value: "bytes", label: "Largest" },
];

const adjustSorts: readonly { value: Sort; label: string }[] = [
  { value: "title", label: "Title" },
  { value: "seconds", label: "Longest to adjust" },
  { value: "bytes", label: "Largest" },
];

const order: Readonly<Record<Sort, (a: Pickable, b: Pickable) => number>> = {
  title: (a, b) => a.title.localeCompare(b.title),
  added: (a, b) => addedOf(b).localeCompare(addedOf(a)),
  seconds: (a, b) => b.seconds - a.seconds,
  bytes: (a, b) => b.bytes - a.bytes,
};

const recentDays = 30;
const dayMs = 86_400_000;

const grouped = new Intl.NumberFormat("en");

/** The picked Works' totals, such as "3 Works picked, about 2 h 10 min and 4.2 GB." */
export function pickedWords(rows: readonly Pickable[], picked: ReadonlySet<string>): string {
  const chosen = rows.filter((row) => picked.has(row.workId));
  if (chosen.length === 0) {
    return "No Works picked.";
  }
  const seconds = chosen.reduce((sum, row) => sum + row.seconds, 0);
  const size = chosen.reduce((sum, row) => sum + row.bytes, 0);
  const works = chosen.length === 1 ? "1 Work" : `${grouped.format(chosen.length)} Works`;
  return `${works} picked, about ${spanWords(seconds)} and ${bytes(size)}.`;
}

type Pick = (ids: readonly string[], on: boolean) => void;

const pickerOf =
  (picked: ReadonlySet<string>, onPicked: (picked: ReadonlySet<string>) => void): Pick =>
  (ids, on) => {
    const next = new Set(picked);
    for (const id of ids) {
      if (on) {
        next.add(id);
      } else {
        next.delete(id);
      }
    }
    onPicked(next);
  };

function columnsOf<R extends Pickable>(
  picked: ReadonlySet<string>,
  pick: Pick,
  changes: ((row: R) => ReactNode) | undefined,
): readonly [Column<R>, ...Column<R>[]] {
  return [
    {
      id: "work",
      header: "Work",
      cell: (row) => (
        <Checkbox
          label={row.title}
          checked={picked.has(row.workId)}
          onCheckedChange={(on) => {
            pick([row.workId], on);
          }}
        />
      ),
    },
    ...(changes === undefined
      ? [
          {
            id: "added",
            header: "Added",
            cell: (row: R) => <PlainTime at={addedOf(row)} form="age" />,
          },
        ]
      : [{ id: "changes", header: "Changes", cell: changes }]),
    { id: "time", header: "Time", align: "end", cell: (row) => spanWords(row.seconds) },
    { id: "size", header: "Size", align: "end", cell: (row) => bytes(row.bytes) },
  ];
}

type View = {
  readonly query: string;
  readonly sort: Sort;
  readonly recent: boolean;
  readonly requested: boolean;
};

function Controls({
  view,
  made,
  onView,
}: {
  view: View;
  made: boolean;
  onView: (view: View) => void;
}) {
  return (
    <div className="flex flex-wrap items-end gap-3">
      <SearchField
        label="Search Works"
        placeholder="Search by title"
        value={view.query}
        onValueChange={(query) => {
          onView({ ...view, query });
        }}
      />
      <div className="w-48">
        <Select
          label="Sort by"
          options={made ? madeSorts : adjustSorts}
          value={view.sort}
          onValueChange={(sort) => {
            onView({ ...view, sort });
          }}
        />
      </div>
      {made && (
        <>
          <Switch
            label={`Added in the last ${String(recentDays)} days`}
            checked={view.recent}
            onCheckedChange={(recent) => {
              onView({ ...view, recent });
            }}
          />
          <Switch
            label="Requested by Members"
            checked={view.requested}
            onCheckedChange={(requested) => {
              onView({ ...view, requested });
            }}
          />
        </>
      )}
    </div>
  );
}

function PickShown({
  shown,
  picked,
  pick,
}: {
  shown: readonly Pickable[];
  picked: ReadonlySet<string>;
  pick: Pick;
}) {
  const count = shown.filter((row) => picked.has(row.workId)).length;
  return (
    <Checkbox
      label="Pick every Work shown"
      checked={shown.length > 0 && count === shown.length}
      indeterminate={count > 0 && count < shown.length}
      onCheckedChange={(on) => {
        pick(
          shown.map((row) => row.workId),
          on,
        );
      }}
    />
  );
}

/**
 * The Works a save would make or adjust files for, to pick from: searchable,
 * sortable, with the picked Works' totals. Works it makes files for narrow to
 * recently added or requested Works on request; Works it adjusts say what
 * `changes` in each.
 */
export function MadeWorksTable<R extends Pickable>({
  label,
  rows,
  picked,
  onPicked,
  changes,
}: {
  label: string;
  rows: readonly R[];
  picked: ReadonlySet<string>;
  onPicked: (picked: ReadonlySet<string>) => void;
  changes?: (row: R) => ReactNode;
}) {
  const since = useNow().getTime() - recentDays * dayMs;
  const [view, setView] = useState<View>({
    query: "",
    sort: "title",
    recent: false,
    requested: false,
  });
  const shown = rows
    .filter((row) => row.title.toLowerCase().includes(view.query.trim().toLowerCase()))
    .filter((row) => !view.recent || Date.parse(addedOf(row)) >= since)
    .filter((row) => !view.requested || (isMade(row) && row.requested))
    .toSorted(order[view.sort]);
  const pick = pickerOf(picked, onPicked);
  return (
    <div className="flex flex-col gap-3">
      <Controls view={view} made={changes === undefined} onView={setView} />
      <PickShown shown={shown} picked={picked} pick={pick} />
      <Table
        label={label}
        columns={columnsOf(picked, pick, changes)}
        rows={shown}
        rowKey={(row) => row.workId}
        stackBelow={520}
      />
      <output className="text-text">{pickedWords(rows, picked)}</output>
    </div>
  );
}
