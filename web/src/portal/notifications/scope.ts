import type { QueryClient } from "@tanstack/react-query";

import type {
  NotificationsMyConnection as MyConnection,
  NotificationsProvider as Provider,
} from "../../api/gen/model";
import {
  createMyConnection,
  deleteMyConnection,
  editMyConnection,
  getListMyConnectionsSuspenseQueryOptions,
  getListMyNotificationProvidersSuspenseQueryOptions,
  testMyConnection,
  testMyConnectionDraft,
  useListMyConnectionsSuspense,
  useListMyNotificationProvidersSuspense,
} from "../../api/gen/query/notifications/notifications";
import { ensureQuery } from "../../api/query-client";
import { adoptMyConnection, dropMyConnection } from "../../live/adopt-notifications";
import {
  type Extras,
  draftOf,
  editOf,
  newValues,
  valuesOf,
} from "../../notifications/connection-form";
import type { ConnectionScope } from "../../notifications/connection-scope";

/** Loads what Your Account's Notifications section reads. */
export function loadMyNotifications(queryClient: QueryClient): Promise<unknown> {
  return Promise.all([
    ensureQuery(queryClient, getListMyConnectionsSuspenseQueryOptions()),
    ensureQuery(queryClient, getListMyNotificationProvidersSuspenseQueryOptions()),
  ]);
}

const memberExtras: Extras = { warnings: false, posters: true, node: "" };

const memberLabel = (provider: Provider, name: string) =>
  name === provider.label ? provider.label : `${provider.label} '${name}'`;

/** The signed-in Account's own connections, on the portal's Your Account. */
export function useMemberScope(): ConnectionScope<MyConnection> {
  const { providers } = useListMyNotificationProvidersSuspense().data;
  const { switches } = useListMyConnectionsSuspense().data;
  return {
    providers,
    kinds: { kind: "switches", switches },
    fields: { nameNote: false, warnings: false, posters: false },
    nodes: [],
    start: (opened) =>
      opened.kind === "add"
        ? newValues(
            opened.provider,
            switches.filter(({ on }) => on).map(({ kind }) => kind),
            memberExtras,
          )
        : valuesOf(opened.saved, opened.provider, memberExtras),
    save: (opened, values) => {
      if (opened.kind === "add") {
        return createMyConnection(draftOf(values, opened.provider));
      }
      const edit = editOf(opened.saved, values, opened.provider);
      return Object.keys(edit).length === 0
        ? Promise.resolve(null)
        : editMyConnection(opened.saved.id, edit);
    },
    test: (opened, values) =>
      opened.kind === "add"
        ? testMyConnectionDraft(draftOf(values, opened.provider))
        : testMyConnection(opened.saved.id, editOf(opened.saved, values, opened.provider)),
    passed: () => "The Test passed.",
    label: memberLabel,
    deleteWords: { confirm: "Delete connection", dismiss: "Keep connection" },
    remove: async (queryClient, id) => {
      await deleteMyConnection(id);
      dropMyConnection(queryClient, id);
    },
    adopt: adoptMyConnection,
  };
}
