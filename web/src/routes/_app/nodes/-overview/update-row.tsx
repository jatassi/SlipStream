import { useQuery } from "@tanstack/react-query";

import type { NodesNode, UpdatesFailureWord, UpdatesNodeRow } from "../../../../api/gen/model";
import { getGetUpdatesQueryKey, getUpdates } from "../../../../api/gen/query/updates/updates";
import { Data } from "../../../../ui/data";
import { Fact, Facts } from "../../../../ui/facts";
import { Section } from "../../../../ui/section";

const listed = new Intl.ListFormat("en", { type: "conjunction" });

const failureWords: { readonly [F in UpdatesFailureWord]: (version: string) => string } = {
  noSpace: () => "Couldn't update. Its disk is full.",
  downloadFailed: (version) => `Couldn't update. The download of ${version} stopped.`,
  verifyFailed: (version) =>
    `Couldn't update. The files for ${version} didn't match their signature.`,
  swapFailed: () => "Couldn't update. SlipStream couldn't replace its files.",
  trialFailed: (version) => `Couldn't update. ${version} didn't pass its start-up check.`,
};

/** Where a Node's update stands, as its row on Settings > Updates and its Overview say it. */
export function nodeRowWords(row: UpdatesNodeRow): string {
  switch (row.state) {
    case "upToDate":
      return "Up to date";
    case "available":
      return `Update available: ${row.version}`;
    case "downloading":
      return row.forNode
        ? `Downloading ${row.version} for this Node`
        : `Downloading ${row.version}, ${String(row.percent)}%`;
    case "finishingJobs":
      return row.jobs.length === 0
        ? "Finishing jobs"
        : `Finishing jobs: ${listed.format(row.jobs.map(({ label }) => label))}`;
    case "restarting":
      return "Restarting";
    case "startupCheck":
      return "Running its start-up check";
    case "failed":
      return failureWords[row.failure](row.version);
    case "manual":
      return `Needs a manual update. Pull ${row.pull} and recreate the container.`;
    case "offline":
      return "Offline. It updates when it's back.";
    case "development":
      return "Development build";
    default:
      return row satisfies never;
  }
}

/** The Node's version and where its update stands, which the Controller knows even while the Node is away. */
export function UpdateRow({ node }: { node: NodesNode }) {
  const mine = useQuery({
    queryKey: getGetUpdatesQueryKey(),
    queryFn: ({ signal }) => getUpdates({ signal }),
  }).data?.nodes.find(({ id }) => id === node.id);
  if (mine === undefined) {
    return null;
  }
  const development = mine.row.state === "development";
  return (
    <Section title="Version">
      <Facts look="sheet">
        {(development || mine.version !== null) && (
          <Fact label="Version">
            {development ? "Development build" : <Data>{mine.version}</Data>}
          </Fact>
        )}
        {!development && <Fact label="Update">{nodeRowWords(mine.row)}</Fact>}
      </Facts>
    </Section>
  );
}
