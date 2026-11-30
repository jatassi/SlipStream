import type { UpdatesLead } from "../../api/gen/model";
import { bytes, countWords } from "../../format";
import type { Clock } from "../../ui/clock";
import { isToday, whenWords } from "../../ui/time-words";

const hourSeconds = 3600;
const daySeconds = 24 * hourSeconds;

const hours = { one: "hour", many: "hours" };
const days = { one: "day", many: "days" };
const otherNodes = { one: "other Node is", many: "other Nodes are" };

function waitWords(seconds: number): string {
  return seconds >= 2 * daySeconds && seconds % daySeconds === 0
    ? countWords(seconds / daySeconds, days)
    : countWords(Math.round(seconds / hourSeconds), hours);
}

function onEveryNode(version: string, nodes: number): string {
  return nodes === 1 ? `SlipStream is on ${version}.` : `${version} is on all ${nodes} Nodes.`;
}

/** The sentence Settings > Updates leads with, worded from the state GET /updates chose. */
export function leadWords(lead: UpdatesLead, clock: Clock): string {
  switch (lead.state) {
    case "development":
      return "This is a development build. It doesn't update itself.";
    case "updating":
      return lead.others === 0
        ? `SlipStream is updating ${lead.node} to ${lead.to}.`
        : `SlipStream is updating ${lead.node} to ${lead.to}. ${countWords(lead.others, otherNodes)} on ${lead.to}.`;
    case "rollingBack":
      return `SlipStream is rolling back to ${lead.to}. Reconciling finishes once every Node is on ${lead.to}.`;
    case "rolledBackAuto":
      return `${lead.failed} didn't pass its start-up check, and SlipStream went back to ${lead.back}. Nothing in your library changed. SlipStream won't install ${lead.failed} automatically.`;
    case "needsAdmin":
      return `${lead.node} needs a manual update to ${lead.version}. Pull ${lead.pull} on it and recreate the container.`;
    case "dockerController":
      return `${lead.version} is available. Pull ${lead.pull} and recreate the container.`;
    case "spaceShort":
      return `${lead.version} needs ${bytes(lead.bytes)} more space on the Controller. SlipStream tries again ${whenWords(lead.next, "at", clock)}.`;
    case "heldByReconciling":
      return `${lead.version} installs once Reconciling finishes.`;
    case "heldByConversion":
      return `${lead.version} waits for a Conversion on ${lead.node} to finish. SlipStream tries again ${whenWords(lead.next, "at", clock)}.`;
    case "heldByWait":
      return `${lead.version} is available. It installs ${whenWords(lead.installsAt, "at", clock)}, ${waitWords(lead.waitSeconds)} after it was published.`;
    case "dueTonight":
      return `${lead.version} is available. It installs ${whenWords(lead.at, "at", clock)}.`;
    case "skipped":
      return `${lead.version} is available. SlipStream won't install it automatically. Install it when you're ready.`;
    case "onlyTellMe":
      return `${lead.version} is available. Install it when you're ready.`;
    case "updatedToday": {
      const at = `${isToday(lead.at, clock) ? "today " : ""}${whenWords(lead.at, "at", clock)}`;
      return lead.back === null
        ? `SlipStream updated to ${lead.to} ${at}.`
        : `SlipStream updated to ${lead.to} ${at}. If something's wrong, roll back to ${lead.back}.`;
    }
    case "checkFailing":
      return `SlipStream hasn't been able to check for updates ${whenWords(lead.since, "sinceDay", clock)}. ${onEveryNode(lead.version, lead.nodes)}`;
    case "upToDate":
      return lead.nodes === 1
        ? `SlipStream is on ${lead.version} and up to date.`
        : `${onEveryNode(lead.version, lead.nodes)} SlipStream is up to date.`;
    default:
      return lead satisfies never;
  }
}

export function Lead({ lead, clock }: { lead: UpdatesLead; clock: Clock }) {
  return <p className="text-pretty text-ink-1">{leadWords(lead, clock)}</p>;
}
