import type {
  ReachabilityCheckView,
  ReachabilityExposureView,
  ReachabilityHopView,
  ReachabilityIpv6EnoughView,
} from "../api/gen/model";
import { useClock } from "../ui/clock";
import { Details } from "../ui/details";
import { Fact, Facts } from "../ui/facts";
import { InspectorSection } from "../ui/inspector";
import { Switch } from "../ui/switch";
import { whenWords } from "../ui/time-words";
import { FixText } from "./fix";
import { useTurnOnIPv6Enough } from "./ipv6-enough-dialog";
import { familyNames, observedLabels, results } from "./words";

function resultWords(check: ReachabilityCheckView): string {
  const result = results[check.result];
  return check.family === undefined ? result : `${result} over ${familyNames[check.family]}`;
}

function Check({ check, judgedAt }: { check: ReachabilityCheckView; judgedAt: string | null }) {
  const clock = useClock();
  const pointing = !check.fact && (check.result === "fails" || check.result === "not-tested");
  const fix = pointing ? check.fix : null;
  const seen = check.observed !== undefined || check.by !== undefined;
  return (
    <InspectorSection title={resultWords(check)}>
      <div className="flex flex-col items-start gap-2">
        {check.result === "passes" && <p>{check.meaning}</p>}
        {check.found !== undefined && <p>{check.found}</p>}
        {fix !== null && <FixText fix={fix} />}
        {(fix?.details !== undefined || seen) && (
          <Details>
            <div className="flex flex-col gap-2">
              {fix?.details !== undefined && <p>{fix.details}</p>}
              {seen && (
                <Facts look="well">
                  {check.observed !== undefined && (
                    <Fact label={observedLabels[check.id]}>{check.observed}</Fact>
                  )}
                  {check.by !== undefined && (
                    <Fact label="Seen by">
                      {judgedAt === null
                        ? check.by
                        : `${check.by} ${whenWords(judgedAt, "at", clock)}`}
                    </Fact>
                  )}
                </Facts>
              )}
            </div>
          </Details>
        )}
      </div>
    </InspectorSection>
  );
}

function IPv6EnoughSwitch({
  exposure,
  cutOff,
}: {
  exposure: ReachabilityExposureView;
  cutOff: readonly string[];
}) {
  const { turnOn, dialog } = useTurnOnIPv6Enough(exposure, cutOff);
  return (
    <>
      <Switch label="IPv6 is enough" checked={false} onCheckedChange={turnOn} />
      {dialog}
    </>
  );
}

/** A hop's facts and the IPv6 is enough switch it offers, then each check leading with what its passing means, its fix or what it found, with its values under Details. */
export function HopChecks({
  hop,
  judgedAt,
  exposure,
  ipv6Enough,
}: {
  hop: ReachabilityHopView;
  judgedAt: string | null;
  exposure: ReachabilityExposureView;
  ipv6Enough: ReachabilityIpv6EnoughView | undefined;
}) {
  const offered =
    ipv6Enough !== undefined &&
    !ipv6Enough.on &&
    hop.facts.some((fact) => fact.id === "ipv6-enough-offer");
  return (
    <>
      {hop.facts.map((fact) => (
        <p key={fact.id}>{fact.text}</p>
      ))}
      {offered && <IPv6EnoughSwitch exposure={exposure} cutOff={ipv6Enough.cutOff} />}
      {hop.checks.map((check) => (
        <Check key={`${check.id}:${check.family ?? ""}`} check={check} judgedAt={judgedAt} />
      ))}
    </>
  );
}
