import { type QueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { FirstrunStepID, FirstrunStepState } from "../../api/gen/model";
import {
  getGetMailSettingsSuspenseQueryOptions,
  useGetMailSettingsSuspense,
} from "../../api/gen/query/mail/mail";
import {
  getListContentTypesSuspenseQueryOptions,
  useListContentTypesSuspense,
} from "../../api/gen/query/works/works";
import { freshQuery } from "../../api/query-client";
import { intakeRunQuery } from "../../intake/run";
import { refusalOf } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { Chip } from "../../ui/chip";
// oxlint-disable-next-line import/max-dependencies -- the done screen reads the email settings, the brought-in run's next steps and offers an Add per Content Type
import { Section } from "../../ui/section";
import { SignalLine } from "../../ui/signal-line";
import { addLabel, enabledTypes } from "../../works/fields";
import { screens } from "./screens";
import { V1NextSteps } from "./v1-next-steps";

/** Reads what the place shows: its step's settings, or the done screen's email settings and Content Types. */
export async function loadPlace(queryClient: QueryClient, at: FirstrunStepID | "done") {
  await (at === "done"
    ? Promise.all([
        freshQuery(queryClient, getGetMailSettingsSuspenseQueryOptions()),
        freshQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
        queryClient.query(intakeRunQuery),
      ])
    : screens[at].load(queryClient));
}

const link = "text-small text-muted underline hover:text-text";

function SettingsLink({ href, onSettings }: { href: string; onSettings: (href: string) => void }) {
  return (
    <a
      href={href}
      className={link}
      onClick={(event) => {
        event.preventDefault();
        onSettings(href);
      }}
    >
      Set it in Settings
    </a>
  );
}

function Row({
  step,
  onSettings,
}: {
  step: FirstrunStepState;
  onSettings: (href: string) => void;
}) {
  const screen = screens[step.id];
  return (
    <li aria-label={screen.name} className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3">
      <span className="min-w-0 flex-[1_1_12ch] text-text">{screen.name}</span>
      {step.state === "skipped" && <SettingsLink href={screen.settings} onSettings={onSettings} />}
      <Chip look={step.state === "skipped" ? "outline" : "fill"}>
        {step.state === "skipped" ? "Skipped" : "Set"}
      </Chip>
    </li>
  );
}

function EmailLine({ onSettings }: { onSettings: (href: string) => void }) {
  if (useGetMailSettingsSuspense().data.host !== "") {
    return null;
  }
  return (
    <p className="flex flex-wrap items-baseline gap-x-3">
      <span>Email isn&apos;t set up.</span>
      <SettingsLink href="/settings/email" onSettings={onSettings} />
    </p>
  );
}

function Summary({
  shown,
  onSettings,
}: {
  shown: readonly FirstrunStepState[];
  onSettings: (href: string) => void;
}) {
  return (
    <ul aria-label="First setup" className="divide-y divide-line rounded-card bg-lift-content">
      {shown.map((step) => (
        <Row key={step.id} step={step} onSettings={onSettings} />
      ))}
    </ul>
  );
}

function LeaveButton({
  look,
  href,
  leaving,
  leave,
  children,
}: {
  look?: "primary";
  href: string;
  leaving: string | undefined;
  leave: (href: string) => void;
  children: string;
}) {
  return (
    <Button
      {...(look !== undefined && { look })}
      busy={leaving === href}
      disabled={leaving !== undefined}
      onClick={() => {
        leave(href);
      }}
    >
      {children}
    </Button>
  );
}

function useLeave(finish: (href: string) => Promise<void>) {
  const [leaving, setLeaving] = useState<string>();
  const [failure, setFailure] = useState<string>();
  const leave = (href: string) => {
    setLeaving(href);
    setFailure(undefined);
    finish(href).catch((error: unknown) => {
      setFailure(refusalOf(error));
      setLeaving(undefined);
    });
  };
  return { leaving, failure, leave };
}

/** Each shown step as set or skipped. Leaving by any of its ways finishes first setup. */
export function DoneScreen({
  shown,
  back,
  finish,
}: {
  shown: readonly FirstrunStepState[];
  back: (() => void) | undefined;
  finish: (href: string) => Promise<void>;
}) {
  const types = enabledTypes(useListContentTypesSuspense().data.contentTypes);
  const run = useSuspenseQuery(intakeRunQuery).data;
  const { leaving, failure, leave } = useLeave(finish);
  return (
    <>
      <p>Each step you skipped can be set later in Settings.</p>
      <Summary shown={shown} onSettings={leave} />
      {run?.state === "brought-in" && (
        <Section title="Next steps">
          <V1NextSteps run={run} leave={leave} />
        </Section>
      )}
      <EmailLine onSettings={leave} />
      {failure !== undefined && (
        <SignalLine tone="fail" announce>
          {failure}
        </SignalLine>
      )}
      <div className="flex flex-wrap items-center justify-end gap-2">
        {back !== undefined && (
          <Button look="ghost" className="mr-auto" disabled={leaving !== undefined} onClick={back}>
            Back
          </Button>
        )}
        {types.map((type) => (
          <LeaveButton
            key={type.id}
            href={`/add?contentType=${type.id}`}
            leaving={leaving}
            leave={leave}
          >
            {addLabel(type)}
          </LeaveButton>
        ))}
        <LeaveButton look="primary" href="/" leaving={leaving} leave={leave}>
          Go to Home
        </LeaveButton>
      </div>
    </>
  );
}
