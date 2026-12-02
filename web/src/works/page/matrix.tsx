import type { ReactElement, ReactNode } from "react";

import type { WorksContentType } from "../../api/gen/model";
import { countWords } from "../../format";
import { Button } from "../../ui/button";
import { Section } from "../../ui/section";
import { statusMarks } from "../../ui/state-marks";
import {
  type EpisodeRow,
  type SeasonColumn,
  type SeasonCopy,
  type SeasonMatrix,
  SeasonSection,
  type StripCell,
} from "../../ui/work";
import { CellBlock } from "./cell";
import { cellDetails } from "./cell-details";
import { EditionMenu } from "./edition-menu";
// oxlint-disable-next-line import/max-dependencies -- the matrix lays out its Editions, Targets, cells, their details and each Edition's menu
import { editionsSource } from "./editions";
import type { Matrix, MatrixRow, MatrixShown, MatrixTarget } from "./matrix-model";

const label = "Editions and Targets";

const unseenWords =
  "No release of this Edition has turned up yet. SlipStream downloads it once one does.";

/** An Edition as the kit's season row, which reads only its key and whether it counts. */
type EditionRow = EpisodeRow & { readonly row: MatrixRow };

const editionNoun = { one: "Edition", many: "Editions" };
const targetNoun = { one: "Target", many: "Targets" };

const copy: SeasonCopy = {
  monitor: (season) => `Monitor ${season.label}`,
  strip: {
    range: (first, last) => `${first.code} to ${last.code}`,
    count: (cells, word) => `${countWords(cells, targetNoun)} · ${word}`,
  },
};

/** Each cell of the Editions a release has shown, Edition by Target. */
function stripOf(matrix: Matrix): StripCell[] {
  return matrix.rows.flatMap((row) =>
    row.kind === "unseen"
      ? []
      : row.cells.flatMap(({ target, cell }) =>
          cell === undefined
            ? []
            : [
                {
                  key: `${row.edition} ${target.id}`,
                  code: `${row.name} ${target.name}`,
                  status: cell.state,
                  word: statusMarks[cell.state].word,
                  monitored: true,
                },
              ],
        ),
  );
}

const rowOf = (row: MatrixRow): EditionRow => ({
  key: row.edition,
  code: row.name,
  title: row.name,
  airs: "",
  status: "met",
  word: "",
  monitored: true,
  row,
});

function column(target: MatrixTarget, at: number, shown: MatrixShown): SeasonColumn<EditionRow> {
  const viewOf = ({ row }: EditionRow) => (row.kind === "edition" ? row.cells[at] : undefined);
  return {
    id: target.id,
    header: (
      <>
        <span className="text-text">{target.name}</span> {target.sourcing}
      </>
    ),
    cell: (edition) => {
      const view = viewOf(edition);
      return view === undefined ? null : (
        <CellBlock view={view} row={edition.row.name} shown={shown} />
      );
    },
    detail: (edition) => {
      const view = viewOf(edition);
      return view === undefined ? null : cellDetails(view, shown);
    },
  };
}

function editionActions(shown: MatrixShown) {
  return function EditionActions(edition: EditionRow) {
    return <EditionMenu row={edition.row} shown={shown} />;
  };
}

function matrixOf(
  [first, ...rest]: readonly [MatrixTarget, ...MatrixTarget[]],
  shown: MatrixShown,
): SeasonMatrix<EditionRow> {
  return {
    episode: "Edition",
    columns: [column(first, 0, shown), ...rest.map((target, at) => column(target, at + 1, shown))],
    span: ({ row }) => (row.kind === "unseen" ? unseenWords : null),
    lead: ({ row }) => (
      <span className="flex min-w-0 flex-col">
        <span className="font-title text-text">{row.name}</span>
        <span className="text-small text-muted">{editionsSource(shown.wants)}</span>
      </span>
    ),
  };
}

/**
 * A one-Item Work's Edition by Target matrix, as the kit's season of rows: a
 * table in the desktop shell and one card per Edition on phone, a row per
 * wanted Edition with its source and menu, and a sentence across a listed
 * Edition no release has shown yet.
 */
export function MatrixSection({
  type,
  matrix,
  shown,
  wantAnother,
}: {
  type: WorksContentType;
  matrix: Matrix;
  shown: MatrixShown;
  wantAnother: (trigger: ReactElement) => ReactNode;
}) {
  const [first, ...rest] = matrix.targets;
  const add = (
    <div className="mt-3">{wantAnother(<Button size="small">Add an Edition</Button>)}</div>
  );
  if (first === undefined) {
    return (
      <Section title={label}>
        <p className="text-muted">
          This {type.work.one.toLowerCase()}&apos;s Profile has no Targets, so SlipStream won&apos;t
          download anything for it.
        </p>
        {add}
      </Section>
    );
  }
  const cells = stripOf(matrix);
  const met = cells.filter(({ status }) => status === "met").length;
  return (
    <div className="mb-7">
      <SeasonSection
        view={{
          number: 0,
          label,
          count: countWords(matrix.rows.length, editionNoun),
          tally: `${met} of ${cells.length} met`,
          monitored: true,
          cells,
          rows: matrix.rows.map((row) => rowOf(row)),
        }}
        copy={copy}
        defaultOpen
        matrix={matrixOf([first, ...rest], shown)}
        rowActions={editionActions(shown)}
      />
      {add}
    </div>
  );
}
