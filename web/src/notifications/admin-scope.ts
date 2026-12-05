import type { NotificationsConnection as Connection } from "../api/gen/model";
import { useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import {
  addNotificationConnection,
  deleteNotificationConnection,
  testNotificationConnection,
  testNotificationDraft,
  updateNotificationConnection,
  useListNotificationEventsSuspense,
  useListNotificationProvidersSuspense,
} from "../api/gen/query/notifications/notifications";
import { adoptConnection, dropConnection } from "../live/adopt-notifications";
import {
  type ConnectionValues,
  draftOf,
  editOf,
  newValues,
  recommended,
  takesNode,
  valuesOf,
} from "./connection-form";
import type { ConnectionScope, Opened } from "./connection-scope";
import { labelOf } from "./words";

/** The Controller, and every Node with the Notifying Role: where a Custom Script may run. */
function useScriptNodes() {
  const { nodes } = useListNodesSuspense().data;
  return nodes
    .filter((node) => node.self || node.roles.some(({ role }) => role === "notifying"))
    .map(({ id, name }) => ({ id, name }));
}

const adminDraft = (values: ConnectionValues, opened: Opened<Connection>) => ({
  ...draftOf(values, opened.provider),
  warnings: values.warnings,
  posters: values.posters,
  ...(takesNode(opened.provider) && values.node !== "" && { node: values.node }),
});

const adminEdit = (saved: Connection, values: ConnectionValues, opened: Opened<Connection>) => ({
  ...editOf(saved, values, opened.provider),
  ...(values.warnings !== saved.warnings && { warnings: values.warnings }),
  ...(values.posters !== saved.posters && { posters: values.posters }),
  ...(takesNode(opened.provider) && values.node !== (saved.node ?? "") && { node: values.node }),
});

/** The Admins' connections, on Settings > Notifications. */
export function useAdminScope(): ConnectionScope<Connection> {
  const { providers } = useListNotificationProvidersSuspense().data;
  const { events } = useListNotificationEventsSuspense().data;
  const nodes = useScriptNodes();
  return {
    providers,
    kinds: { kind: "groups", events },
    fields: { nameNote: true, warnings: true, posters: true },
    nodes,
    start: (opened) =>
      opened.kind === "add"
        ? newValues(opened.provider, recommended(events), {
            warnings: false,
            posters: true,
            node: takesNode(opened.provider) ? (nodes[0]?.id ?? "") : "",
          })
        : valuesOf(opened.saved, opened.provider, {
            warnings: opened.saved.warnings,
            posters: opened.saved.posters,
            node: opened.saved.node ?? "",
          }),
    save: (opened, values) => {
      if (opened.kind === "add") {
        return addNotificationConnection(adminDraft(values, opened));
      }
      const edit = adminEdit(opened.saved, values, opened);
      return Object.keys(edit).length === 0
        ? Promise.resolve(null)
        : updateNotificationConnection(opened.saved.id, edit);
    },
    test: (opened, values) =>
      opened.kind === "add"
        ? testNotificationDraft(adminDraft(values, opened))
        : testNotificationConnection(opened.saved.id, adminEdit(opened.saved, values, opened)),
    passed: ({ node }) => `The Test passed. ${node} sent the message.`,
    label: labelOf,
    deleteWords: { confirm: "Delete", dismiss: "Cancel" },
    remove: async (queryClient, id) => {
      await deleteNotificationConnection(id);
      dropConnection(queryClient, id);
    },
    adopt: adoptConnection,
  };
}
