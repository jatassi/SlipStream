import type { FilesState } from "../api/gen/model";
import { statusMarks } from "./state-marks";

/** A cell's state as a 16px mark. Quiet dims it, for an Item nobody monitors. */
export function StateSquare({ state, quiet = false }: { state: FilesState; quiet?: boolean }) {
  return (
    <span
      className={`relative block size-4 shrink-0 rounded-[4px] ${statusMarks[state].square} ${quiet ? "opacity-55" : ""}`}
    />
  );
}
