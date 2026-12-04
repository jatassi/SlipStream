import { Link } from "@tanstack/react-router";
import { useState } from "react";

import {
  getCustomFormatSchemaSuspenseQueryOptions,
  getListCustomFormatsSuspenseQueryOptions,
  useCustomFormatSchemaSuspense,
  useListCustomFormatsSuspense,
} from "../api/gen/query/formats/formats";
import { getListTrashTrackingSuspenseQueryOptions } from "../api/gen/query/trash/trash";
import { ensureQuery, freshQuery } from "../api/query-client";
import type { SettingsSection } from "../settings/section";
import { Button } from "../ui/button";
import { FormatsList } from "./formats-list";
import { PasteDialog } from "./paste-dialog";
import { TesterSection } from "./tester";

function FormatsSection() {
  const { formats } = useListCustomFormatsSuspense().data;
  const schema = useCustomFormatSchemaSuspense().data;
  const [pasting, setPasting] = useState(false);
  return (
    <div className="flex flex-col gap-4">
      <p className="text-muted">
        A Custom Format describes Releases you care about, such as Dolby Vision or one release
        group. A Target gives each format a score, and a Release with a higher score wins.
      </p>
      <TesterSection />
      <div className="flex flex-wrap gap-2">
        <Button
          nativeButton={false}
          icon="plus"
          render={<Link to="/settings/custom-formats/new" />}
        >
          New Custom Format
        </Button>
        <Button
          icon="paste"
          onClick={() => {
            setPasting(true);
          }}
        >
          Paste
        </Button>
      </div>
      {formats.length === 0 ? (
        <p className="text-muted">
          No Custom Formats yet. Paste one from TRaSH Guides, Radarr or Sonarr, or make one.
        </p>
      ) : (
        <FormatsList formats={formats} schema={schema} />
      )}
      <PasteDialog open={pasting} onOpenChange={setPasting} />
    </div>
  );
}

export const customFormatsSection: SettingsSection = {
  id: "custom-formats",
  label: "Custom Formats",
  load: async (queryClient) => {
    await Promise.all([
      ensureQuery(queryClient, getListCustomFormatsSuspenseQueryOptions()),
      ensureQuery(queryClient, getCustomFormatSchemaSuspenseQueryOptions()),
      freshQuery(queryClient, getListTrashTrackingSuspenseQueryOptions()),
    ]);
  },
  component: FormatsSection,
  wide: true,
};
