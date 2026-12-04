import type { TargetsStepsView } from "../api/gen/model";
import { InstallLead, InstallSteps } from "../conversions/install-mkvtoolnix";
import { Segmented } from "../ui/segmented";
import { SignalLine } from "../ui/signal-line";
import { Switch } from "../ui/switch";
import type { TargetDraft } from "./draft";
import type { StepsChange, StepsDraft } from "./steps-draft";
import {
  dropLanguagesHelp,
  installPrompted,
  leadFacts,
  leadWords,
  staysMkvWords,
} from "./steps-words";
import { Termed } from "./termed";

const help = "text-small text-muted";

/** The section's first lines: what the choices do or what the files earn, and a missing Node. */
export function StepsLead({
  draft,
  view,
}: {
  draft: TargetDraft;
  view: TargetsStepsView | undefined;
}) {
  return (
    <>
      <p className="text-pretty text-text">
        <Termed text={leadWords(leadFacts(view, draft))} />
      </p>
      {view?.noNode === true && (
        <SignalLine tone="warn">
          No Node can adjust files. Give a Node the Converting Role on the Nodes page.
        </SignalLine>
      )}
    </>
  );
}

const containers = [
  { value: "keep", label: "Keep as downloaded" },
  { value: "mkv", label: "MKV" },
  { value: "mp4", label: "MP4" },
] as const;

function Container({
  steps,
  set,
  view,
}: {
  steps: StepsDraft;
  set: StepsChange;
  view: TargetsStepsView | undefined;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-body font-title text-muted" aria-hidden>
        Container
      </span>
      <Segmented
        label="Container"
        options={containers}
        value={steps.container}
        onValueChange={(container) => {
          set({ container });
        }}
      />
      {steps.container === "mp4" && (
        <p className={help}>
          <Termed text="Files with TrueHD or DTS audio, picture subtitles or Dolby Vision Profile 7 stay MKV and keep every track." />
          {view !== undefined && ` ${staysMkvWords(view.staysMkv, view.advice.works)}`}
        </p>
      )}
    </div>
  );
}

type Switched = "dropLanguages" | "dropCommentary" | "addStereo" | "addAc3" | "dolbyVision7To81";

const switches: readonly {
  readonly key: Switched;
  readonly label: string;
  readonly help?: (draft: TargetDraft) => string;
}[] = [
  { key: "dropLanguages", label: "Drop audio in other languages", help: dropLanguagesHelp },
  { key: "dropCommentary", label: "Drop commentary tracks" },
  {
    key: "addStereo",
    label: "Add a stereo track",
    help: () =>
      "SlipStream adds a stereo AAC track at an even loudness for phones, laptops and TV speakers. Players still start on the original track.",
  },
  {
    key: "addAc3",
    label: "Add a 5.1 Dolby Digital track",
    help: () =>
      "SlipStream adds it when the main track is surround sound and its language has no Dolby Digital or Dolby Digital Plus surround track. Players that can't play TrueHD or DTS can then play surround sound without a transcode.",
  },
  {
    key: "dolbyVision7To81",
    label: "Convert Dolby Vision Profile 7 to Profile 8.1",
    help: () =>
      "Players that support Profile 8 but not Profile 7 can then show Dolby Vision. SlipStream drops the enhancement layer, and on discs with a full enhancement layer that loses some picture detail.",
  },
];

const both = new Intl.ListFormat("en", { type: "conjunction" });

function InstallPrompt({ view }: { view: TargetsStepsView }) {
  const missing = view.mkvmergeMissing;
  return (
    <SignalLine tone="warn">
      <span className="flex flex-col gap-2">
        <span>
          <InstallLead node={both.format(missing.map((node) => node.name))} />
        </span>
        {missing.map((node) => (
          <InstallSteps
            key={node.nodeId}
            node={node.name}
            os={node.os === "" ? undefined : node.os}
          />
        ))}
      </span>
    </SignalLine>
  );
}

export function StepsChoices({
  draft,
  set,
  view,
}: {
  draft: TargetDraft;
  set: StepsChange;
  view: TargetsStepsView | undefined;
}) {
  const { steps } = draft;
  return (
    <>
      <Container steps={steps} set={set} view={view} />
      {switches.map(({ key, label, help: helpOf }) => (
        <div key={key} className="flex flex-col gap-1.5">
          <Switch
            label={label}
            checked={steps[key]}
            onCheckedChange={(on) => {
              set({ [key]: on });
            }}
          />
          {helpOf !== undefined && (
            <p className={help}>
              <Termed text={helpOf(draft)} />
            </p>
          )}
          {key === "dolbyVision7To81" && view !== undefined && installPrompted(steps, view) && (
            <InstallPrompt view={view} />
          )}
        </div>
      ))}
    </>
  );
}
