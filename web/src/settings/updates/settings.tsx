import { useQueryClient } from "@tanstack/react-query";

import type { SettingField as Field, TasksSchedule } from "../../api/gen/model";
import { updateTaskSettings } from "../../api/gen/query/tasks/tasks";
import { updateUpdateSettings } from "../../api/gen/query/updates/updates";
import { adoptTaskSettings } from "../../live/adopt";
import { SettingField, SettingGroup } from "../../ui/setting-field";

export const updateSettingKeys = {
  install: "updates.install",
  versions: "updates.versions",
  wait: "updates.wait",
  checkEvery: "tasks.update-check.cadence",
} as const;

export function settingOf(settings: readonly Field[], key: string): Field {
  const field = settings.find((each) => each.key === key);
  if (field === undefined) {
    throw new Error(`the Updates settings have no ${key}`);
  }
  return field;
}

export const onlyTellMe = (settings: readonly Field[]): boolean =>
  settingOf(settings, updateSettingKeys.install).value === "tell";

export function UpdateSetting({ field }: { field: Field }) {
  return (
    <SettingField
      field={field}
      onSave={async (value) => {
        await updateUpdateSettings({ values: { [field.key]: value } });
      }}
    />
  );
}

/** Install updates, Versions to install and the Maintenance window, which the Tasks page shares. */
export function UpFront({
  settings,
  schedule,
}: {
  settings: readonly Field[];
  schedule: TasksSchedule;
}) {
  const queryClient = useQueryClient();
  return (
    <SettingGroup>
      <UpdateSetting field={settingOf(settings, updateSettingKeys.install)} />
      <UpdateSetting field={settingOf(settings, updateSettingKeys.versions)} />
      <SettingField
        field={schedule.window}
        onSave={async (window) => {
          adoptTaskSettings(queryClient, await updateTaskSettings({ window }));
        }}
      />
    </SettingGroup>
  );
}
