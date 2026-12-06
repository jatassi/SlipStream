import { Link } from "@tanstack/react-router";

import type { HomeNeed, HomeRelayOutage, HomeSummary, WorksContentType } from "../api/gen/model";
import { GrabFailure, failureAnchor } from "../grabs/failure-cards";
import { type FailedGrab, isFailed, trackStage } from "../grabs/stages";
import { PendingLink } from "../imports/pending-link";
import { useSetUpRelay } from "../relay/setup/use-set-up-relay";
import { useCounts } from "../shell/counts";
import { reportsWaitingWords } from "../subtitles/report-words";
import { Icon } from "../ui/icon";
import { Callout } from "../ui/callout";
// oxlint-disable-next-line import/max-dependencies -- Needs you draws failure cards, Signal rows, waiting Callouts, a Relay Node outage, pending imports, Requests and subtitle reports
import { List, ListRow } from "../ui/list";
import { Section } from "../ui/section";
import { SignalRow } from "../ui/signal-row";
import { stageLabel } from "../ui/stage-track";
import { typeOf } from "../works/fields";
import { Waiting } from "../works/page/waiting";
import { seeAllLink } from "./jobs";
import { MoveNeeds } from "./move-need";
import {
  delayedRequestsWords,
  failedCap,
  needsAnchor,
  pendingRequestsWords,
  relayOutageWords,
} from "./words";

// As the Work page does: the first failures as cards, the rest as Signal rows.
const cardsShown = 3;

function FailedRow({ grab, work }: { grab: FailedGrab; work: string }) {
  const { cause, recovery, message } = grab.failure;
  return (
    <div id={failureAnchor(grab)} className="scroll-mt-20">
      <SignalRow
        signal="fail"
        chip={`Failed at ${stageLabel[trackStage(grab)]}`}
        subject={work}
        verdict={recovery === null ? cause : `${cause} ${recovery}`}
        at={grab.history.at(-1)?.at ?? grab.createdAt}
      >
        <p className="text-muted">{message}</p>
      </SignalRow>
    </div>
  );
}

const arrow = <Icon icon="chevron-right" />;

/** The row to the TRaSH Guides section while its changes wait for the Admin. */
function TrashLine({ trash }: { trash: HomeSummary["needsYou"]["trash"] }) {
  return trash === null ? null : (
    <List label="TRaSH Guides">
      <ListRow
        title={trash.words}
        trailing={arrow}
        render={
          <Link to="/settings/$section" params={{ section: "trash-guides" }} preload={false} />
        }
      />
    </List>
  );
}

/** The lines to the Pending and In progress views, each left out at zero. */
function RequestLines() {
  const counts = useCounts();
  const pending = counts?.pendingRequests ?? 0;
  const delayed = counts?.delayedRequests ?? 0;
  if (pending === 0 && delayed === 0) {
    return null;
  }
  return (
    <List label="Requests">
      {pending > 0 && (
        <ListRow
          title={pendingRequestsWords(pending)}
          trailing={arrow}
          render={<Link to="/requests/pending" preload={false} />}
        />
      )}
      {delayed > 0 && (
        <ListRow
          title={delayedRequestsWords(delayed)}
          trailing={arrow}
          render={<Link to="/requests/in-progress" preload={false} />}
        />
      )}
    </List>
  );
}

/** The line to the subtitle reports in Needs you: one opens its Work, more open the Library at Reported. */
function ReportsLine() {
  const reports = useCounts()?.subtitleReports;
  if (reports === undefined || reports.waiting === 0) {
    return null;
  }
  const { waiting, work } = reports;
  return (
    <List label="Subtitle reports">
      <ListRow
        title={reportsWaitingWords(waiting)}
        trailing={arrow}
        render={
          work === null ? (
            <Link to="/library" search={{ subtitles: "reported" }} preload={false} />
          ) : (
            <Link to="/works/$workId" params={{ workId: work }} preload={false} />
          )
        }
      />
    </List>
  );
}

const failedOf = (needs: readonly HomeNeed[]) =>
  needs.flatMap(({ grab, work, wait }) =>
    wait === null && isFailed(grab) ? [{ grab, work: work.label }] : [],
  );

function Failures({ needs }: { needs: readonly HomeNeed[] }) {
  const failures = failedOf(needs);
  return (
    <>
      {failures.length > 0 && (
        <div className="grid grid-cols-[repeat(auto-fit,minmax(min(360px,100%),1fr))] gap-3">
          {failures.slice(0, cardsShown).map(({ grab, work }) => (
            <GrabFailure key={grab.id} grab={grab} subject={work} work={work} form="full" />
          ))}
        </div>
      )}
      {failures.slice(cardsShown).map(({ grab, work }) => (
        <FailedRow key={grab.id} grab={grab} work={work} />
      ))}
    </>
  );
}

function RelayOutage({ relay }: { relay: HomeRelayOutage }) {
  const setUp = useSetUpRelay();
  return (
    <>
      <Callout
        tone="fail"
        chip="Relay Node offline"
        subject={relay.name}
        action={{
          label: "Replace relay",
          onClick: () => {
            setUp.start("replace");
          },
        }}
      >
        {relayOutageWords(relay)}
      </Callout>
      {setUp.dialog}
    </>
  );
}

/** What waits for the Admin on other pages: pending imports, Requests and subtitle reports. */
function useAsides(): number {
  const counts = useCounts();
  return counts === undefined
    ? 0
    : counts.pendingImports +
        counts.pendingRequests +
        counts.delayedRequests +
        counts.subtitleReports.waiting;
}

/**
 * What only the Admin can resolve: a Relay Node outage, failed Grabs, Grabs that wait on the
 * Admin in their Work page's words, Moves that failed or wait long to
 * switch, then the pending imports row, the Pending and Delayed Requests
 * lines, the subtitle reports line and the row to changes from TRaSH Guides waiting for review. It is left out while nothing needs the Admin.
 */
export function NeedsYou({
  needsYou,
  relay,
  types,
}: {
  needsYou: HomeSummary["needsYou"];
  relay: HomeSummary["relay"];
  types: WorksContentType[];
}) {
  const asides = useAsides();
  const { rows, moves, failed, waiting, trash } = needsYou;
  const outages = relay === null ? 0 : 1;
  if (rows.length + moves.length + outages + asides === 0 && trash === null) {
    return null;
  }
  const total = failed + waiting + moves.length + outages;
  const count = total + (trash === null ? 0 : 1);
  return (
    <Section id={needsAnchor} title="Needs you" {...(failed < failedCap && { count })}>
      <div className="flex flex-col gap-3">
        {relay !== null && <RelayOutage relay={relay} />}
        <Failures needs={rows} />
        {rows.map(
          ({ grab, work, wait }) =>
            wait !== null && (
              <Waiting
                key={grab.id}
                type={typeOf(types, work.contentType)}
                grab={grab}
                need={wait}
              />
            ),
        )}
        <MoveNeeds needs={moves} />
        <PendingLink preload={false} />
        <RequestLines />
        <ReportsLine />
        <TrashLine trash={trash} />
        {total > rows.length + moves.length + outages && (
          <Link to="/activity" preload={false} className={seeAllLink}>
            See all {failed >= failedCap ? `${failedCap}+` : total} in Activity
          </Link>
        )}
      </div>
    </Section>
  );
}
