import { useQuery, useSuspenseQuery } from "@tanstack/react-query";

import type {
  RequestsMemberStatus,
  RequestsMemberWork,
  WorksContentType,
} from "../../api/gen/model";
import {
  getListMyMediaServerAccessQueryKey,
  listMyMediaServerAccess,
} from "../../api/gen/query/mediaservers/mediaservers";
import { GuidedSteps, type GuidedStep } from "../../ui/guided-steps";
import { memberStatus, useMemberContext } from "../context";

/** Whether the next Request of this type is approved as it's made: always for an Admin, else while the weekly limit has room. */
function approvedAtOnce(status: RequestsMemberStatus, contentType: string, admin: boolean) {
  if (admin) {
    return true;
  }
  const use = status.types.find((each) => each.contentType === contentType);
  if (!status.autoApprove || use === undefined) {
    return false;
  }
  return use.limit === null || use.used < use.limit;
}

/** The app the viewer watches in: the Work's own Open in, else the Member's first Media Server. */
function useApp(work: RequestsMemberWork, admin: boolean): string | null {
  const access = useQuery({
    queryKey: getListMyMediaServerAccessQueryKey(),
    queryFn: ({ signal }) => listMyMediaServerAccess({ signal }),
    enabled: !admin,
  }).data;
  return work.openIn[0]?.app ?? access?.rows[0]?.server.label ?? null;
}

const step = (label: string, detail?: string): GuidedStep =>
  detail === undefined
    ? { label }
    : { label, children: <p className="text-small text-muted">{detail}</p> };

/** The three steps of a first Request, so it teaches what happens after the button. */
export function HowItWorks({
  work,
  type,
  out,
}: {
  work: RequestsMemberWork;
  type: WorksContentType;
  /** Nothing picked is out yet. */
  out: boolean;
}) {
  const { admin } = useMemberContext();
  const status = useSuspenseQuery(memberStatus()).data;
  const app = useApp(work, admin);
  const [top] = type.levels;
  const pick = top === undefined ? undefined : `Pick the ${top.many.toLowerCase()} you want.`;
  const approve = approvedAtOnce(status, work.contentType, admin)
    ? step("It's approved right away")
    : step(
        "An Admin approves it",
        out ? "Any time before it comes out." : "You'll see when they do.",
      );
  const steps = out
    ? [
        step("You request it now", pick),
        approve,
        step(
          "SlipStream downloads it as soon as it's out",
          "You'll see it under Requests when it's ready to watch.",
        ),
      ]
    : [
        step("You request it", pick),
        approve,
        step(
          "SlipStream gets it",
          app === null ? undefined : `Then it shows up in ${app}, ready to watch.`,
        ),
      ];
  return <GuidedSteps label="How a Request works" steps={steps} />;
}
