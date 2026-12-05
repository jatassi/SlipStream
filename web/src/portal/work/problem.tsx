import { type ErrorComponentProps, useRouter } from "@tanstack/react-router";

import { isApiError, isProblem, sentenceOf } from "../../api/errors";
import { NotFound, RouteError } from "../../shell/errors";
import { portalNav } from "../../shell/nav";
import { Page } from "../../shell/page";
import { Button } from "../../ui/button";
import { searchLimitOf, useSecondsLeft } from "../search-limit";
import { searchLimitWords } from "../words";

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
  const left = useSecondsLeft(wait);
  return (
    <div className="flex flex-col items-start gap-3">
      <p className="text-text">{searchLimitWords(left)}</p>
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
  const wait = searchLimitOf(error);
  return (
    <Page>
      {wait === undefined ? (
        <div className="flex flex-col items-start gap-3">
          <p className="text-text">{sentenceOf(error)}</p>
          <TryAgain reset={reset} />
        </div>
      ) : (
        <Countdown wait={wait} reset={reset} />
      )}
    </Page>
  );
}
