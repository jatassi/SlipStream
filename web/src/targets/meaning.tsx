import {
  ArrowRight02Icon,
  CancelCircleIcon,
  CheckmarkCircle02Icon,
} from "@hugeicons/core-free-icons";

import { useListQualitiesSuspense } from "../api/gen/query/targets/targets";
import { Icon } from "../ui/icon";
import { type TargetDraft, rulesOfDraft } from "./draft";
import { useQualityNames } from "./quality-names";
import { type Sample, upgradeSentence } from "./upgrade-sentence";

function SampleRow({ sample, name }: { sample: Sample; name: (key: string) => string }) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-0.5 px-4 py-2">
      <span className="flex items-center gap-1.5 text-text">
        {name(sample.from)}
        <Icon icon={ArrowRight02Icon} className="size-3.5 text-muted" />
        <span className="sr-only">to</span>
        {name(sample.to)}
      </span>
      {sample.allowed ? (
        <span className="flex items-center gap-1 font-strong text-text">
          <Icon icon={CheckmarkCircle02Icon} className="size-4 text-ok" />
          Upgrades
        </span>
      ) : (
        <span className="flex items-center gap-1 font-strong text-muted">
          <Icon icon={CancelCircleIcon} className="size-4 text-muted" />
          Doesn&apos;t upgrade
        </span>
      )}
      <span className="basis-full text-small text-muted">{sample.reason}</span>
    </li>
  );
}

export function Meaning({ draft }: { draft: TargetDraft }) {
  const { qualities } = useListQualitiesSuspense().data;
  const name = useQualityNames();
  const { sentence, samples } = upgradeSentence(
    rulesOfDraft(draft),
    qualities.map((quality) => quality.key),
    name,
  );
  return (
    <div className="flex flex-col gap-3">
      <p aria-live="polite" className="text-text">
        {sentence}
      </p>
      {samples.length > 0 && (
        <ul
          aria-label="Example upgrades"
          className="divide-y divide-line rounded-card bg-panel ring-1 ring-line ring-inset"
        >
          {samples.map((sample) => (
            <SampleRow key={`${sample.from}>${sample.to}`} sample={sample} name={name} />
          ))}
        </ul>
      )}
    </div>
  );
}
