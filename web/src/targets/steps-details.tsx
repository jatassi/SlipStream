import { useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import { Details } from "../ui/details";
import { Select } from "../ui/select";
import { DraftField } from "./field";
import {
  type StepsChange,
  type StepsDraft,
  type StepsNumber,
  stepsNumberProblem,
} from "./steps-draft";
import { Termed } from "./termed";

type Props = { readonly steps: StepsDraft; readonly set: StepsChange };

const anyNode = "any";

function RunOn({ steps, set }: Props) {
  const { nodes } = useListNodesSuspense().data;
  const options = [
    { value: anyNode, label: "Any Node that can" },
    ...nodes
      .filter((node) => node.roles.some((view) => view.role === "converting"))
      .map((node) => ({ value: node.id, label: node.name })),
  ];
  return (
    <Select
      label="Run on"
      options={options}
      value={steps.runOnNodeId ?? anyNode}
      onValueChange={(value) => {
        set({ runOnNodeId: value === anyNode ? null : value });
      }}
    />
  );
}

const numbers: readonly { field: StepsNumber; label: string; description: string }[] = [
  { field: "loudnessLufs", label: "Loudness target in LUFS", description: "From -70 to -5." },
  { field: "truePeakDb", label: "True peak limit in dBTP", description: "From -9 to 0." },
  { field: "loudnessRange", label: "Loudness range in LU", description: "From 1 to 50." },
  { field: "stereoKbps", label: "Stereo bitrate in kbps", description: "From 96 to 320." },
  { field: "ac3Kbps", label: "Dolby Digital bitrate in kbps", description: "From 192 to 640." },
];

export function StepsDetails({ steps, set }: Props) {
  return (
    <Details fields>
      <div className="flex max-w-[400px] flex-col gap-4 pt-2">
        <p className="text-small text-muted">
          <Termed text="SlipStream makes the stereo track at an even loudness, measured in LUFS." />
        </p>
        {numbers.map(({ field, label, description }) => (
          <DraftField
            key={field}
            label={label}
            value={steps[field]}
            inputMode="decimal"
            description={description}
            error={stepsNumberProblem(steps, field)}
            onChange={(value) => {
              set({ [field]: value });
            }}
          />
        ))}
        <RunOn steps={steps} set={set} />
      </div>
    </Details>
  );
}
