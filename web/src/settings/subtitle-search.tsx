import type { SettingField as Field } from "../api/gen/model";
import { cadenceKey, useSubtitleWrites } from "../subtitles/settings-api";
import { Details } from "../ui/details";
import { Tray } from "../ui/tray";
import { SettingField, SettingGroup } from "../ui/setting-field";

const trays = {
  "Subtitle search": {
    shown: ["subtitles.searchOn", "subtitles.searchUpgrades", cadenceKey],
    underDetails: [
      "subtitles.longestGap",
      "subtitles.fullPace",
      "subtitles.triesPerSearch",
      "subtitles.sync.match",
      "subtitles.sync.maxOffset",
      "subtitles.sync.framerates",
      "subtitles.providerWarnAfter",
    ],
  },
  "Subtitle reports": {
    shown: ["subtitles.reportsPerDay"],
    underDetails: ["subtitles.reportAgain", "subtitles.reportGap"],
  },
} as const;

const meanings: Readonly<Record<string, string>> = {
  "subtitles.sync.match":
    "0% is what random timing scores, and 100% means every line lands on speech.",
  none: "None: Timing sync only shifts the lines and never stretches them.",
  standard: "Standard rates: common conversions, such as 25 to 23.976 fps.",
  range:
    "Standard rates and any between 0.9 and 1.1 times: Timing sync also finds unusual conversions and takes longer.",
};

const meaningOf = (field: Field): string | undefined =>
  meanings[field.kind === "choice" ? field.value : field.key];

function Setting({ field }: { field: Field }) {
  const { saveSetting } = useSubtitleWrites();
  const meaning = meaningOf(field);
  return (
    <div className="flex flex-col gap-1">
      <SettingField field={field} onSave={(value) => saveSetting(field.key, value)} />
      {meaning !== undefined && <p className="text-small text-muted">{meaning}</p>}
    </div>
  );
}

/** Subtitle search's switches and interval, then Subtitle reports' limit, each with its machinery under Details. */
export function SubtitleSearchTrays({ settings }: { settings: readonly Field[] }) {
  const fields = (keys: readonly string[]) =>
    settings
      .filter((field) => keys.includes(field.key))
      .map((field) => <Setting key={field.key} field={field} />);
  return Object.entries(trays).map(([title, { shown, underDetails }]) => (
    <Tray key={title} title={title}>
      <div className="flex flex-col gap-5">
        <SettingGroup>{fields(shown)}</SettingGroup>
        <Details fields>
          <div className="mt-2 flex w-full flex-col gap-4">
            <SettingGroup>{fields(underDetails)}</SettingGroup>
          </div>
        </Details>
      </div>
    </Tray>
  ));
}
