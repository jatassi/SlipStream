import { createFileRoute } from "@tanstack/react-router";

import {
  getCustomFormatSchemaSuspenseQueryOptions,
  getGetCustomFormatSuspenseQueryOptions,
  getListCustomFormatsSuspenseQueryOptions,
  useCustomFormatSchemaSuspense,
  useGetCustomFormatSuspense,
  useListCustomFormatsSuspense,
} from "../../../api/gen/query/formats/formats";
import { getListTrashTrackingSuspenseQueryOptions } from "../../../api/gen/query/trash/trash";
import { ensureQuery, freshQuery } from "../../../api/query-client";
import { SavedFormatEditor } from "../../../formats/format-pages";
import { Page, PagePending } from "../../../shell/page";
import { loaderTitle } from "../../../shell/titles";
import { TrashLine, useMarks } from "../../../trash/marks";

export const Route = createFileRoute("/_app/settings/custom-formats/$formatId")({
  staticData: { title: loaderTitle },
  loader: async ({ context, params: { formatId } }) => {
    const [format] = await Promise.all([
      freshQuery(context.queryClient, getGetCustomFormatSuspenseQueryOptions(formatId)),
      ensureQuery(context.queryClient, getCustomFormatSchemaSuspenseQueryOptions()),
      ensureQuery(context.queryClient, getListCustomFormatsSuspenseQueryOptions()),
      freshQuery(context.queryClient, getListTrashTrackingSuspenseQueryOptions()),
    ]);
    return {
      title: format.name,
      trail: [
        { title: "Settings", pathname: "/settings" },
        { title: "Custom Formats", pathname: "/settings/custom-formats" },
      ],
    };
  },
  pendingComponent: () => <PagePending label="Loading the Custom Format" shape="form" />,
  component: FormatPage,
});

function FormatPage() {
  const { formatId } = Route.useParams();
  const format = useGetCustomFormatSuspense(formatId).data;
  const schema = useCustomFormatSchemaSuspense().data;
  const { matchLimitMilliseconds } = useListCustomFormatsSuspense().data;
  const mark = useMarks().find((one) => one.formatId === format.id);
  return (
    <Page>
      {mark !== undefined && (
        <div className="mb-6">
          <TrashLine key={mark.id} mark={mark} />
        </div>
      )}
      <SavedFormatEditor
        key={format.id}
        format={format}
        schema={schema}
        matchLimit={matchLimitMilliseconds}
      />
    </Page>
  );
}
