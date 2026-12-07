import { getGetFirstRunQueryKey } from "../api/gen/query/firstrun/firstrun";
import {
  getGetAccountQueryKey,
  getGetAddressQueryKey,
  getGetSessionQueryKey,
  getListAccountSessionsQueryKey,
  getListAccountsQueryKey,
  getListPasskeysQueryKey,
  getListSessionsQueryKey,
  getListSignupLinksQueryKey,
} from "../api/gen/query/identity/identity";
import { getListMetadataProvidersQueryKey } from "../api/gen/query/metadata/metadata";
import { backupEffects } from "./backup-effects";
import { withCalendar } from "./calendar-effects";
import { conversionEffects } from "./conversion-effects";
import { downloadEffects } from "./download-effects";
import { historyEffects } from "./history-effects";
import { withHome } from "./home-effects";
import { indexerEffects } from "./indexer-effects";
// oxlint-disable-next-line import/max-dependencies -- every product event's effects meet in this one table
import { libraryEffects, renameCounts } from "./library-effects";
import { mediaServerEffects } from "./media-server-effects";
import { moveEffects } from "./move-effects";
import { notificationEffects } from "./notification-effects";
import { portalEffects } from "./portal-effects";
import { everyPath } from "./refresh";
import { both } from "./types";
import { remoteAccessEffects } from "./remote-access-effects";
import { takeResetLinkSent } from "./reset-links";
import { requestEffects } from "./requests-effects";
import { searchEffects } from "./search-effects";
import { subtitleEffects } from "../subtitles/live";
import { systemEffects } from "./system-effects";
import { targetsEffects } from "./targets-effects";
import { updatesEffects } from "./updates-effects";

const everyAccount = everyPath(/^\/api\/v1\/accounts\/[^/]+(\/sessions)?$/u);
const everySignupLink = everyPath(/^\/api\/v1\/signup-links\/[^/]+$/u);
const everyNaming = everyPath(/^\/api\/v1\/naming(\/|$)/u);
const everyIntakeRun = everyPath(/^\/api\/v1\/intake\/runs\//u);
const refreshIntake = (
  _data: unknown,
  { refresh }: { refresh: (filters: typeof everyIntakeRun) => void },
) => {
  refresh(everyIntakeRun);
};

export const effects = withCalendar(
  withHome({
    ...systemEffects,
    ...backupEffects,
    ...updatesEffects,
    ...libraryEffects,
    ...downloadEffects,
    ...indexerEffects,
    ...targetsEffects,
    ...mediaServerEffects,
    ...moveEffects,
    ...conversionEffects,
    ...requestEffects,
    ...portalEffects,
    // A brought-in run's matching moves with files, scans and Nodes.
    "files.changed": both(libraryEffects["files.changed"], refreshIntake),
    "roots.changed": both(systemEffects["roots.changed"], refreshIntake),
    "nodes.changed": both(systemEffects["nodes.changed"], refreshIntake),
    "works.content-types-changed": both(
      libraryEffects["works.content-types-changed"],
      portalEffects["works.content-types-changed"],
    ),
    ...notificationEffects,
    ...historyEffects,
    ...searchEffects,
    ...subtitleEffects,
    ...remoteAccessEffects,
    "identity.sessions-changed": (data, { refresh }) => {
      refresh({ queryKey: getGetSessionQueryKey() });
      refresh({ queryKey: getListSessionsQueryKey() });
      refresh({ queryKey: getListAccountsQueryKey() });
      refresh({ queryKey: getGetAccountQueryKey(data.account) });
      refresh({ queryKey: getListAccountSessionsQueryKey(data.account) });
    },
    "identity.accounts-changed": (_data, { refresh }) => {
      refresh({ queryKey: getGetSessionQueryKey() });
      refresh({ queryKey: getListAccountsQueryKey() });
      refresh(everyAccount);
    },
    "identity.passkeys-changed": (_data, { refresh }) => {
      refresh({ queryKey: getListPasskeysQueryKey() });
    },
    "identity.address-changed": (_data, { refresh }) => {
      refresh({ queryKey: getGetAddressQueryKey() });
    },
    "intake.changed": (_data, { refresh }) => {
      refresh(everyIntakeRun);
    },
    "firstrun.changed": (_data, { refresh }) => {
      refresh({ queryKey: getGetFirstRunQueryKey() });
    },
    "identity.links-changed": (_data, { refresh }) => {
      refresh({ queryKey: getListSignupLinksQueryKey() });
      refresh(everySignupLink);
    },
    "identity.reset-link-sent": (data, { queryClient }) => {
      takeResetLinkSent(queryClient, data);
    },
    "metadata.changed": (_data, { refresh }) => {
      refresh({ queryKey: getListMetadataProvidersQueryKey() });
    },
    // Every Admin read answers superseded once fenced, and again once resumed.
    "nodes.fenced": (_data, { refresh }) => {
      refresh();
    },
    "naming.changed": (_data, { refresh }) => {
      refresh(everyNaming);
      refresh(renameCounts);
    },
  }),
);
