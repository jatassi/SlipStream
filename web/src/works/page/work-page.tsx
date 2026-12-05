import type { WorksContentType, WorksWorkView } from "../../api/gen/model";
import { useImpactSheet } from "../../targets/impact-sheet";
import { GoneUpstream } from "./gone-upstream";
import { Hero } from "./hero";
import { heroView } from "./hero-view";
import { useWorkReads } from "./reads";
import { SearchLine } from "./search-line";
import { searchedOf } from "./searched";
import { WorkSections } from "./sections";
import { useWorkActions } from "./work-actions";

/** One Work on one scroll: the hero, whose poster claims the field, then its sections. */
export function WorkPage({
  type,
  work,
  onDeleting,
}: {
  type: WorksContentType;
  work: WorksWorkView;
  onDeleting: () => void;
}) {
  const reads = useWorkReads(work);
  const impact = useImpactSheet();
  const actions = useWorkActions({
    type,
    work,
    reads,
    save: impact.save,
    onDeleting,
  });
  const view = heroView(type, work, reads.cells.summary, reads.cells.summary.status === "failed");
  return (
    <>
      <Hero
        type={type}
        work={work}
        view={view}
        warning={
          work.goneUpstreamAt !== null && <GoneUpstream type={type} onDelete={actions.openDelete} />
        }
        searchLine={
          <SearchLine state={reads.searching} workId={work.id} many={type.items === "many"} />
        }
        actions={{
          ...actions.hero,
          searched: searchedOf(type, work.label),
          searchable: reads.cells.cells.some(({ wanted }) => wanted),
        }}
      />
      <WorkSections
        type={type}
        work={work}
        reads={reads}
        save={impact.save}
        wantAnother={actions.wantAnother}
      />
      {actions.dialogs}
      {impact.sheet}
    </>
  );
}
