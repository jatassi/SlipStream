import {
  getGetTaskSettingsSuspenseQueryOptions,
  useGetTaskSettingsSuspense,
} from "../../api/gen/query/tasks/tasks";
import {
  getGetUpdateSettingsSuspenseQueryOptions,
  getGetUpdatesSuspenseQueryOptions,
  useGetUpdateSettingsSuspense,
  useGetUpdatesSuspense,
} from "../../api/gen/query/updates/updates";
import { ensureQuery, freshQuery } from "../../api/query-client";
import { useClock } from "../../ui/clock";
import type { SettingsSection } from "../section";
import { Actions } from "./actions";
import { UpdateDetails } from "./details";
import { Lead } from "./lead";
import { NodeRows } from "./nodes";
import { UpFront } from "./settings";
// oxlint-disable-next-line import/max-dependencies -- the section composes each part of Settings > Updates
import { WhatsNew } from "./whats-new";

function UpdatesSection() {
  const view = useGetUpdatesSuspense().data;
  const { settings } = useGetUpdateSettingsSuspense().data;
  const schedule = useGetTaskSettingsSuspense().data;
  const clock = useClock(schedule.window.zone);
  return (
    <>
      <div className="flex flex-col gap-4">
        <Lead lead={view.lead} clock={clock} />
        <Actions
          actions={view.actions}
          rollback={view.rollback}
          current={view.current}
          run={view.run}
        />
        <UpFront settings={settings} schedule={schedule} />
      </div>
      <NodeRows nodes={view.nodes} />
      <WhatsNew releases={view.whatsNew} />
      <UpdateDetails settings={settings} run={view.run} nodes={view.nodes} details={view.details} />
    </>
  );
}

export const updatesSection: SettingsSection = {
  id: "updates",
  label: "Updates",
  load: async (queryClient) => {
    await Promise.all([
      freshQuery(queryClient, getGetUpdatesSuspenseQueryOptions()),
      freshQuery(queryClient, getGetUpdateSettingsSuspenseQueryOptions()),
      ensureQuery(queryClient, getGetTaskSettingsSuspenseQueryOptions()),
    ]);
  },
  component: UpdatesSection,
  health: ["updates"],
};
