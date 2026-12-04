import type { FormatsCustomFormat, FormatsSchema, TrashMark } from "../api/gen/model";
import { useTrackedActions } from "../trash/actions";
import { useMarks } from "../trash/marks";
import { type Column, Table } from "../ui/table";
import { matchSentence } from "./condition-words";
import { conditionsOf, kindsIn } from "./draft";
import { FormatMenu } from "./format-actions";
import { NameCell } from "./name-cell";
import { appBeside } from "./paste-words";

const scoredByOf = (format: FormatsCustomFormat): string =>
  format.scoredBy.length === 0 ? "None" : format.scoredBy.map((target) => target.name).join(", ");

type Marked = {
  readonly app: (format: FormatsCustomFormat) => string | undefined;
  readonly mark: (format: FormatsCustomFormat) => TrashMark | undefined;
  readonly own: (mark: TrashMark) => void;
};

function columnsOf(
  schema: FormatsSchema,
  { app, mark, own }: Marked,
): readonly [Column<FormatsCustomFormat>, ...Column<FormatsCustomFormat>[]] {
  return [
    {
      id: "name",
      header: "Name",
      cell: (format) => <NameCell format={format} app={app(format)} mark={mark(format)} />,
    },
    {
      id: "matches",
      header: "Matches",
      cell: (format) => (
        <span className="line-clamp-2 text-muted">
          {matchSentence(conditionsOf(format, kindsIn(schema, format.dialect)))}
        </span>
      ),
    },
    { id: "scored", header: "Scored by", cell: scoredByOf },
    {
      id: "actions",
      header: "Actions",
      align: "end",
      cell: (format) => <FormatMenu format={format} mark={mark(format)} onOwn={own} />,
    },
  ];
}

/** Every Custom Format, with its app beside a name both apps have and its TRaSH Guides marks. */
export function FormatsList({
  formats,
  schema,
}: {
  formats: readonly FormatsCustomFormat[];
  schema: FormatsSchema;
}) {
  const marks = useMarks();
  const { own, dialogs } = useTrackedActions();
  const marked: Marked = {
    app: appBeside(formats),
    mark: (format) => marks.find((one) => one.formatId === format.id),
    own,
  };
  return (
    <>
      <Table
        label="Custom Formats"
        columns={columnsOf(schema, marked)}
        rows={formats}
        rowKey={(format) => format.id}
        lines={2}
        stackBelow={560}
        tone={(format) => (format.slowReleases > 0 ? "warn" : undefined)}
      />
      {dialogs}
    </>
  );
}
