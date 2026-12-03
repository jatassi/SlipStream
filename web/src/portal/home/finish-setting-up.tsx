import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import type { MediaserversMyAccessRow } from "../../api/gen/model";
import { Button } from "../../ui/button";
import { type GuidedStep, GuidedSteps } from "../../ui/guided-steps";
import { ProgressBar, percentOf } from "../../ui/progress";
import { Section } from "../../ui/section";
import type { RequestGate } from "../context";
import { mark, useMarks } from "./marks";

type SetupRow = {
  readonly label: string;
  readonly done: boolean;
  readonly next: ReactNode;
};

const fromHome = { fromHome: true } as const;

const welcomeStep = (step: "sign-in" | "get-app") => (
  <Link to="/welcome/$step" params={{ step }} state={fromHome} />
);

const serverRow = (row: MediaserversMyAccessRow): SetupRow => ({
  label: `${row.server.name} is shared with you`,
  done: row.state === "active",
  next: (
    <Button nativeButton={false} render={welcomeStep("sign-in")}>
      See what&apos;s next
    </Button>
  ),
});

const appRow = (app: string, haveApp: boolean, account: string): SetupRow => ({
  label: `Get the ${app} app`,
  done: haveApp,
  next: (
    <div className="flex flex-wrap gap-2">
      <Button nativeButton={false} render={welcomeStep("get-app")}>
        Get the app
      </Button>
      <Button
        look="ghost"
        onClick={() => {
          mark(account, { haveApp: true });
        }}
      >
        I have the app
      </Button>
    </div>
  ),
});

const requestRow = (requested: boolean): SetupRow => ({
  label: "Make your first Request",
  done: requested,
  next: (
    <Button nativeButton={false} render={<Link to="/portal/search" />}>
      Search
    </Button>
  ),
});

/**
 * The rows of joining: the account, each server shared, each app and a
 * first Request. Making a Request shows only while the Member may request
 * or already has.
 */
function rowsOf(
  access: readonly MediaserversMyAccessRow[],
  facts: { haveApp: boolean; requested: boolean; gate: RequestGate },
  account: string,
): SetupRow[] {
  const apps = [...new Set(access.map((row) => row.server.label))];
  return [
    { label: "Your SlipStream account", done: true, next: null },
    ...access.map((row) => serverRow(row)),
    ...apps.map((app) => appRow(app, facts.haveApp, account)),
    ...(facts.gate === "open" || facts.requested ? [requestRow(facts.requested)] : []),
  ];
}

/**
 * What is left of joining, with the Watch card's actions on the first open
 * row, until every row is done or the Member hides it in this browser.
 */
export function FinishSettingUp({
  account,
  access,
  requested,
  gate,
}: {
  account: string;
  access: readonly MediaserversMyAccessRow[];
  requested: boolean;
  gate: RequestGate;
}) {
  const marks = useMarks(account);
  const rows = rowsOf(access, { haveApp: marks.haveApp, requested, gate }, account);
  const done = rows.filter((row) => row.done).length;
  if (marks.setupHidden || done === rows.length) {
    return null;
  }
  const next = rows.findIndex((row) => !row.done);
  const steps: GuidedStep[] = rows.map((row, index) => ({
    label: row.label,
    done: row.done,
    ...(index === next && { children: row.next }),
  }));
  return (
    <Section
      title="Finish setting up"
      action={
        <Button
          look="ghost"
          size="small"
          onClick={() => {
            mark(account, { setupHidden: true });
          }}
        >
          Hide
        </Button>
      }
    >
      <div className="flex flex-col gap-5">
        <ProgressBar
          label="Finish setting up"
          value={percentOf(done, rows.length, 100)}
          motion="settled"
          reading={`${done} of ${rows.length} done`}
        />
        <GuidedSteps label="Steps to finish setting up" steps={steps} />
      </div>
    </Section>
  );
}
