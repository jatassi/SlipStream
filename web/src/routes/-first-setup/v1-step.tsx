import { useSuspenseQuery } from "@tanstack/react-query";
import { Suspense } from "react";

import type { IntakeRun } from "../../api/gen/model";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { intakeRunQuery } from "../../intake/run";
import { amount } from "../../intake/words";
import { listed } from "../../targets/words";
import { ProgressBar, percentOf } from "../../ui/progress";
import { Skeleton } from "../../ui/skeleton";
import { enabledTypes } from "../../works/fields";
// oxlint-disable-next-line import/max-dependencies -- the step picks one face per state of its run
import { StepFooter, type StepNav } from "./frame";
import type { StepBodyProps } from "./screens";
import { V1Choose } from "./v1-choose";
import { V1Preview } from "./v1-preview";
import { V1BringingIn, V1Report } from "./v1-report";

/** The lookup of every Work at its metadata source, with how far it got and which source isn't responding. */
function Fetching({ run, nav }: { run: IntakeRun; nav: StepNav }) {
  const types = enabledTypes(useListContentTypesSuspense().data.contentTypes);
  const kinds = listed(types.map((type) => type.work.many.toLowerCase()));
  const progress = run.progress ?? { done: 0, total: 0 };
  const lookup = `Looking up your ${kinds}…${progress.total === 0 ? "" : ` ${amount(progress.done)} of ${amount(progress.total)}`}`;
  return (
    <>
      <p>{lookup}</p>
      <ProgressBar
        label={lookup}
        value={progress.total === 0 ? null : percentOf(progress.done, progress.total, 0)}
        motion="live"
      />
      {run.notResponding !== undefined && (
        <p>{run.notResponding} isn&apos;t responding. SlipStream retries automatically.</p>
      )}
      <StepFooter nav={nav} primary={false} />
    </>
  );
}

function Face({ nav }: StepBodyProps) {
  const run = useSuspenseQuery(intakeRunQuery).data;
  if (run === null) {
    return <V1Choose run={run} nav={nav} />;
  }
  switch (run.state) {
    case "reading":
    case "refused":
      return <V1Choose run={run} nav={nav} />;
    case "fetching":
      return <Fetching run={run} nav={nav} />;
    case "ready":
      return <V1Preview run={run} nav={nav} />;
    case "bringing-in":
      return <V1BringingIn run={run} nav={nav} />;
    case "brought-in":
      return <V1Report run={run} nav={nav} />;
    default:
      return run.state satisfies never;
  }
}

/** One face per state of the step's run: choose, fetching, preview, bringing in and report. */
export function SlipStreamV1Step(props: StepBodyProps) {
  return (
    <Suspense fallback={<Skeleton label="Loading SlipStream v1" shape="rows" lines={2} />}>
      <Face {...props} />
    </Suspense>
  );
}
