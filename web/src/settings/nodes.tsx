import { useRouter } from "@tanstack/react-router";

import {
  getGetNodeSettingsSuspenseQueryOptions,
  updateNodeSettings,
  useGetNodeSettingsSuspense,
} from "../api/gen/query/nodes/nodes";
import { freshQuery } from "../api/query-client";
import { Tray } from "../ui/tray";
import { SettingField, SettingGroup } from "../ui/setting-field";
import type { SettingsSection } from "./section";

type Key = "joinCodeLifetime" | "offlineGrace" | "timeZone";

const groups: readonly { readonly title: string; readonly about: string; readonly key: Key }[] = [
  {
    title: "Join Codes",
    about: "How long a new Join Code works before it expires.",
    key: "joinCodeLifetime",
  },
  {
    title: "Offline Nodes",
    about:
      "How long a Node can be offline before its searches, and other work that can run elsewhere, move to another Node. Its downloads wait for it either way.",
    key: "offlineGrace",
  },
  {
    title: "Time zone",
    about:
      "Schedules, the Maintenance window, Conversion hours and times in emails use this time zone.",
    key: "timeZone",
  },
];

function NodesSection() {
  const settings = useGetNodeSettingsSuspense().data;
  const router = useRouter();
  const save = async (key: Key, value: number | string | null) => {
    await updateNodeSettings({ [key]: value });
    await router.invalidate();
  };
  return groups.map(({ title, about, key }) => (
    <Tray key={key} title={title}>
      <p className="mb-3 text-muted">{about}</p>
      <SettingGroup>
        <SettingField field={settings[key]} onSave={(value) => save(key, value)} />
      </SettingGroup>
    </Tray>
  ));
}

export const nodesSection: SettingsSection = {
  id: "nodes",
  label: "Nodes",
  load: async (queryClient) => {
    await freshQuery(queryClient, getGetNodeSettingsSuspenseQueryOptions());
  },
  component: NodesSection,
};
