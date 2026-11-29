import type {
  SettingField as Field,
  UpdatesDetails as DetailsFacts,
  UpdatesDetailsCheckResult,
  UpdatesNode,
  UpdatesNodeInstall,
  UpdatesRun,
  UpdatesRunStepStep,
} from "../../api/gen/model";
import { Data } from "../../ui/data";
import { Details } from "../../ui/details";
import { Fact, Facts } from "../../ui/facts";
import { PlainTime } from "../../ui/relative-time";
import { SettingGroup } from "../../ui/setting-field";
import { UpdateSetting, onlyTellMe, settingOf, updateSettingKeys } from "./settings";

const stepWords: { readonly [S in UpdatesRunStepStep]: string } = {
  preflight: "Checking space and files",
  download: "Downloading",
  finishingJobs: "Finishing jobs",
  restart: "Restarting",
  startupCheck: "Start-up check",
  passed: "Passed",
};

const installWords: { readonly [K in UpdatesNodeInstall]: string } = {
  dev: "Development build",
  msi: "Windows installer",
  zip: "Windows zip",
  app: "macOS app",
  deb: "Debian package",
  rpm: "RPM package",
  appimage: "AppImage",
  tarball: "Linux archive",
  docker: "Docker",
};

const osWords: Readonly<Record<string, string>> = {
  windows: "Windows",
  darwin: "macOS",
  linux: "Linux",
};

const checkWords: { readonly [R in UpdatesDetailsCheckResult]: string } = {
  ok: "It worked",
  failing: "GitHub isn't responding",
  limited: "GitHub is limiting requests from this network",
};

function platformWords({ os, arch, install }: UpdatesNode): string | undefined {
  const parts = [
    os === undefined ? undefined : (osWords[os] ?? os),
    arch,
    install === undefined ? undefined : installWords[install],
  ].filter((part) => part !== undefined);
  return parts.length === 0 ? undefined : parts.join(", ");
}

function RunSteps({ run }: { run: UpdatesRun }) {
  return (
    <div className="flex flex-col gap-2">
      <h3 className="font-semibold text-ink-1">
        {run.cause === "rollback"
          ? `Rolling back from ${run.from} to ${run.to}`
          : `Updating from ${run.from} to ${run.to}`}
      </h3>
      <Facts look="inline">
        {run.steps.map(({ step, at }) => (
          <Fact key={step} label={stepWords[step]}>
            <PlainTime at={at} form="clock" />
          </Fact>
        ))}
      </Facts>
    </div>
  );
}

function Builds({ nodes, details }: { nodes: readonly UpdatesNode[]; details: DetailsFacts }) {
  return (
    <Facts look="inline">
      {nodes.map((node) => {
        const platform = platformWords(node);
        return (
          platform !== undefined && (
            <Fact key={node.id} label={node.name}>
              {platform}
            </Fact>
          )
        );
      })}
      <Fact label="Last check">
        {details.lastCheck === null ? (
          "Not yet"
        ) : (
          <>
            <PlainTime at={details.lastCheck} form="clock" />. {checkWords[details.checkResult]}.
          </>
        )}
      </Fact>
      {details.keyId !== null && (
        <Fact label="Signed with key">
          <Data>{details.keyId}</Data>
        </Fact>
      )}
    </Facts>
  );
}

/** The wait and the check's cadence, then the facts behind the lead: the run's steps, each Node's build, the last check and the key. */
export function UpdateDetails({
  settings,
  run,
  nodes,
  details,
}: {
  settings: readonly Field[];
  run: UpdatesRun | null;
  nodes: readonly UpdatesNode[];
  details: DetailsFacts;
}) {
  return (
    <Details fields>
      <div className="flex flex-col gap-5 pt-2">
        <SettingGroup>
          <fieldset disabled={onlyTellMe(settings)}>
            <UpdateSetting field={settingOf(settings, updateSettingKeys.wait)} />
          </fieldset>
          <UpdateSetting field={settingOf(settings, updateSettingKeys.checkEvery)} />
        </SettingGroup>
        {run !== null && <RunSteps run={run} />}
        <Builds nodes={nodes} details={details} />
      </div>
    </Details>
  );
}
