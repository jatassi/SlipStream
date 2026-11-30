import { useRouter } from "@tanstack/react-router";

import type { SettingField as Field, SettingLimitField } from "../api/gen/model";
import {
  getGetSearchSettingsSuspenseQueryOptions,
  useGetSearchSettingsSuspense,
} from "../api/gen/query/grabs/grabs";
import {
  getGetRequestSettingsSuspenseQueryOptions,
  updateRequestSettings,
  useGetRequestSettingsSuspense,
} from "../api/gen/query/requests/requests";
import { freshQuery } from "../api/query-client";
import type { SettingsSection } from "../settings/section";
import { Details } from "../ui/details";
import { Section } from "../ui/section";
import { SettingField, SettingGroup } from "../ui/setting-field";
import { leadSentence } from "./settings-words";

const keys = {
  open: "requests.open",
  delayedAfter: "requests.delayedAfter",
  longestGap: "requests.longestGap",
  searches: "requests.searches",
} as const;

function switchOn(settings: readonly Field[], key: string): boolean {
  const field = settings.find((each) => each.key === key);
  if (field?.kind !== "switch") {
    throw new Error(`the settings have no switch ${key}`);
  }
  return field.value;
}

const isLimit = (field: Field): field is SettingLimitField => field.kind === "limit";

/** Take Requests and each type's default limit first, the durations and the search rate under Details. */
function RequestsSection() {
  const router = useRouter();
  const { settings } = useGetRequestSettingsSuspense().data;
  const search = useGetSearchSettingsSuspense().data.settings;
  const limits = settings.filter((field) => isLimit(field));
  const row = (field: Field) => (
    <SettingField
      key={field.key}
      field={field}
      onSave={async (value) => {
        await updateRequestSettings({ values: { [field.key]: value } });
        await router.invalidate();
      }}
    />
  );
  const rows = (wanted: readonly string[]) =>
    settings.filter((field) => wanted.includes(field.key)).map((field) => row(field));
  return (
    <Section title="Requests">
      <div className="flex flex-col gap-5">
        <p className="text-muted">
          {leadSentence(
            switchOn(settings, keys.open),
            limits,
            switchOn(search, "search.backlogOn"),
          )}
        </p>
        <SettingGroup>
          {rows([keys.open])}
          {limits.map((field) => row(field))}
        </SettingGroup>
        <Details fields>
          <div className="mt-2 flex w-full flex-col gap-4">
            <SettingGroup>{rows([keys.delayedAfter, keys.longestGap, keys.searches])}</SettingGroup>
          </div>
        </Details>
      </div>
    </Section>
  );
}

export const requestsSection: SettingsSection = {
  id: "requests",
  label: "Requests",
  load: async (queryClient) => {
    await Promise.all([
      freshQuery(queryClient, getGetRequestSettingsSuspenseQueryOptions()),
      freshQuery(queryClient, getGetSearchSettingsSuspenseQueryOptions()),
    ]);
  },
  component: RequestsSection,
};
