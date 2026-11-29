import * as zod from "zod";

import {
  InstallInputBody,
  RollBackInputBody,
  SettingsInputBody,
  UpdatesPreview,
  UpdatesRollbackPreview,
  UpdatesUpdateSettings,
  UpdatesView,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary Get the Updates settings
 */
export const GetUpdateSettingsResponse = UpdatesUpdateSettings;

/**
 * @summary Change Updates settings by key, all or none
 */
export const UpdateUpdateSettingsBody = SettingsInputBody;

export const UpdateUpdateSettingsResponse = UpdatesUpdateSettings;

/**
 * @summary Get the version of every Node, the newest version and how an update or rollback stands
 */
export const GetUpdatesResponse = UpdatesView;

/**
 * @summary Cancel the running update before SlipStream replaces its files
 */
export const CancelUpdateResponse = zod.void();

/**
 * @summary Ask GitHub for new versions now. The Update check task's run shows how it went
 */
export const CheckForUpdatesResponse = zod.void();

/**
 * @summary Install the newest version now, on every Node, ignoring the Maintenance window and the wait
 */
export const InstallUpdateBody = InstallInputBody;

export const InstallUpdateResponse = zod.void();

/**
 * @summary Get what Update now installs and what it stops
 */
export const PreviewUpdateResponse = UpdatesPreview;

/**
 * @summary Try a Node's failed update again now
 */
export const RetryNodeUpdateParams = zod.object({
  node: zod.uuid(),
});

export const RetryNodeUpdateResponse = zod.void();

/**
 * @summary Go back to the previous version and restore the Backup taken before the update
 */
export const RollBackBody = RollBackInputBody;

export const RollBackResponse = zod.void();

/**
 * @summary Get the version Roll back returns to, the Backup it restores and what that undoes
 */
export const PreviewRollbackResponse = UpdatesRollbackPreview;
