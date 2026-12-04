import { Link } from "@tanstack/react-router";

import type { FormatsCustomFormat, TrashMark } from "../api/gen/model";
import { TrashChips } from "../trash/marks";
import { Chip } from "../ui/chip";
import { SignalChip } from "../ui/signal-chip";

/** A Custom Format's name in the list, with its app, TRaSH Guides marks and slow-pattern warning. */
export function NameCell({
  format,
  app,
  mark,
}: {
  format: FormatsCustomFormat;
  app: string | undefined;
  mark: TrashMark | undefined;
}) {
  return (
    <span className="flex flex-wrap items-center gap-2">
      <Link
        to="/settings/custom-formats/$formatId"
        params={{ formatId: format.id }}
        className="font-strong hover:underline"
      >
        {format.name}
      </Link>
      {app !== undefined && <Chip>{app}</Chip>}
      {mark !== undefined && <TrashChips mark={mark} />}
      {format.slowReleases > 0 && <SignalChip kind="warn">Slow pattern</SignalChip>}
    </span>
  );
}
