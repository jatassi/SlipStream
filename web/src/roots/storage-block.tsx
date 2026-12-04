import type {
  DownloadclientsClientCard,
  DownloadclientsDownloadsVolume,
  HealthVolume,
  NodesNode,
  RootsNodeVolumes,
  RootsRoot,
  RootsRootVolume,
} from "../api/gen/model";
import { useListDownloadClientsSuspense } from "../api/gen/query/downloadclients/downloadclients";
import { useListHealthVolumesSuspense } from "../api/gen/query/health/health";
import { NodeDot } from "../nodes/state-mark";
import { Empty } from "../ui/empty";
import { Tray } from "../ui/tray";
import { NotReporting } from "./not-reporting";
import { VolumeRow } from "./volume-row";

const healthOf = (
  levelled: readonly HealthVolume[],
  nodeId: string,
  { mount }: Pick<RootsRootVolume, "mount">,
) => levelled.find((volume) => volume.nodeId === nodeId && volume.mount === mount);

/** The Health figures of the volume root sits on, undefined while no Node reports it. */
export function healthOfRoot(
  root: RootsRoot,
  volumes: readonly RootsNodeVolumes[],
  levelled: readonly HealthVolume[],
): HealthVolume | undefined {
  const volume = volumes
    .find(({ nodeId }) => nodeId === root.nodeId)
    ?.volumes.find(({ id }) => id === root.volumeId);
  return volume === undefined ? undefined : healthOf(levelled, root.nodeId, volume);
}

type Group = {
  readonly nodeId: string;
  readonly live: boolean;
  readonly volumes: readonly RootsRootVolume[];
  /** The mount of the Node's downloads folder volume, when the Node downloads. */
  readonly downloads: string | undefined;
};

/** A downloads volume as a volume row draws one: it holds no root. */
const downloadsVolume = ({
  mount,
  name,
  total,
  free,
  sampledAt,
}: DownloadclientsDownloadsVolume) => ({
  id: `downloads:${mount}`,
  kind: "local" as const,
  rootIds: [],
  mount,
  name,
  total,
  free,
  sampledAt,
});

/** Each Node's volumes that hold a root, then its downloads volume when no root shares it, in Node order. */
function groupsOf(
  volumes: readonly RootsNodeVolumes[],
  cards: readonly DownloadclientsClientCard[],
): Group[] {
  const groups: Group[] = volumes.map((group) => ({ ...group, downloads: undefined }));
  for (const card of cards) {
    const held = card.downloads;
    if (held === undefined) {
      continue;
    }
    const at = groups.findIndex(({ nodeId }) => nodeId === card.nodeId);
    const group = groups[at] ?? {
      nodeId: card.nodeId,
      live: card.inStep,
      volumes: [],
      downloads: undefined,
    };
    const shared = group.volumes.some(({ mount }) => mount === held.mount);
    const next = {
      ...group,
      downloads: held.mount,
      volumes: shared ? group.volumes : [...group.volumes, downloadsVolume(held)],
    };
    if (at === -1) {
      groups.push(next);
    } else {
      groups[at] = next;
    }
  }
  return groups;
}

function NodeGroup({
  group,
  node,
  levelled,
  roots,
}: {
  group: Group;
  node: NodesNode | undefined;
  levelled: readonly HealthVolume[];
  roots: readonly RootsRoot[];
}) {
  return (
    <div className="flex flex-col gap-2">
      <h3 className="flex items-center gap-2 font-title text-muted">
        {node !== undefined && <NodeDot node={node} />}
        {node?.name ?? "A removed Node"}
      </h3>
      <ul
        aria-label={`Volumes on ${node?.name ?? "a removed Node"}`}
        className="rounded-card bg-lift-content"
      >
        {group.volumes.map((volume) => (
          <VolumeRow
            key={volume.id}
            volume={volume}
            health={healthOf(levelled, group.nodeId, volume)}
            live={group.live}
            roots={roots}
            downloads={volume.mount === group.downloads}
          />
        ))}
      </ul>
    </div>
  );
}

/**
 * Each volume that holds a root or a Node's downloads folder, grouped by
 * its Node: how full it is, its Health level and what it holds, then the
 * volumes whose own levels no Node reports.
 */
export function StorageBlock({
  volumes,
  roots,
  nodes,
}: {
  volumes: readonly RootsNodeVolumes[];
  roots: readonly RootsRoot[];
  nodes: readonly NodesNode[];
}) {
  const levelled = useListHealthVolumesSuspense().data;
  const groups = groupsOf(volumes, useListDownloadClientsSuspense().data.cards);
  return (
    <Tray title="Storage">
      <div className="flex flex-col gap-4">
        {groups.length === 0 ? (
          <Empty look="sheet">No Storage Node has reported a volume yet.</Empty>
        ) : (
          <div className="flex flex-col gap-4">
            {groups.map((group) => (
              <NodeGroup
                key={group.nodeId}
                group={group}
                node={nodes.find((candidate) => candidate.id === group.nodeId)}
                levelled={levelled.volumes}
                roots={roots}
              />
            ))}
          </div>
        )}
        <NotReporting volumes={levelled.notReporting} />
      </div>
    </Tray>
  );
}
