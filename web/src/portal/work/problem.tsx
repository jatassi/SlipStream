import { type ErrorComponentProps, useRouter } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";

import { isApiError, isProblem, sentenceOf } from "../../api/errors";
import { countWords } from "../../format";
import { NotFound, RouteError } from "../../shell/errors";
import { portalNav } from "../../shell/nav";
import { Page } from "../../shell/page";
import { Button } from "../../ui/button";
import { useClockValue } from "../../ui/clock";

const Carried = z.object({ seconds: z.number() });

const seconds = { one: "second", many: "seconds" } as const;

function TryAgain({ reset }: { reset: () => void }) {
  const router = useRouter();
  return (
    <Button
      onClick={() => {
        reset();
        void router.invalidate();
      }}
    >
      Try again
    </Button>
  );
}

/** Too many searches: the seconds left count down, then Try again reads the Work again. */
function Countdown({ wait, reset }: { wait: number; reset: () => void }) {
  const [until] = useState(() => Date.now() + wait * 1000);
  const left = useClockValue("second", (now) =>
    Math.max(0, Math.ceil((until - now.getTime()) / 1000)),
  );
  return (
    <div className="flex flex-col items-start gap-3">
      <p className="text-text">
        That&apos;s more searches than a minute allows.
        {left > 0 && ` Try again in ${countWords(left, seconds)}.`}
      </p>
      {left === 0 && <TryAgain reset={reset} />}
    </div>
  );
}

const requests = portalNav.find(({ id }) => id === "requests") ?? portalNav[0];

/**
 * A Work page that couldn't be read: the portal's not-found page, or the
 * problem's sentence in place of the page body.
 */
export function WorkProblem(props: ErrorComponentProps) {
  const { error, reset } = props;
  if (isProblem(error, "not_found")) {
    return <NotFound home={requests} />;
  }
  if (!isApiError(error)) {
    return <RouteError {...props} />;
  }
  const carried = isProblem(error, "searching_too_often")
    ? Carried.safeParse(error.body)
    : undefined;
  return (
    <Page>
      {carried?.success === true ? (
        <Countdown wait={carried.data.seconds} reset={reset} />
      ) : (
        <div className="flex flex-col items-start gap-3">
          <p className="text-text">{sentenceOf(error)}</p>
          <TryAgain reset={reset} />
        </div>
      )}
    </Page>
  );
}
