import type {
  GrabsGrab,
  IndexersIndexer,
  IndexersQuery,
  TrackersTracker,
  NodesNode,
} from "../api/gen/model";
import { useShell } from "../ui/shell-context";
import { IndexerActions } from "./indexer-actions";
import { IndexerFacts } from "./indexer-facts";
import { RecentGrabs, RecentQueries } from "./indexer-history";
import { IndexerMachinery } from "./indexer-machinery";
import { RelayLine } from "./relay-line";
import { StatusLine } from "./status-line";
import { IndexerSwitch } from "./switches";

/** Waiting on a lapsed home Node, where Allow failover lets it search from another. */
const waitsOnLapsedHome = (indexer: IndexersIndexer) =>
  indexer.signsIn && indexer.waits?.kind === "waiting" && indexer.waits.lapsed;

function Lead({ indexer }: { indexer: IndexersIndexer }) {
  const type = useShell() === "phone" ? "text-dialog-title font-title" : "text-title font-title";
  return (
    <div className="flex flex-col gap-2">
      <div className={type}>
        <StatusLine indexer={indexer} />
      </div>
      {indexer.fix !== null && <p className="text-text">{indexer.fix}</p>}
      <RelayLine indexer={indexer} />
      {indexer.notes.map((note) => (
        <p key={note} className="text-muted">
          {note}
        </p>
      ))}
      {waitsOnLapsedHome(indexer) && (
        <div id="allow-failover" className="scroll-mt-20 self-start">
          <IndexerSwitch indexer={indexer} name="allowFailover" />
        </div>
      )}
    </div>
  );
}

/** An Indexer's page: its status and what to do first, then its facts, then what it has been doing. */
export function IndexerPage({
  indexer,
  queries,
  grabs,
  nodes,
  trackers,
}: {
  indexer: IndexersIndexer;
  queries: readonly IndexersQuery[];
  grabs: readonly GrabsGrab[];
  nodes: readonly NodesNode[];
  trackers: readonly TrackersTracker[];
}) {
  return (
    <div className="flex max-w-[860px] flex-col gap-6">
      <Lead indexer={indexer} />
      <IndexerActions indexer={indexer} nodes={nodes} />
      <IndexerFacts indexer={indexer} nodes={nodes} trackers={trackers} />
      <RecentQueries queries={queries} />
      <RecentGrabs grabs={grabs} />
      <IndexerMachinery indexer={indexer} nodes={nodes} />
    </div>
  );
}
