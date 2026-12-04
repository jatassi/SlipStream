import { firstChoice } from "../../trash/first-run";
import { type FileNames, useFirstRun } from "../../trash/use-first-run";
import { Button } from "../../ui/button";
import { Select } from "../../ui/select";
import { StepFooter } from "./frame";
import type { StepBodyProps } from "./screens";
import { Machinery, TypeRow } from "./trash-rows";

const fileNameOptions: readonly { value: FileNames; label: string }[] = [
  { value: "slipstream", label: "SlipStream's names" },
  { value: "plex", label: "Plex" },
  { value: "jellyfin", label: "Jellyfin" },
  { value: "emby", label: "Emby" },
];

/**
 * One row per enabled kind of media that reads TRaSH Guides, each picking a
 * quality profile to replace the starter Target, then whose file names to
 * use. Continue saves it all as one change.
 */
export function TrashStep({ nav }: StepBodyProps) {
  const step = useFirstRun(nav.complete);
  return (
    <>
      <ul
        aria-label="Start from TRaSH Guides"
        className="divide-y divide-line rounded-card bg-lift-content"
      >
        {step.rows.map((row, at) => (
          <TypeRow
            key={row.type.id}
            row={row}
            choice={step.choices[at] ?? firstChoice(row)}
            name={step.names[at]}
            problem={step.problems[at]}
            starter={step.starter}
            sentence={step.sentence}
            onChoice={(choice) => {
              step.choose(at, choice);
            }}
          />
        ))}
        <li aria-label="File names" className="px-4 py-3">
          <Select
            label="File names"
            options={fileNameOptions}
            value={step.fileNames}
            onValueChange={step.setFileNames}
          />
        </li>
      </ul>
      <p className="text-muted">You can add more Targets from TRaSH Guides later in Settings.</p>
      <Machinery rows={step.rows} choices={step.choices} date={step.date} quality={step.quality} />
      {step.go.failure}
      <StepFooter
        nav={nav}
        primary={
          <Button look="primary" busy={step.go.busy} onClick={step.go.run}>
            Continue
          </Button>
        }
      />
      {step.sheet}
    </>
  );
}
