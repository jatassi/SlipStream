import type { HandoverPreview } from "../api/gen/model";
import { Checkbox } from "../ui/checkbox";
import { Details } from "../ui/details";
import { SignalLine } from "../ui/signal-line";
import { ZonePicker } from "../ui/zone-picker";
import { askWords, detailWords, detailsLabel, ownClockWords, tellWords, zoneLabel } from "./words";

/** Each Node the Admin continues without, by its checkbox. */
export function Asks({
  preview,
  without,
  onWithout,
}: {
  preview: HandoverPreview;
  without: ReadonlySet<string>;
  onWithout: (nodeId: string, checked: boolean) => void;
}) {
  return askWords(preview).map((ask) => (
    <div key={ask.nodeId} className="flex flex-col gap-2">
      {ask.text !== undefined && <p className="text-text">{ask.text}</p>}
      <Checkbox
        label={ask.label}
        checked={without.has(ask.nodeId)}
        onCheckedChange={(checked) => {
          onWithout(ask.nodeId, checked);
        }}
      />
    </div>
  ));
}

/** What the change costs, each with its mark; the time zone question carries its picker. */
export function Tells({
  preview,
  zone,
  onZone,
}: {
  preview: HandoverPreview;
  zone: string;
  onZone: (zone: string) => void;
}) {
  return tellWords(preview).map((tell) => (
    <div key={`${tell.kind}:${tell.text}`} className="flex flex-col items-start gap-2">
      <SignalLine tone="warn">{tell.text}</SignalLine>
      {tell.kind === "timeZone" && (
        <ZonePicker
          label={zoneLabel}
          own={ownClockWords(preview.target)}
          value={zone}
          disabled={false}
          onChange={onZone}
        />
      )}
    </div>
  ));
}

/** Every passing check and what changes quietly, behind a disclosure. */
export function Checked({ preview }: { preview: HandoverPreview }) {
  const lines = detailWords(preview);
  if (lines.length === 0) {
    return null;
  }
  return (
    <Details label={detailsLabel}>
      <ul className="flex flex-col gap-1">
        {lines.map((line) => (
          <li key={`${line.kind}:${line.text}`}>{line.text}</li>
        ))}
      </ul>
    </Details>
  );
}

/** Why the start failed, read out as it appears. */
export function Failure({ failure }: { failure: string | undefined }) {
  return failure === undefined ? null : (
    <SignalLine tone="fail" announce>
      {failure}
    </SignalLine>
  );
}
