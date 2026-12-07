import { useSuspenseQuery } from "@tanstack/react-query";

import type { IntakeRow, IntakeRun } from "../../api/gen/model";
import { useListContentTypesSuspense } from "../../api/gen/query/works/works";
import { intakeRowsQuery } from "../../intake/run";
import { capitalized, nounOf } from "../../intake/words";
import { Details } from "../../ui/details";
import { Section } from "../../ui/section";
import { Switch } from "../../ui/switch";
import { Failure, type Patch, useSaving } from "./v1-saving";

const integrationKinds = new Set(["client", "mail", "connection", "setting"]);

function IntegrationRow({ row, save }: { row: IntakeRow; save: (leave: boolean) => void }) {
  if (row.outcome === "have") {
    return (
      <li className="flex flex-wrap items-center gap-x-3 px-4 py-3">
        <span className="flex-1">{row.label}</span>
        <span className="text-small text-muted">Already in SlipStream</span>
      </li>
    );
  }
  return (
    <li className="px-4 py-3">
      <Switch
        label={row.label}
        checked={row.outcome === "bring"}
        onCheckedChange={(on) => {
          save(!on);
        }}
      />
    </li>
  );
}

/** The download client, connections, mail server and settings, each with a Bring in switch. */
export function V1Integrations({ run, patch }: { run: IntakeRun; patch: Patch }) {
  const { failure, save } = useSaving(patch);
  const bring = useSuspenseQuery(intakeRowsQuery(run.id, "bring")).data;
  const have = useSuspenseQuery(intakeRowsQuery(run.id, "have")).data;
  const left = useSuspenseQuery(intakeRowsQuery(run.id, "stay")).data.filter(
    (row) => row.reason?.code === "left",
  );
  const rows = [...bring, ...have, ...left].filter((row) => integrationKinds.has(row.kind));
  if (rows.length === 0) {
    return null;
  }
  const title = "Download client, notifications and settings";
  return (
    <Section title={title}>
      <ul aria-label={title} className="divide-y divide-line rounded-card bg-lift-content">
        {rows.map((row) => (
          <IntegrationRow
            key={`${row.kind} ${row.sourceId}`}
            row={row}
            save={(leave) =>
              void save({ leave: [{ kind: row.kind, sourceId: row.sourceId, leave }] })
            }
          />
        ))}
      </ul>
      {rows.some((row) => row.kind === "connection") && (
        <p className="text-small text-muted">
          Notification connections come over turned off. Test each in Notifications after setup.
        </p>
      )}
      <Failure failure={failure} />
    </Section>
  );
}

/** What stays behind and why, a list per kind. */
export function V1StaysBehind({ run }: { run: IntakeRun }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  const stays = useSuspenseQuery(intakeRowsQuery(run.id, "stay")).data;
  const kinds = [...new Set(stays.map((row) => row.kind))];
  return (
    <Details wide>
      <div className="flex flex-col gap-3">
        <p>
          History, downloads in progress, invitations, passwords and passkeys stay behind. A Library
          scan matches your files after you bring them in.
        </p>
        {kinds.map((kind) => {
          const heading = capitalized(nounOf(kind, types).many);
          return (
            <section key={kind} aria-label={heading} className="flex flex-col gap-1">
              <h3 className="font-title text-text">{heading}</h3>
              <ul className="flex flex-col gap-1">
                {stays
                  .filter((row) => row.kind === kind)
                  .map((row) => (
                    <li key={row.sourceId}>
                      {row.label}: {row.reason?.text}
                    </li>
                  ))}
              </ul>
            </section>
          );
        })}
      </div>
    </Details>
  );
}
