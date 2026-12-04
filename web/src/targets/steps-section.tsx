import type { TargetsStepsView } from "../api/gen/model";
import { useGetTargetSuspense } from "../api/gen/query/targets/targets";
import type { TargetDraft } from "./draft";
import type { SectionProps } from "./editor";
import { StepsChoices, StepsLead } from "./steps-choices";
import { StepsDetails } from "./steps-details";
import type { StepsChange } from "./steps-draft";
import { StepsCounts } from "./steps-lines";
import { installPrompted } from "./steps-words";

const recheck = 3000;

function Steps({
  draft,
  onChange,
  view,
}: SectionProps<TargetDraft> & { view: TargetsStepsView | undefined }) {
  const set: StepsChange = (change) => {
    onChange({ ...draft, steps: { ...draft.steps, ...change } });
  };
  return (
    <div className="flex flex-col gap-5">
      <StepsLead draft={draft} view={view} />
      <StepsChoices draft={draft} set={set} view={view} />
      <StepsDetails steps={draft.steps} set={set} />
      {view !== undefined && <StepsCounts draft={draft} view={view} />}
    </div>
  );
}

/** A saved Target's view, read again while the install prompt shows so it clears once a Node finds MKVToolNix. */
function SavedSteps({ id, ...props }: SectionProps<TargetDraft> & { id: string }) {
  const { steps } = props.draft;
  const { stepsView } = useGetTargetSuspense(id, {
    query: {
      refetchInterval: (query) => {
        const shown = query.state.data?.stepsView;
        return shown !== undefined && installPrompted(steps, shown) ? recheck : false;
      },
    },
  }).data;
  return <Steps {...props} view={stepsView} />;
}

export function StepsSection(props: SectionProps<TargetDraft>) {
  const { id } = props.draft;
  return id === undefined ? (
    <Steps {...props} view={undefined} />
  ) : (
    <SavedSteps id={id} {...props} />
  );
}
