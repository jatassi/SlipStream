import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { HandoverProgress } from "../handover/progress";
import { aboutWords } from "../handover/words";
import { safeRedirect } from "../session/safe-redirect";
import { statusQuery } from "../session/session";
import { EntryPage } from "../shell/entry-page";
import { Button } from "../ui/button";
import { useNow } from "../ui/clock";

export type Viewer = "admin" | "member" | "signed-out";

const pollMs = 3000;

function backWords(until: string, now: Date): string {
  const seconds = (Date.parse(until) - now.getTime()) / 1000;
  if (seconds <= 0) {
    return "SlipStream is restarting on another machine. This page reloads when it's back.";
  }
  return `SlipStream is restarting on another machine. This page reloads when it's back, in ${aboutWords(seconds)}.`;
}

// The change is over once the Node answers from a later process with no
// Controller change running, and the tab goes back to the page it was on.
function useReturnOnceBack(from: string) {
  const { data } = useSuspenseQuery({ ...statusQuery, refetchInterval: pollMs, retry: false });
  const [seen] = useState(data.startedAt);
  const navigate = useNavigate();
  const back = data.handover === undefined && Date.parse(data.startedAt) > Date.parse(seen);
  useEffect(() => {
    if (back) {
      void navigate({ href: safeRedirect(from), replace: true });
    }
  }, [back, from, navigate]);
  return data.handover;
}

export function MovingPage({ viewer, from }: { viewer: Viewer; from: string }) {
  const handover = useReturnOnceBack(from);
  const now = useNow();
  if (handover === undefined) {
    return <EntryPage title="SlipStream is restarting" />;
  }
  // A Serving Worker reaches only its Controller, which admits nobody else during the change.
  if (viewer === "admin" && handover.side !== "serving") {
    return (
      <EntryPage title="SlipStream is restarting">
        <HandoverProgress />
      </EntryPage>
    );
  }
  const signsIn = viewer === "signed-out" && handover.side !== "serving";
  return (
    <EntryPage title="SlipStream is restarting">
      <p className="text-text">{backWords(handover.until, now)}</p>
      {signsIn ? (
        <div>
          <Button
            nativeButton={false}
            render={
              <Link
                to="/sign-in"
                search={{ redirect: `/moving?from=${encodeURIComponent(from)}` }}
              />
            }
          >
            Sign in
          </Button>
        </div>
      ) : null}
    </EntryPage>
  );
}
