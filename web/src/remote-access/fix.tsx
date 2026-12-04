import type { ReachabilityFixView } from "../api/gen/model";
import { dataFont } from "../ui/data";

/** What happened, then what to do: the fix's title and step, then its command. */
export function FixText({ fix }: { fix: ReachabilityFixView }) {
  return (
    <div className="flex min-w-0 flex-col items-start gap-2">
      <p>
        {fix.title} {fix.step}
      </p>
      {fix.command !== undefined && (
        <pre
          className={`max-w-full overflow-x-auto rounded-field bg-well px-3 py-2 text-small whitespace-pre-wrap ${dataFont}`}
        >
          {fix.command}
        </pre>
      )}
    </div>
  );
}
