import * as zod from "zod";

export const abandonInputBodyTypedMax = 128;

export const AbandonInputBody = zod.object({
  typed: zod
    .string()
    .max(abandonInputBodyTypedMax)
    .describe('The other machine\'s name and " is off", as the Admin typed it'),
});

export type AbandonInputBody = zod.input<typeof AbandonInputBody>;
export type AbandonInputBodyOutput = zod.output<typeof AbandonInputBody>;

export const accountPatchInputBodyDisplayNameMax = 100;

export const accountPatchInputBodyEmailMax = 254;

export const AccountPatchInputBody = zod.object({
  admin: zod.boolean().exactOptional(),
  disabled: zod.boolean().exactOptional().describe("Turning it off ends every session it holds"),
  displayName: zod.string().min(1).max(accountPatchInputBodyDisplayNameMax).exactOptional(),
  email: zod
    .email()
    .max(accountPatchInputBodyEmailMax)
    .exactOptional()
    .describe("Changed at once. SlipStream emails the old address about the change"),
});

export type AccountPatchInputBody = zod.input<typeof AccountPatchInputBody>;
export type AccountPatchInputBodyOutput = zod.output<typeof AccountPatchInputBody>;

export const ActInputBody = zod.object({
  action: zod.enum(["pause", "resume", "announce", "recheck", "retry", "mark-failed", "remove"]),
  deleteFiles: zod.boolean().exactOptional().describe("remove: also delete each download copy"),
  dryRun: zod
    .boolean()
    .exactOptional()
    .describe("remove, mark-failed and recheck: return what it would do and change nothing"),
  ids: zod.array(zod.uuid()).min(1),
});

export type ActInputBody = zod.input<typeof ActInputBody>;
export type ActInputBodyOutput = zod.output<typeof ActInputBody>;

export const AddTargetInputBody = zod.object({
  app: zod.enum(["radarr", "sonarr"]),
  groups: zod.array(zod.string()).describe("The Custom Format groups picked, by trash_id"),
  name: zod
    .string()
    .exactOptional()
    .describe("The Target's name; omitted, the name GET /trash-guides/quality-profiles offers"),
  optional: zod
    .array(zod.string())
    .describe("The Custom Formats picked one at a time inside them, by trash_id"),
  profiles: zod
    .array(zod.string())
    .describe(
      "The Profiles that get the Target at the top, downloaded, by id; each of a Content Type reading the app's data",
    ),
  qualityProfile: zod.string().min(1).describe("The quality profile's trash_id"),
});

export type AddTargetInputBody = zod.input<typeof AddTargetInputBody>;
export type AddTargetInputBodyOutput = zod.output<typeof AddTargetInputBody>;

export const AdjustOutputBody = zod.object({
  conversionId: zod.uuid(),
});

export type AdjustOutputBody = zod.input<typeof AdjustOutputBody>;
export type AdjustOutputBodyOutput = zod.output<typeof AdjustOutputBody>;

export const requestsPickKeysItemsMax = 10000;

export const requestsPickKeysLevelsMax = 1000;

export const RequestsPickKeys = zod.object({
  items: zod.array(zod.string()).max(requestsPickKeysItemsMax),
  levels: zod.array(zod.string()).max(requestsPickKeysLevelsMax),
});

export type RequestsPickKeys = zod.input<typeof RequestsPickKeys>;
export type RequestsPickKeysOutput = zod.output<typeof RequestsPickKeys>;

export const approveInputBodyReasonMax = 200;

export const approveInputBodySearchDefault = `now`;

export const ApproveInputBody = zod.object({
  future: zod.boolean().exactOptional().describe("Absent keeps the Request's"),
  picks: zod
    .union([RequestsPickKeys, zod.null()])
    .exactOptional()
    .describe("The picks to keep, a subset of the Request's; null or absent keeps every pick"),
  profileId: zod.uuid().exactOptional().describe("A new Work only; absent gives the default"),
  reason: zod
    .string()
    .min(1)
    .max(approveInputBodyReasonMax)
    .exactOptional()
    .describe("A note to the requester on what approval left out"),
  rootId: zod.uuid().exactOptional().describe("A new Work only; absent gives the default"),
  search: zod
    .enum(["now", "by-hand"])
    .default(approveInputBodySearchDefault)
    .describe(
      "now searches for the approved Items; by-hand searches nothing, for the Admin to search by hand",
    ),
});

export type ApproveInputBody = zod.input<typeof ApproveInputBody>;
export type ApproveInputBodyOutput = zod.output<typeof ApproveInputBody>;

export const BackupSettingsInputBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type BackupSettingsInputBody = zod.input<typeof BackupSettingsInputBody>;
export type BackupSettingsInputBodyOutput = zod.output<typeof BackupSettingsInputBody>;

export const BackupsCopies = zod.object({
  copied: zod.int(),
  copying: zod.int(),
  failed: zod.int(),
  waiting: zod.int().describe("Waiting for a copy to start"),
});

export type BackupsCopies = zod.input<typeof BackupsCopies>;
export type BackupsCopiesOutput = zod.output<typeof BackupsCopies>;

export const BackupsCheck = zod.object({
  at: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the result came in; null while none has"),
  cause: zod.string().exactOptional().describe("Why the check failed, as a sentence"),
  result: zod
    .enum(["none", "asked", "ok", "mismatch", "unreadable", "no_local_file"])
    .describe(
      "none: not checked yet; asked: waiting for its Node; no_local_file: this machine has no file of the Backup to check it against",
    ),
});

export type BackupsCheck = zod.input<typeof BackupsCheck>;
export type BackupsCheckOutput = zod.output<typeof BackupsCheck>;

export const backupsNewestBackupIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const BackupsNewest = zod.object({
  backupId: zod.string().regex(backupsNewestBackupIdRegExp),
  check: BackupsCheck.describe("Its last check"),
  copiedAt: zod.iso.datetime({ offset: true }),
  name: zod.string().describe("The Backup's file name"),
});

export type BackupsNewest = zod.input<typeof BackupsNewest>;
export type BackupsNewestOutput = zod.output<typeof BackupsNewest>;

export const backupsDestinationIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const BackupsDestination = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  copies: BackupsCopies.describe("Its copies of the listed Backups, by state"),
  folder: zod.string().describe("As the Admin typed it"),
  id: zod.string().regex(backupsDestinationIdRegExp),
  newest: zod
    .union([BackupsNewest, zod.null()])
    .describe("Its newest copy, null before one is copied"),
  nodeId: zod.uuid(),
  removing: zod
    .boolean()
    .describe("Removed, while a copy already running into its folder finishes"),
});

export type BackupsDestination = zod.input<typeof BackupsDestination>;
export type BackupsDestinationOutput = zod.output<typeof BackupsDestination>;

export const BackupsRoom = zod.object({
  free: zod.int().describe("The bytes SlipStream may write on the folder's volume"),
  need: zod.int().describe("The bytes of every listed Backup"),
});

export type BackupsRoom = zod.input<typeof BackupsRoom>;
export type BackupsRoomOutput = zod.output<typeof BackupsRoom>;

export const BackupsAdded = zod.object({
  destination: BackupsDestination,
  room: zod
    .union([BackupsRoom, zod.null()])
    .describe(
      "The room the folder's volume lacks to hold every listed Backup; null when it has enough",
    ),
});

export type BackupsAdded = zod.input<typeof BackupsAdded>;
export type BackupsAddedOutput = zod.output<typeof BackupsAdded>;

export const BackupsBackupCheck = zod.object({
  at: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the result came in; null while none has"),
  result: zod
    .enum(["none", "asked", "ok", "mismatch", "unreadable", "no_local_file"])
    .describe(
      "none: not checked yet; asked: waiting for its Node; no_local_file: this machine has no file of the Backup to check it against",
    ),
});

export type BackupsBackupCheck = zod.input<typeof BackupsBackupCheck>;
export type BackupsBackupCheckOutput = zod.output<typeof BackupsBackupCheck>;

export const backupsBackupCopyDestinationIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const BackupsBackupCopy = zod.object({
  check: BackupsBackupCheck.describe("Its last check"),
  copiedAt: zod.iso.datetime({ offset: true }).nullable().describe("Null until it is copied"),
  destinationId: zod.string().regex(backupsBackupCopyDestinationIdRegExp),
  state: zod.enum(["waiting", "copying", "copied", "failed"]),
});

export type BackupsBackupCopy = zod.input<typeof BackupsBackupCopy>;
export type BackupsBackupCopyOutput = zod.output<typeof BackupsBackupCopy>;

export const backupsBackupIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const BackupsBackup = zod.object({
  copies: zod
    .array(BackupsBackupCopy)
    .describe("Its copy on each destination, in the order the destinations were added"),
  id: zod.string().regex(backupsBackupIdRegExp),
  local: zod.boolean().describe("Its file is in this machine's Backups folder"),
  name: zod.string().describe("The Backup's file name"),
  size: zod.int().describe("Bytes"),
  state: zod
    .enum(["taking", "verified", "failed", "deleting"])
    .describe(
      "verified: it passed its check; failed: it didn't pass its check, and the next Backup deletes it",
    ),
  takenAt: zod.iso.datetime({ offset: true }),
  trigger: zod
    .enum([
      "scheduled",
      "manual",
      "update",
      "before-restore",
      "before-import",
      "before-handover",
      "superseded",
      "restored",
    ])
    .describe("Why it was taken"),
  version: zod
    .string()
    .nullable()
    .describe("The SlipStream version that took it, such as 2.5.0; null for a development build"),
  whileReconciling: zod
    .boolean()
    .describe("Taken while SlipStream was Reconciling after a restore"),
});

export type BackupsBackup = zod.input<typeof BackupsBackup>;
export type BackupsBackupOutput = zod.output<typeof BackupsBackup>;

export const BackupsFailure = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When the newest failed"),
  since: zod.iso
    .datetime({ offset: true })
    .describe("When the first of the failed Backups since the newest good one was taken"),
});

export type BackupsFailure = zod.input<typeof BackupsFailure>;
export type BackupsFailureOutput = zod.output<typeof BackupsFailure>;

export const BackupsPassphraseState = zod.object({
  savedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Admin last showed they saved the current passphrase; null until then"),
});

export type BackupsPassphraseState = zod.input<typeof BackupsPassphraseState>;
export type BackupsPassphraseStateOutput = zod.output<typeof BackupsPassphraseState>;

export const BackupsSheetState = zod.object({
  downloadedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the recovery sheet was last downloaded; null before"),
  unlisted: zod
    .array(zod.string())
    .describe("The destinations it doesn't list, every one before a download"),
});

export type BackupsSheetState = zod.input<typeof BackupsSheetState>;
export type BackupsSheetStateOutput = zod.output<typeof BackupsSheetState>;

export const BackupsBackupList = zod.object({
  backups: zod.array(BackupsBackup).describe("Newest first"),
  failure: zod
    .union([BackupsFailure, zod.null()])
    .describe("Backups failing since the newest good one; null when the newest passed"),
  passphrase: BackupsPassphraseState,
  sheet: BackupsSheetState,
  used: zod.int().describe("Bytes the Backups in this machine's Backups folder take"),
});

export type BackupsBackupList = zod.input<typeof BackupsBackupList>;
export type BackupsBackupListOutput = zod.output<typeof BackupsBackupList>;

export const SettingDurationField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.int().describe("Seconds"),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  description: zod
    .string()
    .exactOptional()
    .describe("What a longer or shorter time costs, in whole sentences"),
  floor: zod
    .string()
    .exactOptional()
    .describe("Why the minimum protects someone outside the install"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["duration"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  max: zod.int().describe("Seconds"),
  min: zod.int().describe("Seconds"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.int().describe("Seconds"),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  step: zod.int().describe("Seconds: a second, minute, hour or day"),
  value: zod.int().describe("Seconds"),
});

export type SettingDurationField = zod.input<typeof SettingDurationField>;
export type SettingDurationFieldOutput = zod.output<typeof SettingDurationField>;

export const SettingNoun = zod.object({
  many: zod.string(),
  one: zod.string(),
});

export type SettingNoun = zod.input<typeof SettingNoun>;
export type SettingNounOutput = zod.output<typeof SettingNoun>;

export const SettingCountField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.int(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  floor: zod
    .string()
    .exactOptional()
    .describe("Why the minimum protects someone outside the install"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["count"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  max: zod.int(),
  min: zod.int(),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.int(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  unit: SettingNoun,
  value: zod.int(),
  zero: zod.string().exactOptional().describe("The words for 0, such as No limit"),
});

export type SettingCountField = zod.input<typeof SettingCountField>;
export type SettingCountFieldOutput = zod.output<typeof SettingCountField>;

export const SettingChoiceOption = zod.object({
  label: zod.string(),
  value: zod.string(),
});

export type SettingChoiceOption = zod.input<typeof SettingChoiceOption>;
export type SettingChoiceOptionOutput = zod.output<typeof SettingChoiceOption>;

export const SettingChoiceField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["choice"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  options: zod.array(SettingChoiceOption),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.string(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.string(),
});

export type SettingChoiceField = zod.input<typeof SettingChoiceField>;
export type SettingChoiceFieldOutput = zod.output<typeof SettingChoiceField>;

export const SettingTimes = zod.object({
  end: zod.string().describe("HH:MM, before start when the window crosses midnight"),
  start: zod.string().describe("HH:MM"),
});

export type SettingTimes = zod.input<typeof SettingTimes>;
export type SettingTimesOutput = zod.output<typeof SettingTimes>;

export const SettingWindowField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: SettingTimes,
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["window"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: SettingTimes,
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: SettingTimes,
  zone: zod.string().describe("The time zone's name, such as Europe/London"),
});

export type SettingWindowField = zod.input<typeof SettingWindowField>;
export type SettingWindowFieldOutput = zod.output<typeof SettingWindowField>;

export const SettingListenAt = zod.object({
  address: zod.string().describe("The address and port, such as [::]:8484"),
  host: zod
    .enum(["all", "local", "other"])
    .describe(
      "all is every network, local is this machine only, other is an address set in config.yaml or the environment",
    ),
  port: zod.int(),
});

export type SettingListenAt = zod.input<typeof SettingListenAt>;
export type SettingListenAtOutput = zod.output<typeof SettingListenAt>;

export const SettingListenField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: SettingListenAt,
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["listen"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: SettingListenAt,
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: SettingListenAt,
});

export type SettingListenField = zod.input<typeof SettingListenField>;
export type SettingListenFieldOutput = zod.output<typeof SettingListenField>;

export const SettingSwitchField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.boolean(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  description: zod.string().exactOptional().describe("What the switch does, in whole sentences"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["switch"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.boolean(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.boolean(),
});

export type SettingSwitchField = zod.input<typeof SettingSwitchField>;
export type SettingSwitchFieldOutput = zod.output<typeof SettingSwitchField>;

export const SettingRateField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.int().describe("Bytes a second"),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["rate"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  max: zod.int().describe("Bytes a second"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.int().describe("Bytes a second"),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.int().describe("Bytes a second"),
  zero: zod.string().exactOptional().describe("The words for 0, such as No limit"),
});

export type SettingRateField = zod.input<typeof SettingRateField>;
export type SettingRateFieldOutput = zod.output<typeof SettingRateField>;

export const SettingAddressField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["address"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.string(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.string(),
});

export type SettingAddressField = zod.input<typeof SettingAddressField>;
export type SettingAddressFieldOutput = zod.output<typeof SettingAddressField>;

export const SettingFolderField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["folder"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  nodeId: zod.uuid().describe("The Node the path is on, which browses and judges it"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  purpose: zod
    .enum(["downloads", "backups", "converting"])
    .describe("The rules the Node judges the folder by, as checkFolder names them"),
  running: zod.string(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.string(),
});

export type SettingFolderField = zod.input<typeof SettingFolderField>;
export type SettingFolderFieldOutput = zod.output<typeof SettingFolderField>;

export const SettingFileField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string().describe("Empty runs the program SlipStream bundles"),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["file"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  nodeId: zod
    .uuid()
    .describe("The Node the path is on, which checks that the program is there and runs"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.string(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  unsupported: zod.boolean().describe("SlipStream's support doesn't cover a program set here"),
  value: zod.string(),
});

export type SettingFileField = zod.input<typeof SettingFileField>;
export type SettingFileFieldOutput = zod.output<typeof SettingFileField>;

export const settingAmountAmountMin = 0;

export const SettingAmount = zod.object({
  amount: zod.int().min(settingAmountAmountMin),
  unit: zod.enum(["bytes", "percent"]),
});

export type SettingAmount = zod.input<typeof SettingAmount>;
export type SettingAmountOutput = zod.output<typeof SettingAmount>;

export const SettingSpaceField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: SettingAmount,
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["space"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  maxBytes: zod.int().describe("The largest amount in bytes: 1 PB"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: SettingAmount,
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: SettingAmount,
});

export type SettingSpaceField = zod.input<typeof SettingSpaceField>;
export type SettingSpaceFieldOutput = zod.output<typeof SettingSpaceField>;

export const SettingTemplateField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  field: zod.string().describe("The template field whose tokens the control offers"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["template"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  plain: zod.boolean().describe("The text holds no tokens"),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.string(),
});

export type SettingTemplateField = zod.input<typeof SettingTemplateField>;
export type SettingTemplateFieldOutput = zod.output<typeof SettingTemplateField>;

export const settingListFieldMinMin = 0;

export const SettingListField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.array(zod.string()),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  item: zod
    .enum(["extension", "host-port"])
    .describe(
      "What each entry is: an extension is lowercase letters and digits with no leading dot, such as mkv; a host-port is a server's name or IP address and its port, such as stun.example.org:3478",
    ),
  key: zod.string(),
  kind: zod.enum(["list"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  min: zod.int().min(settingListFieldMinMin).describe("The fewest entries the list takes"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.array(zod.string()),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.array(zod.string()),
});

export type SettingListField = zod.input<typeof SettingListField>;
export type SettingListFieldOutput = zod.output<typeof SettingListField>;

export const SettingSizeField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.int().describe("Bytes"),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["size"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  max: zod.int().describe("Bytes"),
  min: zod.int().describe("Bytes"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.int().describe("Bytes"),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.int().describe("Bytes"),
});

export type SettingSizeField = zod.input<typeof SettingSizeField>;
export type SettingSizeFieldOutput = zod.output<typeof SettingSizeField>;

export const SettingIPField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: zod.string().nullable().describe("Always null: the setting is empty by default"),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  family: zod
    .enum(["any", "ipv6"])
    .describe("Which addresses the setting takes: any IP address, or IPv6 only"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["ip"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.string().nullable().describe("The address, or null when it is empty"),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod.string().nullable().describe("The address, or null when it is empty"),
});

export type SettingIPField = zod.input<typeof SettingIPField>;
export type SettingIPFieldOutput = zod.output<typeof SettingIPField>;

export const SettingLimitValue = zod.object({
  count: zod.int(),
  noLimit: zod.boolean().exactOptional(),
});

export type SettingLimitValue = zod.input<typeof SettingLimitValue>;
export type SettingLimitValueOutput = zod.output<typeof SettingLimitValue>;

export const SettingLimitField = zod.object({
  applies: zod.enum(["live", "restart"]),
  default: SettingLimitValue,
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["limit"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  max: zod.int(),
  min: zod.int(),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: SettingLimitValue,
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  unit: SettingNoun,
  value: SettingLimitValue,
  zero: zod.string().describe("The words for 0, such as Approve each one myself"),
});

export type SettingLimitField = zod.input<typeof SettingLimitField>;
export type SettingLimitFieldOutput = zod.output<typeof SettingLimitField>;

export const SettingZoneField = zod.object({
  applies: zod.enum(["live", "restart"]),
  clock: zod
    .string()
    .describe("The abbreviation of the Controller's clock's time zone, such as UTC"),
  default: zod.string(),
  defaultFrom: zod
    .string()
    .exactOptional()
    .describe("Where the default comes from, when it is another setting's value"),
  isDefault: zod
    .boolean()
    .describe("The setting has no override; Reset to default leaves it unchanged"),
  key: zod.string(),
  kind: zod.enum(["zone"]),
  label: zod.string(),
  lockedBy: zod
    .string()
    .exactOptional()
    .describe("The environment variable that sets the value; the control is read-only"),
  pendingRestart: zod
    .boolean()
    .describe("The saved value differs from the running one until the Node restarts"),
  running: zod.string(),
  source: zod.enum(["database", "default", "config.yaml", ".env", "env"]),
  value: zod
    .string()
    .describe("The time zone's name, such as Europe/London; empty uses the Controller's clock"),
});

export type SettingZoneField = zod.input<typeof SettingZoneField>;
export type SettingZoneFieldOutput = zod.output<typeof SettingZoneField>;

export const SettingField = zod.discriminatedUnion("kind", [
  SettingDurationField,
  SettingCountField,
  SettingChoiceField,
  SettingWindowField,
  SettingListenField,
  SettingSwitchField,
  SettingRateField,
  SettingAddressField,
  SettingFolderField,
  SettingFileField,
  SettingSpaceField,
  SettingTemplateField,
  SettingListField,
  SettingSizeField,
  SettingIPField,
  SettingLimitField,
  SettingZoneField,
]);

export type SettingField = zod.input<typeof SettingField>;
export type SettingFieldOutput = zod.output<typeof SettingField>;

export const BackupsBackupSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "How often SlipStream backs up, how long it keeps Backups, when Health warns, how long a copy waits and how often copies are checked",
    ),
});

export type BackupsBackupSettings = zod.input<typeof BackupsBackupSettings>;
export type BackupsBackupSettingsOutput = zod.output<typeof BackupsBackupSettings>;

export const BackupsChanged = zod.object({});

export type BackupsChanged = zod.input<typeof BackupsChanged>;
export type BackupsChangedOutput = zod.output<typeof BackupsChanged>;

export const BackupsChecked = zod.object({
  matches: zod.boolean().describe("It is the current passphrase, which now reads as saved"),
});

export type BackupsChecked = zod.input<typeof BackupsChecked>;
export type BackupsCheckedOutput = zod.output<typeof BackupsChecked>;

export const BackupsDestinationList = zod.object({
  destinations: zod.array(BackupsDestination).describe("In the order they were added"),
});

export type BackupsDestinationList = zod.input<typeof BackupsDestinationList>;
export type BackupsDestinationListOutput = zod.output<typeof BackupsDestinationList>;

export const backupsNewDestinationFolderMax = 4096;

export const BackupsNewDestination = zod.object({
  folder: zod
    .string()
    .min(1)
    .max(backupsNewDestinationFolderMax)
    .describe("An absolute folder in the Node's path style"),
  nodeId: zod.uuid(),
});

export type BackupsNewDestination = zod.input<typeof BackupsNewDestination>;
export type BackupsNewDestinationOutput = zod.output<typeof BackupsNewDestination>;

export const BackupsPassphrase = zod.object({
  passphrase: zod.string().describe("The ten words that open every new Backup"),
});

export type BackupsPassphrase = zod.input<typeof BackupsPassphrase>;
export type BackupsPassphraseOutput = zod.output<typeof BackupsPassphrase>;

export const BackupsRefusal = zod.object({
  reason: zod
    .enum([
      "not_absolute",
      "not_found",
      "not_a_folder",
      "unwritable",
      "inside_root",
      "contains_root",
      "inside_data",
      "contains_data",
      "inside_downloads",
      "contains_downloads",
      "unresponsive",
      "network_share",
      "outside",
      "node_offline",
    ])
    .describe("Why the folder can't hold Backups"),
});

export type BackupsRefusal = zod.input<typeof BackupsRefusal>;
export type BackupsRefusalOutput = zod.output<typeof BackupsRefusal>;

export const Bare = zod.union([zod.number(), zod.string(), zod.array(zod.string())]);

export type Bare = zod.input<typeof Bare>;
export type BareOutput = zod.output<typeof Bare>;

export const BellInputBody = zod.object({
  events: zod.array(zod.string()).nullish().describe("The events it shows; left out, unchanged"),
  warnings: zod.boolean().exactOptional(),
});

export type BellInputBody = zod.input<typeof BellInputBody>;
export type BellInputBodyOutput = zod.output<typeof BellInputBody>;

export const CalendarItem = zod.object({
  id: zod.uuid(),
  label: zod.string().describe("Such as Episode 1 · Hello, Ms. Cobel"),
});

export type CalendarItem = zod.input<typeof CalendarItem>;
export type CalendarItemOutput = zod.output<typeof CalendarItem>;

export const FilesState = zod.enum([
  "failed",
  "missing",
  "downloading",
  "converting",
  "upgradable",
  "unreleased",
  "met",
]);

export type FilesState = zod.input<typeof FilesState>;
export type FilesStateOutput = zod.output<typeof FilesState>;

export const calendarWorkContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const CalendarWork = zod.object({
  contentType: zod.string().regex(calendarWorkContentTypeRegExp),
  id: zod.uuid(),
  label: zod.string(),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route for its poster, without a size; null when it has none"),
});

export type CalendarWork = zod.input<typeof CalendarWork>;
export type CalendarWorkOutput = zod.output<typeof CalendarWork>;

export const calendarRowMetMin = 0;

export const calendarRowOfMin = 0;

export const CalendarRow = zod.object({
  items: zod.array(CalendarItem).describe("In tree order"),
  itemsWords: zod
    .string()
    .describe(
      "The Items with their level, such as Season 2 · Episodes 1 to 10; empty for one Item without a level",
    ),
  kind: zod.string().describe("The dated kind's key"),
  kindLabel: zod.string(),
  met: zod.int().min(calendarRowMetMin).describe("Its Items with a Target that are met"),
  monitored: zod
    .boolean()
    .describe("false only for a row of unmonitored Items, which unmonitored asks for"),
  of: zod.int().min(calendarRowOfMin).describe("Its Items with a Target"),
  state: zod
    .union([FilesState, zod.null()])
    .describe(
      "The most urgent state among its Items, in the order failed, missing, downloading, upgradable, unreleased, met; null while none of them has a Target",
    ),
  work: CalendarWork,
});

export type CalendarRow = zod.input<typeof CalendarRow>;
export type CalendarRowOutput = zod.output<typeof CalendarRow>;

export const CalendarDay = zod.object({
  day: zod.iso.date(),
  rows: zod.array(CalendarRow),
});

export type CalendarDay = zod.input<typeof CalendarDay>;
export type CalendarDayOutput = zod.output<typeof CalendarDay>;

export const CalendarSentence = zod.object({
  needsYou: zod.boolean().describe("It names Items that are out and still missing"),
  words: zod.string(),
});

export type CalendarSentence = zod.input<typeof CalendarSentence>;
export type CalendarSentenceOutput = zod.output<typeof CalendarSentence>;

export const CalendarAnswer = zod.object({
  days: zod.array(CalendarDay).describe("Only the days with rows, in order"),
  nextDayAt: zod.iso.datetime({ offset: true }).describe("When the Controller's next day starts"),
  sentence: zod
    .union([CalendarSentence, zod.null()])
    .describe(
      "What needs attention among monitored Items, else which of them come out in the next 7 days, whatever unmonitored asks; null when neither has anything",
    ),
  today: zod.iso.date().describe("The Controller's day"),
});

export type CalendarAnswer = zod.input<typeof CalendarAnswer>;
export type CalendarAnswerOutput = zod.output<typeof CalendarAnswer>;

export const CancelInputBody = zod.object({
  blocklist: zod
    .boolean()
    .describe(
      "Also put its Release on the Blocklist; only when the Grab's actions.blocklistable is true",
    ),
});

export type CancelInputBody = zod.input<typeof CancelInputBody>;
export type CancelInputBodyOutput = zod.output<typeof CancelInputBody>;

export const canceledOutputBodyCanceledMin = 0;

export const CanceledOutputBody = zod.object({
  canceled: zod.int().min(canceledOutputBodyCanceledMin),
});

export type CanceledOutputBody = zod.input<typeof CanceledOutputBody>;
export type CanceledOutputBodyOutput = zod.output<typeof CanceledOutputBody>;

export const CertificatesTerms = zod.object({
  accepted: zod.boolean().describe("The Admin accepted these terms"),
  directory: zod.string().describe("The ACME directory whose terms these are"),
  url: zod.string(),
});

export type CertificatesTerms = zod.input<typeof CertificatesTerms>;
export type CertificatesTermsOutput = zod.output<typeof CertificatesTerms>;

export const CertificatesCertificate = zod.object({
  cause: zod
    .string()
    .exactOptional()
    .describe("Why the last try failed and what to do; absent unless the stage is failed"),
  certFile: zod.string().exactOptional().describe("Absent unless the source is files"),
  daysLeft: zod
    .int()
    .exactOptional()
    .describe("Whole days until notAfter; absent before a certificate is served"),
  directory: zod
    .string()
    .exactOptional()
    .describe("The CA's ACME directory; absent unless the source is other-ca"),
  eabKeyId: zod
    .string()
    .exactOptional()
    .describe("The External Account Binding key ID; absent unless the CA needs one"),
  keyFile: zod.string().exactOptional().describe("Absent unless the source is files"),
  name: zod.string().describe("The domain name the certificate covers; empty until it is set"),
  notAfter: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When the served certificate expires; absent before one is served"),
  retryAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When SlipStream tries again; absent unless a failed try waits"),
  source: zod.enum(["lets-encrypt", "other-ca", "files"]),
  stage: zod.enum([
    "none",
    "pending-terms",
    "waiting-for-name",
    "ordering",
    "valid",
    "renewing",
    "failed",
    "expired",
  ]),
  terms: CertificatesTerms.exactOptional().describe("The CA's terms of service; absent for files"),
});

export type CertificatesCertificate = zod.input<typeof CertificatesCertificate>;
export type CertificatesCertificateOutput = zod.output<typeof CertificatesCertificate>;

export const CertificatesChanged = zod.object({});

export type CertificatesChanged = zod.input<typeof CertificatesChanged>;
export type CertificatesChangedOutput = zod.output<typeof CertificatesChanged>;

export const CertificatesSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe("Renew share, and for files how early Health warns before they expire"),
});

export type CertificatesSettings = zod.input<typeof CertificatesSettings>;
export type CertificatesSettingsOutput = zod.output<typeof CertificatesSettings>;

export const checkFolderInputBodyPathMax = 4096;

export const CheckFolderInputBody = zod.object({
  path: zod.string().min(1).max(checkFolderInputBodyPathMax),
  purpose: zod
    .enum(["root", "downloads", "import", "backups", "converting"])
    .describe(
      "root: a library root's rules, on a Storage Node; downloads: a downloads folder's, writable, on no network share and apart from every root on the Node; import: a folder to import from, inside one of the Node's library roots or download folders; backups: a folder for Backups, writable and apart from every root and downloads folder on the Node; converting: a Node's scratch folder for Conversions, writable and apart from every root, downloads folder and the Backups folder on the Node",
    ),
  rootId: zod
    .uuid()
    .exactOptional()
    .describe("For root: the root being re-homed, which the folder may overlap"),
});

export type CheckFolderInputBody = zod.input<typeof CheckFolderInputBody>;
export type CheckFolderInputBodyOutput = zod.output<typeof CheckFolderInputBody>;

export const checkInputBodyPassphraseMax = 1024;

export const CheckInputBody = zod.object({
  passphrase: zod.string().min(1).max(checkInputBodyPassphraseMax),
});

export type CheckInputBody = zod.input<typeof CheckInputBody>;
export type CheckInputBodyOutput = zod.output<typeof CheckInputBody>;

export const TrashChoice = zod.object({
  choice: zod.enum(["keep", "use", "apply", "skip", "delete", "own", "reset"]),
  field: zod
    .string()
    .exactOptional()
    .describe("The waiting field; omitted for delete, own and reset, which take the whole thing"),
  tracking: zod.uuid().describe("The tracked thing's id"),
});

export type TrashChoice = zod.input<typeof TrashChoice>;
export type TrashChoiceOutput = zod.output<typeof TrashChoice>;

export const ChooseInputBody = zod.object({
  choices: zod.array(TrashChoice).min(1),
});

export type ChooseInputBody = zod.input<typeof ChooseInputBody>;
export type ChooseInputBodyOutput = zod.output<typeof ChooseInputBody>;

export const confirmRestoreInputBodyRemoveMax = 10;

export const ConfirmRestoreInputBody = zod.object({
  oldControllerOff: zod.boolean().describe("Required for a Backup of another machine"),
  remove: zod
    .array(zod.string())
    .max(confirmRestoreInputBodyRemoveMax)
    .nullish()
    .describe("The Nodes to leave out of the restored library"),
});

export type ConfirmRestoreInputBody = zod.input<typeof ConfirmRestoreInputBody>;
export type ConfirmRestoreInputBodyOutput = zod.output<typeof ConfirmRestoreInputBody>;

export const NotificationsStatus = zod.object({
  givenUp: zod
    .int()
    .describe(
      "Messages given up since the connection was last saved or tested, because they waited too long or the provider refused them.",
    ),
  lastSent: zod.iso.datetime({ offset: true }).nullable(),
  reason: zod
    .string()
    .describe("Why the connection isn't sending, in a sentence. Empty when it is sending."),
  shown: zod.enum(["off", "ok", "failing", "waiting", "paused", "holding"]),
  since: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it started failing, waiting or paused; null otherwise"),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a waiting connection sends again; null otherwise"),
  waiting: zod.int().describe("Messages waiting to be sent."),
});

export type NotificationsStatus = zod.input<typeof NotificationsStatus>;
export type NotificationsStatusOutput = zod.output<typeof NotificationsStatus>;

export const NotificationsConnection = zod.object({
  events: zod.array(zod.string()),
  id: zod.uuid(),
  name: zod.string(),
  node: zod
    .string()
    .nullable()
    .describe("The Node a Custom Script runs on; null for every other provider"),
  on: zod.boolean(),
  posters: zod.boolean(),
  provider: zod.string(),
  sealed: zod
    .array(zod.string())
    .describe("The secret fields that have a value. Secrets are never returned"),
  shown: zod
    .record(zod.string(), zod.string())
    .describe("A part of a secret value that is safe to show, such as a webhook URL's host"),
  status: NotificationsStatus,
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("The provider's settings that aren't secret"),
  warnings: zod.boolean().describe("Whether it gets Health warnings as well as errors"),
});

export type NotificationsConnection = zod.input<typeof NotificationsConnection>;
export type NotificationsConnectionOutput = zod.output<typeof NotificationsConnection>;

export const ConnectionsOutputBody = zod.object({
  connections: zod.array(NotificationsConnection).describe("By name"),
});

export type ConnectionsOutputBody = zod.input<typeof ConnectionsOutputBody>;
export type ConnectionsOutputBodyOutput = zod.output<typeof ConnectionsOutputBody>;

export const ConversionsAdjustFailure = zod.object({
  words: zod.string().describe("What failed, where, and for a source fault what to change"),
});

export type ConversionsAdjustFailure = zod.input<typeof ConversionsAdjustFailure>;
export type ConversionsAdjustFailureOutput = zod.output<typeof ConversionsAdjustFailure>;

export const ConversionsAttempt = zod.object({
  code: zod
    .enum([
      "encoder",
      "filter",
      "device",
      "crash",
      "stalled",
      "short_output",
      "streams",
      "copy_failed",
      "return_failed",
      "unreadable",
      "container_audio",
      "refused",
      "disk_full",
      "dv_lost",
      "dv_unconvertible",
      "seed_gone",
    ])
    .exactOptional()
    .describe("The fault; absent when none"),
  endedAt: zod.iso.datetime({ offset: true }).nullable().describe("null while the attempt runs"),
  n: zod.int().min(1),
  node: zod.string().describe("The Node's name"),
  outcome: zod
    .enum(["failed", "stalled", "disk_full", "put_back"])
    .exactOptional()
    .describe("Absent while the attempt runs"),
  startedAt: zod.iso.datetime({ offset: true }),
});

export type ConversionsAttempt = zod.input<typeof ConversionsAttempt>;
export type ConversionsAttemptOutput = zod.output<typeof ConversionsAttempt>;

export const ConversionsChanged = zod.object({
  conversionIds: zod.array(zod.string()),
  groupIds: zod.array(zod.string()),
  workIds: zod.array(zod.string()),
});

export type ConversionsChanged = zod.input<typeof ConversionsChanged>;
export type ConversionsChangedOutput = zod.output<typeof ConversionsChanged>;

export const conversionsConversionGroupBytesMin = 0;

export const conversionsConversionGroupSecondsMin = 0;

export const ConversionsConversionGroup = zod.object({
  bytes: zod.int().min(conversionsConversionGroupBytesMin).describe("Their forecast output size"),
  count: zod.int().min(1),
  finish: zod.iso.datetime({ offset: true }).nullable().describe("null with no forecast"),
  groupKind: zod.enum(["backfill", "season"]),
  id: zod.string(),
  kind: zod.enum(["group"]),
  label: zod.string().describe("Such as Backfill of 720p mobile, or The Office season 2"),
  nodes: zod.array(zod.string()).describe("The Nodes they are forecast to run on"),
  seconds: zod.int().min(conversionsConversionGroupSecondsMin).describe("Their forecast run time"),
  start: zod.iso.datetime({ offset: true }).nullable().describe("null with no forecast"),
});

export type ConversionsConversionGroup = zod.input<typeof ConversionsConversionGroup>;
export type ConversionsConversionGroupOutput = zod.output<typeof ConversionsConversionGroup>;

export const ConversionsFailure = zod.object({
  class: zod
    .enum(["run", "source"])
    .describe(
      "run: it failed on every Node it may try; source: its source file can't be converted as its settings ask",
    ),
  code: zod
    .enum([
      "encoder",
      "filter",
      "device",
      "crash",
      "stalled",
      "short_output",
      "streams",
      "copy_failed",
      "return_failed",
      "unreadable",
      "container_audio",
      "refused",
      "dv_lost",
      "dv_unconvertible",
      "seed_gone",
    ])
    .describe("The fault"),
  detail: zod
    .string()
    .describe(
      "ffmpeg's last lines from its last failed attempt, for Details; empty when no attempt ran",
    ),
  nodes: zod.array(zod.string()).describe("The Nodes its counted attempts failed on"),
  words: zod.string().describe("What failed, where, and for a source fault what to change"),
});

export type ConversionsFailure = zod.input<typeof ConversionsFailure>;
export type ConversionsFailureOutput = zod.output<typeof ConversionsFailure>;

export const ConversionsItem = zod.object({
  id: zod.uuid(),
  label: zod.string().describe("Such as S01E04"),
});

export type ConversionsItem = zod.input<typeof ConversionsItem>;
export type ConversionsItemOutput = zod.output<typeof ConversionsItem>;

export const ConversionsNamed = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type ConversionsNamed = zod.input<typeof ConversionsNamed>;
export type ConversionsNamedOutput = zod.output<typeof ConversionsNamed>;

export const conversionsProgressPercentMin = 0;
export const conversionsProgressPercentMax = 100;

export const conversionsProgressSecondsLeftMin = 0;

export const conversionsProgressSpeedMin = 0;

export const ConversionsProgress = zod.object({
  percent: zod.number().min(conversionsProgressPercentMin).max(conversionsProgressPercentMax),
  secondsLeft: zod.int().min(conversionsProgressSecondsLeftMin),
  speed: zod
    .number()
    .min(conversionsProgressSpeedMin)
    .describe("Its speed as a multiple of real time"),
});

export type ConversionsProgress = zod.input<typeof ConversionsProgress>;
export type ConversionsProgressOutput = zod.output<typeof ConversionsProgress>;

export const ConversionsSource = zod.object({
  edition: zod.string().describe("The edition of the Work the source file fills"),
  fileId: zod.uuid().nullable().describe("null once the source file is gone"),
  name: zod.string().describe("The source file's name"),
  target: zod
    .string()
    .describe(
      "The name of the Target the source file fills; empty once no Profile makes this Target from one",
    ),
  targetId: zod
    .uuid()
    .nullable()
    .describe("The Target the source file fills; null once no Profile makes this Target from one"),
});

export type ConversionsSource = zod.input<typeof ConversionsSource>;
export type ConversionsSourceOutput = zod.output<typeof ConversionsSource>;

export const ConversionsTarget = zod.object({
  id: zod.uuid().nullable().describe("null once the Target is deleted"),
  name: zod.string(),
});

export type ConversionsTarget = zod.input<typeof ConversionsTarget>;
export type ConversionsTargetOutput = zod.output<typeof ConversionsTarget>;

export const conversionsWaitFreeMin = 0;

export const conversionsWaitNeedMin = 0;

export const ConversionsWait = zod.object({
  cause: zod
    .enum([
      "no_role",
      "lapsed",
      "runs_elsewhere",
      "pinned_elsewhere",
      "failed_here",
      "untested",
      "test_failed",
      "retesting",
      "proof_lost",
      "processor_off",
      "none_online",
      "no_holder",
    ])
    .exactOptional()
    .describe("For no_node: why the Node closest to running it can't"),
  code: zod
    .enum([
      "in_line",
      "hours",
      "room",
      "copying",
      "away",
      "download",
      "testing",
      "transcode",
      "no_node",
      "no_source",
      "source_steps",
      "moving",
      "playing",
    ])
    .describe("Why it hasn't started or landed"),
  free: zod
    .int()
    .min(conversionsWaitFreeMin)
    .exactOptional()
    .describe("For room: the bytes free on the Node"),
  need: zod
    .int()
    .min(conversionsWaitNeedMin)
    .exactOptional()
    .describe("For room: the bytes it needs"),
  node: ConversionsNamed.exactOptional().describe(
    "The Node the wait names; absent when it names none",
  ),
  place: zod.int().min(1).exactOptional().describe("For in_line: its place in line, from 1"),
  plays: zod
    .int()
    .min(1)
    .exactOptional()
    .describe("For playing: the Media Server sessions playing the original"),
  servers: zod
    .array(zod.string())
    .nullish()
    .describe("For transcode: the Media Servers transcoding on its Node"),
  sourceTarget: zod.string().exactOptional().describe("For download: the Target it is made from"),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("For hours and download: when the wait ends"),
});

export type ConversionsWait = zod.input<typeof ConversionsWait>;
export type ConversionsWaitOutput = zod.output<typeof ConversionsWait>;

export const ConversionsWork = zod.object({
  id: zod.uuid(),
  title: zod.string(),
  type: zod.string().describe("The Work's Content Type"),
});

export type ConversionsWork = zod.input<typeof ConversionsWork>;
export type ConversionsWorkOutput = zod.output<typeof ConversionsWork>;

export const ConversionsConversionRow = zod.object({
  action: zod
    .enum(["make", "adjust"])
    .describe(
      "make: it makes a Target's file from another's; adjust: it adjusts a downloaded file by its Target's After download choices",
    ),
  attempts: zod.array(ConversionsAttempt).describe("Oldest first"),
  failure: zod
    .union([ConversionsFailure, zod.null()])
    .describe("Why it failed; null unless it failed"),
  finish: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it is forecast to finish; null with no forecast"),
  id: zod.uuid(),
  items: zod.array(ConversionsItem).describe("In tree order"),
  kind: zod.enum(["conversion"]),
  lane: zod.enum(["moved_up", "new", "upgrade", "backfill"]),
  movable: zod
    .boolean()
    .describe("Whether Move up would move it: it is waiting to start and isn't first in line"),
  node: zod
    .union([ConversionsNamed, zod.null()])
    .describe("The Node it is placed on; null until it is placed"),
  pausedBy: zod
    .array(zod.string())
    .nullable()
    .describe("The Media Servers whose transcodes pause it; null while it isn't paused"),
  progress: zod
    .union([ConversionsProgress, zod.null()])
    .describe("While it runs; conversions.live keeps it current. null otherwise"),
  source: ConversionsSource,
  stage: zod.enum([
    "queued",
    "copying",
    "ready",
    "running",
    "paused",
    "checking",
    "returning",
    "landing",
    "done",
    "failed",
    "canceled",
  ]),
  start: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it is forecast to start; null once it has, or with no forecast"),
  target: ConversionsTarget.describe("The Target it makes a file for"),
  wait: zod
    .union([ConversionsWait, zod.null()])
    .describe("Why it hasn't started or landed; null otherwise"),
  work: ConversionsWork,
});

export type ConversionsConversionRow = zod.input<typeof ConversionsConversionRow>;
export type ConversionsConversionRowOutput = zod.output<typeof ConversionsConversionRow>;

export const conversionsCountsConvertingMin = 0;

export const conversionsCountsFailedMin = 0;

export const conversionsCountsPausedMin = 0;

export const conversionsCountsWaitingMin = 0;

export const ConversionsCounts = zod.object({
  clearsAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When the last unfinished Conversion is forecast to finish; null when none is forecast",
    ),
  converting: zod.int().min(conversionsCountsConvertingMin),
  failed: zod.int().min(conversionsCountsFailedMin),
  paused: zod.int().min(conversionsCountsPausedMin),
  waiting: zod.int().min(conversionsCountsWaitingMin),
});

export type ConversionsCounts = zod.input<typeof ConversionsCounts>;
export type ConversionsCountsOutput = zod.output<typeof ConversionsCounts>;

export const ConversionsUpNext = zod.discriminatedUnion("kind", [
  ConversionsConversionRow,
  ConversionsConversionGroup,
]);

export type ConversionsUpNext = zod.input<typeof ConversionsUpNext>;
export type ConversionsUpNextOutput = zod.output<typeof ConversionsUpNext>;

export const ConversionsLaneRows = zod.object({
  lane: zod.enum(["moved_up", "new", "upgrade", "backfill"]),
  rows: zod.array(ConversionsUpNext).describe("In run order"),
});

export type ConversionsLaneRows = zod.input<typeof ConversionsLaneRows>;
export type ConversionsLaneRowsOutput = zod.output<typeof ConversionsLaneRows>;

export const ConversionsConversionList = zod.object({
  attention: zod.array(ConversionsConversionRow).describe("Failed Conversions, newest first"),
  converting: zod.array(ConversionsConversionRow).describe("Running and paused Conversions"),
  counts: ConversionsCounts,
  cursor: zod.string().nullable().describe("Pages Up next; null on its last page"),
  next: zod.array(ConversionsLaneRows).describe("Up next, one entry per lane in run order"),
});

export type ConversionsConversionList = zod.input<typeof ConversionsConversionList>;
export type ConversionsConversionListOutput = zod.output<typeof ConversionsConversionList>;

export const conversionsDidDroppedCommentaryMin = 0;

export const ConversionsDid = zod.object({
  added: zod.array(zod.enum(["stereo", "ac3"])),
  container: zod.enum(["mkv", "mp4"]),
  containerChanged: zod.boolean(),
  dolbyVision: zod.boolean().describe("It converted Dolby Vision Profile 7 to Profile 8.1"),
  droppedCommentary: zod
    .int()
    .min(conversionsDidDroppedCommentaryMin)
    .describe("The commentary tracks it dropped"),
  droppedLanguages: zod
    .array(zod.string())
    .describe("The ISO 639 codes of the audio languages it dropped"),
  stays: zod
    .array(zod.enum(["truehd", "dts", "picture_subtitles", "dolby_vision_7", "attachments"]))
    .describe("Why it stayed MKV when MP4 was chosen"),
});

export type ConversionsDid = zod.input<typeof ConversionsDid>;
export type ConversionsDidOutput = zod.output<typeof ConversionsDid>;

export const conversionsFileAdjustPercentMin = 0;
export const conversionsFileAdjustPercentMax = 100;

export const ConversionsFileAdjust = zod.object({
  conversionId: zod.uuid().nullable().describe("null for not_adjusted and older"),
  failure: zod
    .union([ConversionsAdjustFailure, zod.null()])
    .describe("For failed: why; null otherwise"),
  nodeId: zod
    .uuid()
    .nullable()
    .describe("The Node it runs or is forecast to run on; null with none"),
  percent: zod
    .number()
    .min(conversionsFileAdjustPercentMin)
    .max(conversionsFileAdjustPercentMax)
    .nullable()
    .describe("For adjusting: how far it is; null otherwise"),
  place: zod
    .int()
    .min(1)
    .nullable()
    .describe("For waiting: its place in line, from 1; null otherwise"),
  start: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("For waiting: when it is forecast to start; null with no forecast"),
  state: zod
    .enum(["waiting", "adjusting", "failed", "canceled", "not_adjusted", "older"])
    .describe("older: adjusted by the Target's older choices"),
});

export type ConversionsFileAdjust = zod.input<typeof ConversionsFileAdjust>;
export type ConversionsFileAdjustOutput = zod.output<typeof ConversionsFileAdjust>;

export const ConversionsGroupPage = zod.object({
  cursor: zod.string().nullable().describe("null on the last page"),
  rows: zod.array(ConversionsConversionRow).describe("In run order"),
});

export type ConversionsGroupPage = zod.input<typeof ConversionsGroupPage>;
export type ConversionsGroupPageOutput = zod.output<typeof ConversionsGroupPage>;

export const ConversionsHours = zod.object({
  on: zod.boolean().describe("Whether the Node converts only inside the window"),
  window: SettingTimes,
});

export type ConversionsHours = zod.input<typeof ConversionsHours>;
export type ConversionsHoursOutput = zod.output<typeof ConversionsHours>;

export const ConversionsLiveNode = zod.object({
  id: zod.string(),
  running: zod.int(),
});

export type ConversionsLiveNode = zod.input<typeof ConversionsLiveNode>;
export type ConversionsLiveNodeOutput = zod.output<typeof ConversionsLiveNode>;

export const ConversionsLiveRow = zod.object({
  id: zod.string(),
  paused: zod.boolean(),
  percent: zod.number(),
  secondsLeft: zod.int(),
  speed: zod.number(),
});

export type ConversionsLiveRow = zod.input<typeof ConversionsLiveRow>;
export type ConversionsLiveRowOutput = zod.output<typeof ConversionsLiveRow>;

export const ConversionsLiveSample = zod.object({
  nodes: zod.array(ConversionsLiveNode),
  rows: zod.array(ConversionsLiveRow),
});

export type ConversionsLiveSample = zod.input<typeof ConversionsLiveSample>;
export type ConversionsLiveSampleOutput = zod.output<typeof ConversionsLiveSample>;

export const ConversionsShape = zod.object({
  codec: zod.enum(["h264", "hevc", "av1"]),
  curve: zod.enum(["bt2390", "hable", "mobius", "reinhard"]),
  depth: zod.union([zod.literal(8), zod.literal(10)]),
  keepDolbyVision: zod.boolean(),
  range: zod.enum(["sdr", "hdr10", "source"]),
});

export type ConversionsShape = zod.input<typeof ConversionsShape>;
export type ConversionsShapeOutput = zod.output<typeof ConversionsShape>;

export const conversionsProofSpeedMin = 0;

export const ConversionsProof = zod.object({
  api: zod
    .union([
      zod.literal("qsv"),
      zod.literal("vaapi"),
      zod.literal("cuda"),
      zod.literal("videotoolbox"),
      zod.literal(null),
    ])
    .nullable()
    .describe("null for the processor"),
  class: zod
    .enum([
      "h264_8",
      "hevc_8",
      "hevc_10",
      "av1_8",
      "av1_10",
      "hdr10",
      "hlg",
      "dv5",
      "dv81",
      "decode_sdr",
      "decode_hdr10",
      "any",
    ])
    .describe("any for a step"),
  device: zod.string().describe("Such as Intel UHD Graphics 770"),
  error: zod
    .string()
    .describe(
      "ffmpeg's last lines, for Details, or mkvmerge_missing for an adjust_dv7 run on a Node without mkvmerge; empty unless it failed",
    ),
  failedAt: zod.iso.datetime({ offset: true }).nullable().describe("null unless it failed"),
  lostAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a driver change lost it; null otherwise"),
  path: zod.enum(["hardware", "hardware_opencl", "processor", "copy"]),
  pauses: zod.boolean().describe("Whether a pause stops its progress"),
  provenAt: zod.iso.datetime({ offset: true }).nullable().describe("null unless it passed"),
  shape: ConversionsShape.describe("Zero for a step"),
  speed: zod
    .number()
    .min(conversionsProofSpeedMin)
    .describe("Its speed at 1080p as a multiple of real time"),
  step: zod
    .union([zod.literal("adjust"), zod.literal("adjust_dv7"), zod.literal(null)])
    .nullable()
    .describe(
      "What it proves the Node can adjust: adjust for any file, adjust_dv7 for Dolby Vision Profile 7 to Profile 8.1; null for a settings shape",
    ),
});

export type ConversionsProof = zod.input<typeof ConversionsProof>;
export type ConversionsProofOutput = zod.output<typeof ConversionsProof>;

export const conversionsVolumeFreeMin = 0;

export const conversionsVolumeTotalMin = 0;

export const ConversionsVolume = zod.object({
  free: zod.int().min(conversionsVolumeFreeMin),
  total: zod.int().min(conversionsVolumeTotalMin),
});

export type ConversionsVolume = zod.input<typeof ConversionsVolume>;
export type ConversionsVolumeOutput = zod.output<typeof ConversionsVolume>;

export const ConversionsSentence = zod.object({
  api: zod
    .union([
      zod.literal("qsv"),
      zod.literal("vaapi"),
      zod.literal("cuda"),
      zod.literal("videotoolbox"),
      zod.literal(null),
    ])
    .nullable()
    .describe("The hardware it converts with; null with none"),
  none: zod.boolean().describe("Whether it can convert nothing"),
  processor: zod.boolean().describe("Whether it converts with its processor"),
});

export type ConversionsSentence = zod.input<typeof ConversionsSentence>;
export type ConversionsSentenceOutput = zod.output<typeof ConversionsSentence>;

export const conversionsNodeConvertingRunningMin = 0;

export const ConversionsNodeConverting = zod.object({
  atOnce: zod.int().min(1),
  atOnceDefault: zod.int().min(1),
  hours: ConversionsHours,
  override: zod
    .boolean()
    .describe(
      "Whether a Target's Run on names this Node while it can't run that Target's Conversions",
    ),
  processor: zod.boolean().describe("Use the processor when no GPU can"),
  proofs: zod.array(ConversionsProof),
  running: zod.int().min(conversionsNodeConvertingRunningMin),
  scratch: zod
    .union([ConversionsVolume, zod.null()])
    .describe("The scratch folder's volume; null while unknown"),
  sentence: ConversionsSentence,
});

export type ConversionsNodeConverting = zod.input<typeof ConversionsNodeConverting>;
export type ConversionsNodeConvertingOutput = zod.output<typeof ConversionsNodeConverting>;

export const conversionsNodeSettingsAtOnceMax = 16;

export const ConversionsNodeSettings = zod.object({
  atOnce: zod
    .int()
    .min(1)
    .max(conversionsNodeSettingsAtOnceMax)
    .nullable()
    .describe("null for the default"),
  hours: ConversionsHours,
  processor: zod.boolean(),
});

export type ConversionsNodeSettings = zod.input<typeof ConversionsNodeSettings>;
export type ConversionsNodeSettingsOutput = zod.output<typeof ConversionsNodeSettings>;

export const createIntakeRunInputBodyPathMax = 4096;

export const CreateIntakeRunInputBody = zod.object({
  node: zod.uuid(),
  path: zod
    .string()
    .min(1)
    .max(createIntakeRunInputBodyPathMax)
    .describe("The database file's absolute path in the Node's path style"),
  source: zod.enum(["slipstream-v1"]),
});

export type CreateIntakeRunInputBody = zod.input<typeof CreateIntakeRunInputBody>;
export type CreateIntakeRunInputBodyOutput = zod.output<typeof CreateIntakeRunInputBody>;

export const denyInputBodyReasonMax = 200;

export const DenyInputBody = zod.object({
  reason: zod.string().min(1).max(denyInputBodyReasonMax),
});

export type DenyInputBody = zod.input<typeof DenyInputBody>;
export type DenyInputBodyOutput = zod.output<typeof DenyInputBody>;

export const denyManyInputBodyIdsMax = 100;

export const denyManyInputBodyReasonMax = 200;

export const DenyManyInputBody = zod.object({
  ids: zod.array(zod.uuid()).min(1).max(denyManyInputBodyIdsMax).nullable(),
  reason: zod.string().min(1).max(denyManyInputBodyReasonMax),
});

export type DenyManyInputBody = zod.input<typeof DenyManyInputBody>;
export type DenyManyInputBodyOutput = zod.output<typeof DenyManyInputBody>;

export const DialInputBody = zod.object({
  nodeAddress: zod.string().describe("The SLN1 text the waiting Node printed"),
});

export type DialInputBody = zod.input<typeof DialInputBody>;
export type DialInputBodyOutput = zod.output<typeof DialInputBody>;

export const DownloadclientsRefusal = zod.object({
  acceptsAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("window: when every tracker allows another announce"),
  client: zod
    .string()
    .exactOptional()
    .describe(
      "client_away and client_off: the external client's name; moving: the external client it moves to, absent for the built-in client",
    ),
  code: zod.enum([
    "not_found",
    "removed",
    "importing",
    "not_held",
    "use_not_this_release",
    "reconciling",
    "offline",
    "client_away",
    "client_off",
    "window",
    "not_running",
    "failed",
    "not_retryable",
    "moving",
  ]),
  node: zod
    .string()
    .exactOptional()
    .describe(
      "client_away and client_off: the name of the external client's Node; moving: the Node it moves to, absent for its own Node",
    ),
  workId: zod
    .uuid()
    .exactOptional()
    .describe(
      "importing: the Work whose import holds it; use_not_this_release: the Work whose Pending import waits on it",
    ),
});

export type DownloadclientsRefusal = zod.input<typeof DownloadclientsRefusal>;
export type DownloadclientsRefusalOutput = zod.output<typeof DownloadclientsRefusal>;

export const DownloadclientsActResult = zod.object({
  done: zod.boolean(),
  id: zod.uuid(),
  refusal: DownloadclientsRefusal.exactOptional().describe("Why it wasn't done"),
});

export type DownloadclientsActResult = zod.input<typeof DownloadclientsActResult>;
export type DownloadclientsActResultOutput = zod.output<typeof DownloadclientsActResult>;

export const DownloadclientsCanceled = zod.object({
  grabId: zod.uuid(),
  release: zod.string(),
  workId: zod.uuid(),
});

export type DownloadclientsCanceled = zod.input<typeof DownloadclientsCanceled>;
export type DownloadclientsCanceledOutput = zod.output<typeof DownloadclientsCanceled>;

export const downloadclientsOwesBytesMin = 0;

export const downloadclientsOwesSecondsMin = 0;

export const DownloadclientsOwes = zod.object({
  bytes: zod
    .int()
    .min(downloadclientsOwesBytesMin)
    .describe("Upload still needed, 0 when the rule doesn't count ratio or it is reached"),
  seconds: zod
    .int()
    .min(downloadclientsOwesSecondsMin)
    .describe("Seeding time still needed, 0 when the rule doesn't count it or it is reached"),
});

export type DownloadclientsOwes = zod.input<typeof DownloadclientsOwes>;
export type DownloadclientsOwesOutput = zod.output<typeof DownloadclientsOwes>;

export const DownloadclientsTrackerRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type DownloadclientsTrackerRef = zod.input<typeof DownloadclientsTrackerRef>;
export type DownloadclientsTrackerRefOutput = zod.output<typeof DownloadclientsTrackerRef>;

export const DownloadclientsHitAndRun = zod.object({
  clears: zod
    .enum(["none", "time", "ratio", "either", "both"])
    .describe("What meets its Tracker's rule, or none while no rule is known"),
  owes: DownloadclientsOwes.exactOptional().describe(
    "What it still needs, absent while its Tracker's rule isn't known",
  ),
  torrentId: zod.uuid(),
  tracker: zod
    .union([DownloadclientsTrackerRef, zod.null()])
    .describe("The Tracker it needs more seeding for, null while that Tracker isn't known"),
});

export type DownloadclientsHitAndRun = zod.input<typeof DownloadclientsHitAndRun>;
export type DownloadclientsHitAndRunOutput = zod.output<typeof DownloadclientsHitAndRun>;

export const downloadclientsPreviewFreesMin = 0;

export const DownloadclientsPreview = zod.object({
  cancels: zod
    .array(DownloadclientsCanceled)
    .describe("The Grabs still downloading that removing would fail"),
  frees: zod
    .int()
    .min(downloadclientsPreviewFreesMin)
    .nullable()
    .describe("Bytes deleting the download copies frees, null while a Node can't report it"),
  hitAndRun: zod
    .array(DownloadclientsHitAndRun)
    .describe(
      "The removed torrents whose removal counts as a hit and run, each the last copy of a torrent that still needs more seeding for its Tracker",
    ),
  linked: zod.boolean().describe("Some file is also a library file, as a recheck reads it"),
  stopSeeding: zod.array(zod.uuid()).describe("The Works whose complete Torrents stop seeding"),
});

export type DownloadclientsPreview = zod.input<typeof DownloadclientsPreview>;
export type DownloadclientsPreviewOutput = zod.output<typeof DownloadclientsPreview>;

export const DownloadclientsActed = zod.object({
  preview: DownloadclientsPreview.exactOptional().describe("What a dry run would do"),
  results: zod.array(DownloadclientsActResult).describe("One for each id, in the order sent"),
});

export type DownloadclientsActed = zod.input<typeof DownloadclientsActed>;
export type DownloadclientsActedOutput = zod.output<typeof DownloadclientsActed>;

export const DownloadclientsAggregate = zod.object({
  allPaused: zod.boolean().describe("There are downloads and every one is paused"),
  done: zod.int().describe("Bytes the downloads hold, live while sampled"),
  wanted: zod.int().describe("Bytes the downloads want"),
});

export type DownloadclientsAggregate = zod.input<typeof DownloadclientsAggregate>;
export type DownloadclientsAggregateOutput = zod.output<typeof DownloadclientsAggregate>;

export const DownloadclientsChanged = zod.object({
  ids: zod.array(zod.string()).describe("The Torrents whose record changed"),
});

export type DownloadclientsChanged = zod.input<typeof DownloadclientsChanged>;
export type DownloadclientsChangedOutput = zod.output<typeof DownloadclientsChanged>;

export const DownloadclientsClientFacts = zod.object({
  bound: zod
    .string()
    .exactOptional()
    .describe("The address and port it listens on, absent while it has no listener"),
  libtorrent: zod.string().describe("libtorrent's version"),
  listen: zod.string().describe("The listen address and port it is set to"),
  listenError: zod.string().exactOptional().describe("Why it has no listener"),
  peerIdPrefix: zod
    .string()
    .describe("The peer ID prefix it announces, which a Tracker's allow list names"),
  reach: zod
    .enum(["reachable", "unproven"])
    .describe(
      "reachable once a peer from the internet has connected to the address it listens on now",
    ),
  reachedAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When the first such peer connected"),
  userAgent: zod.string().describe("The user agent it announces"),
});

export type DownloadclientsClientFacts = zod.input<typeof DownloadclientsClientFacts>;
export type DownloadclientsClientFactsOutput = zod.output<typeof DownloadclientsClientFacts>;

export const downloadclientsDiskGuardErrorBelowMin = 0;

export const DownloadclientsDiskGuard = zod.object({
  errorBelow: zod
    .int()
    .min(downloadclientsDiskGuardErrorBelowMin)
    .describe("The volume's error level, in bytes"),
  hint: zod
    .string()
    .describe(
      "What explains the sentence: the volume, its free space, its error level and what to do",
    ),
  sentence: zod.string().describe("The guard's sentence, as Health shows it"),
});

export type DownloadclientsDiskGuard = zod.input<typeof DownloadclientsDiskGuard>;
export type DownloadclientsDiskGuardOutput = zod.output<typeof DownloadclientsDiskGuard>;

export const downloadclientsDownloadsVolumeFreeMin = 0;

export const downloadclientsDownloadsVolumeTotalMin = 0;

export const DownloadclientsDownloadsVolume = zod.object({
  free: zod.int().min(downloadclientsDownloadsVolumeFreeMin).describe("Bytes"),
  mount: zod.string().describe("As the Node names it, the same as Storage names the volume"),
  name: zod.string().describe("Such as D: (Media)"),
  sampledAt: zod.iso.datetime({ offset: true }),
  total: zod.int().min(downloadclientsDownloadsVolumeTotalMin).describe("Bytes"),
});

export type DownloadclientsDownloadsVolume = zod.input<typeof DownloadclientsDownloadsVolume>;
export type DownloadclientsDownloadsVolumeOutput = zod.output<
  typeof DownloadclientsDownloadsVolume
>;

export const downloadclientsClientFolderClientMax = 4096;

export const downloadclientsClientFolderNodeMax = 4096;

export const DownloadclientsClientFolder = zod.object({
  client: zod
    .string()
    .min(1)
    .max(downloadclientsClientFolderClientMax)
    .describe("The folder as the client reports it, such as /downloads"),
  node: zod
    .string()
    .min(1)
    .max(downloadclientsClientFolderNodeMax)
    .describe("The same folder on the client's Node, such as D:\\Torrents"),
});

export type DownloadclientsClientFolder = zod.input<typeof DownloadclientsClientFolder>;
export type DownloadclientsClientFolderOutput = zod.output<typeof DownloadclientsClientFolder>;

export const downloadclientsDaemonHostMax = 253;

export const downloadclientsDaemonPortMax = 65535;

export const DownloadclientsDaemon = zod.object({
  host: zod.string().min(1).max(downloadclientsDaemonHostMax),
  port: zod.int().min(1).max(downloadclientsDaemonPortMax),
});

export type DownloadclientsDaemon = zod.input<typeof DownloadclientsDaemon>;
export type DownloadclientsDaemonOutput = zod.output<typeof DownloadclientsDaemon>;

export const DownloadclientsPollProblem = zod.object({
  cause: zod
    .string()
    .describe("Why the client isn't responding, refused the sign-in or needs attention"),
  fields: zod.array(zod.string()).describe("The form fields an Admin changes to fix it"),
  sentence: zod.string().describe("What happened and what to do, as a sentence"),
});

export type DownloadclientsPollProblem = zod.input<typeof DownloadclientsPollProblem>;
export type DownloadclientsPollProblemOutput = zod.output<typeof DownloadclientsPollProblem>;

export const DownloadclientsRoutedTracker = zod.object({
  id: zod.uuid(),
  name: zod.string(),
  stored: zod
    .boolean()
    .describe(
      "An Admin picked this client for the Tracker's Grabs from some home Node; false while they come here by default",
    ),
});

export type DownloadclientsRoutedTracker = zod.input<typeof DownloadclientsRoutedTracker>;
export type DownloadclientsRoutedTrackerOutput = zod.output<typeof DownloadclientsRoutedTracker>;

export const downloadclientsExternalClientTorrentsMin = 0;

export const DownloadclientsExternalClient = zod.object({
  actions: zod
    .array(zod.enum(["pause", "resume", "recheck", "announce"]))
    .describe("The actions its kind supports"),
  address: zod.string().describe("The whole address, with the kind's usual path filled in"),
  apiKeySaved: zod.boolean().describe("An API key is saved. Secrets are never returned"),
  away: zod
    .boolean()
    .describe(
      "It isn't responding, refused the sign-in or needs attention while its Node is connected",
    ),
  checkEvery: SettingDurationField,
  clientFolders: zod.array(DownloadclientsClientFolder),
  daemon: zod
    .union([DownloadclientsDaemon, zod.null()])
    .describe("Deluge's daemon; null for the only one and for every other kind"),
  folder: zod
    .string()
    .describe("The download folder as the client sees it; empty for the client's default"),
  id: zod.uuid(),
  importDelay: SettingDurationField,
  kind: zod.enum(["qbittorrent", "transmission", "deluge", "rtorrent"]),
  label: zod.string(),
  name: zod.string(),
  nodeId: zod.uuid(),
  on: zod.boolean(),
  passwordSaved: zod.boolean().describe("A password is saved. Secrets are never returned"),
  problem: zod
    .union([DownloadclientsPollProblem, zod.null()])
    .describe("Why its last poll failed; null while it responds and before its first poll"),
  productVersion: zod
    .string()
    .describe("The product's version at the last sign-in, such as 4.1.1; empty before one"),
  reach: zod.enum([
    "responding",
    "not_responding",
    "sign_in_refused",
    "needs_attention",
    "off",
    "node_offline",
    "unchecked",
  ]),
  settingsVersion: zod.int().min(1).describe("Bumped on every edit"),
  since: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its poll state began; null before its Node first polled it"),
  torrents: zod.int().min(downloadclientsExternalClientTorrentsMin).describe("Its live Torrents"),
  trackers: zod
    .array(DownloadclientsRoutedTracker)
    .describe("The private Trackers whose Grabs download on it now, by name"),
  username: zod.string().describe("Empty when it signs in with none"),
  webUi: zod.string().nullable().describe("The client's own web UI; null for a kind with none"),
});

export type DownloadclientsExternalClient = zod.input<typeof DownloadclientsExternalClient>;
export type DownloadclientsExternalClientOutput = zod.output<typeof DownloadclientsExternalClient>;

export const downloadclientsLimitsActiveDownloadsMin = 0;

export const downloadclientsLimitsDownloadLimitMin = 0;

export const downloadclientsLimitsUploadLimitMin = 0;

export const DownloadclientsLimits = zod.object({
  activeChecks: zod.int().min(1),
  activeDownloads: zod
    .int()
    .min(downloadclientsLimitsActiveDownloadsMin)
    .describe("0 for no limit"),
  connections: zod.int().min(1),
  dht: zod.boolean(),
  downloadLimit: zod
    .int()
    .min(downloadclientsLimitsDownloadLimitMin)
    .describe("Bytes a second, 0 for no limit"),
  stalledAfterSeconds: zod.int().min(1),
  uploadLimit: zod
    .int()
    .min(downloadclientsLimitsUploadLimitMin)
    .describe("Bytes a second, 0 for no limit"),
  utp: zod.boolean(),
});

export type DownloadclientsLimits = zod.input<typeof DownloadclientsLimits>;
export type DownloadclientsLimitsOutput = zod.output<typeof DownloadclientsLimits>;

export const downloadclientsTotalsActiveSecondsMin = 0;

export const downloadclientsTotalsDownloadedMin = 0;

export const downloadclientsTotalsSeedingSecondsMin = 0;

export const downloadclientsTotalsUploadedMin = 0;

export const DownloadclientsTotals = zod.object({
  activeSeconds: zod.int().min(downloadclientsTotalsActiveSecondsMin),
  downloaded: zod.int().min(downloadclientsTotalsDownloadedMin).describe("Bytes"),
  seedingSeconds: zod.int().min(downloadclientsTotalsSeedingSecondsMin),
  uploaded: zod.int().min(downloadclientsTotalsUploadedMin).describe("Bytes"),
});

export type DownloadclientsTotals = zod.input<typeof DownloadclientsTotals>;
export type DownloadclientsTotalsOutput = zod.output<typeof DownloadclientsTotals>;

export const downloadclientsClientCardTorrentsMin = 0;

export const DownloadclientsClientCard = zod.object({
  client: DownloadclientsClientFacts.exactOptional().describe(
    "The built-in client as it reports itself, absent until it does and while inStep is false",
  ),
  diskGuard: DownloadclientsDiskGuard.exactOptional().describe(
    "Set while the disk guard holds the Node's new downloads: its downloads volume is below its error level",
  ),
  downloads: DownloadclientsDownloadsVolume.exactOptional().describe(
    "The downloads folder's volume as last sampled, absent until the first sample",
  ),
  draining: zod
    .boolean()
    .describe("The Node is draining Downloading: its Torrents finish, and it takes no new Grabs"),
  externals: zod
    .array(DownloadclientsExternalClient)
    .describe("The Node's external clients, by name"),
  grabsTo: zod
    .uuid()
    .nullable()
    .describe("The external client the Node's new Grabs go to; null for its built-in client"),
  inStep: zod
    .boolean()
    .describe(
      "The Node is connected and on the Controller's version; while it isn't, the card has no client",
    ),
  limits: DownloadclientsLimits,
  nodeId: zod.uuid(),
  nodeName: zod.string(),
  torrents: zod
    .int()
    .min(downloadclientsClientCardTorrentsMin)
    .describe("The built-in client's live Torrents"),
  totals: DownloadclientsTotals.describe("Added up over the built-in client's live Torrents"),
  trackers: zod
    .array(DownloadclientsRoutedTracker)
    .describe("The private Trackers whose Grabs download on the built-in client now, by name"),
});

export type DownloadclientsClientCard = zod.input<typeof DownloadclientsClientCard>;
export type DownloadclientsClientCardOutput = zod.output<typeof DownloadclientsClientCard>;

export const downloadclientsClientEditAddressMax = 2048;

export const downloadclientsClientEditApiKeyMax = 1024;

export const downloadclientsClientEditClientFoldersMax = 50;

export const downloadclientsClientEditFolderMax = 4096;

export const downloadclientsClientEditLabelMax = 100;

export const downloadclientsClientEditNameMax = 100;

export const downloadclientsClientEditPasswordMax = 1024;

export const downloadclientsClientEditUsernameMax = 256;

export const DownloadclientsClientEdit = zod.object({
  address: zod.string().min(1).max(downloadclientsClientEditAddressMax).exactOptional(),
  apiKey: zod
    .string()
    .max(downloadclientsClientEditApiKeyMax)
    .exactOptional()
    .describe("Write-only; empty keeps the saved one"),
  checkEvery: zod.int().nullish().describe("Seconds; null resets it to its default"),
  clientFolders: zod
    .array(DownloadclientsClientFolder)
    .max(downloadclientsClientEditClientFoldersMax)
    .exactOptional(),
  daemon: zod
    .union([DownloadclientsDaemon, zod.null()])
    .exactOptional()
    .describe("Null when Deluge has only one daemon"),
  folder: zod
    .string()
    .max(downloadclientsClientEditFolderMax)
    .exactOptional()
    .describe("Empty for the client's default"),
  importDelay: zod.int().nullish().describe("Seconds; null resets it to its default"),
  kind: zod.enum(["qbittorrent", "transmission", "deluge", "rtorrent"]).exactOptional(),
  label: zod.string().min(1).max(downloadclientsClientEditLabelMax).exactOptional(),
  name: zod
    .string()
    .max(downloadclientsClientEditNameMax)
    .exactOptional()
    .describe("Empty for the kind's name"),
  nodeId: zod
    .uuid()
    .exactOptional()
    .describe("Another Node with the Downloading Role; a client with Torrents can't move"),
  on: zod.boolean().exactOptional(),
  password: zod
    .string()
    .max(downloadclientsClientEditPasswordMax)
    .exactOptional()
    .describe("Write-only; empty keeps the saved one"),
  username: zod
    .string()
    .max(downloadclientsClientEditUsernameMax)
    .exactOptional()
    .describe("Empty when the client has no sign-in"),
});

export type DownloadclientsClientEdit = zod.input<typeof DownloadclientsClientEdit>;
export type DownloadclientsClientEditOutput = zod.output<typeof DownloadclientsClientEdit>;

export const DownloadclientsClientsChanged = zod.object({
  clientIds: zod
    .array(zod.string())
    .describe("The external clients whose settings or state changed"),
  nodeIds: zod.array(zod.string()).describe("The Nodes whose card or settings changed"),
});

export type DownloadclientsClientsChanged = zod.input<typeof DownloadclientsClientsChanged>;
export type DownloadclientsClientsChangedOutput = zod.output<typeof DownloadclientsClientsChanged>;

export const DownloadclientsKind = zod.object({
  actions: zod.array(zod.enum(["pause", "resume", "recheck", "announce"])),
  apiKey: zod
    .boolean()
    .describe("It may sign in with an API key in place of the username and password"),
  daemon: zod.boolean().describe("Its web UI connects to a daemon the Admin may choose"),
  deletesData: zod.boolean().describe("Removing a torrent in this client also deletes its data"),
  floor: zod.string().describe("The oldest version SlipStream supports, such as 4.0"),
  kind: zod.enum(["qbittorrent", "transmission", "deluge", "rtorrent"]),
  label: zod
    .enum(["any", "no_comma", "lower_word"])
    .describe("Which labels it takes: lower_word is a-z, 0-9, _ and - only"),
  name: zod.string().describe("The product's name, a new client's name by default"),
  password: zod.enum(["none", "optional", "required"]),
  path: zod
    .string()
    .describe("The path used when the address has none; empty for a kind with no usual path"),
  username: zod.enum(["none", "optional", "required"]),
});

export type DownloadclientsKind = zod.input<typeof DownloadclientsKind>;
export type DownloadclientsKindOutput = zod.output<typeof DownloadclientsKind>;

export const DownloadclientsThresholds = zod.object({
  clientErrorFail: SettingDurationField,
  faultStall: SettingDurationField,
  metadataWait: SettingDurationField,
  unregisteredGap: SettingDurationField,
});

export type DownloadclientsThresholds = zod.input<typeof DownloadclientsThresholds>;
export type DownloadclientsThresholdsOutput = zod.output<typeof DownloadclientsThresholds>;

export const DownloadclientsClientsList = zod.object({
  cards: zod
    .array(DownloadclientsClientCard)
    .describe("Each Node assigned Downloading or draining it, in Node order"),
  kinds: zod
    .array(DownloadclientsKind)
    .describe("The kinds of external client, in the order the form offers them"),
  orphans: zod
    .array(DownloadclientsExternalClient)
    .describe(
      "External clients on Nodes that no longer serve Downloading, which can only be deleted",
    ),
  thresholds: DownloadclientsThresholds,
});

export type DownloadclientsClientsList = zod.input<typeof DownloadclientsClientsList>;
export type DownloadclientsClientsListOutput = zod.output<typeof DownloadclientsClientsList>;

export const downloadclientsNodeCountTorrentsMin = 0;

export const DownloadclientsNodeCount = zod.object({
  nodeId: zod.uuid(),
  torrents: zod.int().min(downloadclientsNodeCountTorrentsMin),
});

export type DownloadclientsNodeCount = zod.input<typeof DownloadclientsNodeCount>;
export type DownloadclientsNodeCountOutput = zod.output<typeof DownloadclientsNodeCount>;

export const downloadclientsStateCountTorrentsMin = 0;

export const DownloadclientsStateCount = zod.object({
  state: zod.enum([
    "removing",
    "failed",
    "tracker-error",
    "paused",
    "checking",
    "queued",
    "stalled",
    "downloading",
    "seeding",
  ]),
  torrents: zod.int().min(downloadclientsStateCountTorrentsMin),
});

export type DownloadclientsStateCount = zod.input<typeof DownloadclientsStateCount>;
export type DownloadclientsStateCountOutput = zod.output<typeof DownloadclientsStateCount>;

export const downloadclientsTabCountTorrentsMin = 0;

export const DownloadclientsTabCount = zod.object({
  tab: zod.enum(["downloading", "seeding", "problems", "goal-met", "all"]),
  torrents: zod.int().min(downloadclientsTabCountTorrentsMin),
});

export type DownloadclientsTabCount = zod.input<typeof DownloadclientsTabCount>;
export type DownloadclientsTabCountOutput = zod.output<typeof DownloadclientsTabCount>;

export const DownloadclientsCounts = zod.object({
  byNode: zod.array(DownloadclientsNodeCount).describe("Each Node holding any, in Node order"),
  byState: zod.array(DownloadclientsStateCount).describe("Each state, in order of precedence"),
  byTab: zod.array(DownloadclientsTabCount).describe("Each tab, in the view's order"),
});

export type DownloadclientsCounts = zod.input<typeof DownloadclientsCounts>;
export type DownloadclientsCountsOutput = zod.output<typeof DownloadclientsCounts>;

export const DownloadclientsFault = zod.object({
  at: zod.iso.datetime({ offset: true }),
  kind: zod.enum(["engine_error", "unregistered", "no_payload"]),
  sentence: zod.string().describe("The fault, as a sentence"),
});

export type DownloadclientsFault = zod.input<typeof DownloadclientsFault>;
export type DownloadclientsFaultOutput = zod.output<typeof DownloadclientsFault>;

export const downloadclientsFileDetailDoneMin = 0;

export const downloadclientsFileDetailIndexMin = 0;

export const downloadclientsFileDetailSizeMin = 0;

export const DownloadclientsFileDetail = zod.object({
  done: zod
    .int()
    .min(downloadclientsFileDetailDoneMin)
    .exactOptional()
    .describe("Bytes done, absent while unknown"),
  index: zod.int().min(downloadclientsFileDetailIndexMin),
  items: zod
    .array(zod.uuid())
    .describe("The Items it filled once a Grab imported it, in order; empty before"),
  path: zod.string().describe("Under the save folder, with / between folders"),
  size: zod.int().min(downloadclientsFileDetailSizeMin),
});

export type DownloadclientsFileDetail = zod.input<typeof DownloadclientsFileDetail>;
export type DownloadclientsFileDetailOutput = zod.output<typeof DownloadclientsFileDetail>;

export const DownloadclientsMissingTorrent = zod.object({
  name: zod.string(),
  torrentId: zod.uuid(),
});

export type DownloadclientsMissingTorrent = zod.input<typeof DownloadclientsMissingTorrent>;
export type DownloadclientsMissingTorrentOutput = zod.output<typeof DownloadclientsMissingTorrent>;

export const DownloadclientsFilesMissing = zod.object({
  count: zod.int().min(1).describe("The torrents whose files the new Node didn't find"),
  first: zod
    .array(DownloadclientsMissingTorrent)
    .describe("The first 20 of them, in the order SlipStream added them"),
});

export type DownloadclientsFilesMissing = zod.input<typeof DownloadclientsFilesMissing>;
export type DownloadclientsFilesMissingOutput = zod.output<typeof DownloadclientsFilesMissing>;

export const DownloadclientsLiveRow = zod.object({
  done: zod.int().describe("Bytes downloaded"),
  downBps: zod.int().describe("Payload bytes a second it downloads"),
  id: zod.uuid(),
  peers: zod.int(),
  seeds: zod.int(),
  upBps: zod.int().describe("Payload bytes a second it uploads"),
  wanted: zod.int().describe("Bytes its selected files hold"),
});

export type DownloadclientsLiveRow = zod.input<typeof DownloadclientsLiveRow>;
export type DownloadclientsLiveRowOutput = zod.output<typeof DownloadclientsLiveRow>;

export const DownloadclientsLiveTick = zod.object({
  at: zod.iso.datetime({ offset: true }),
  downloads: DownloadclientsAggregate,
  rows: zod
    .array(DownloadclientsLiveRow)
    .describe("The Torrents whose rates, progress or peers moved"),
});

export type DownloadclientsLiveTick = zod.input<typeof DownloadclientsLiveTick>;
export type DownloadclientsLiveTickOutput = zod.output<typeof DownloadclientsLiveTick>;

export const downloadclientsNewClientAddressMax = 2048;

export const downloadclientsNewClientApiKeyMax = 1024;

export const downloadclientsNewClientClientFoldersMax = 50;

export const downloadclientsNewClientFolderMax = 4096;

export const downloadclientsNewClientLabelMax = 100;

export const downloadclientsNewClientNameMax = 100;

export const downloadclientsNewClientPasswordMax = 1024;

export const downloadclientsNewClientUsernameMax = 256;

export const DownloadclientsNewClient = zod.object({
  address: zod
    .string()
    .min(1)
    .max(downloadclientsNewClientAddressMax)
    .describe(
      "The client's whole address, such as http://localhost:9091/transmission/rpc; with no path it takes the kind's usual one",
    ),
  apiKey: zod
    .string()
    .max(downloadclientsNewClientApiKeyMax)
    .exactOptional()
    .describe("qBittorrent 5.2 and later. Write-only"),
  checkEvery: zod.int().exactOptional().describe("Seconds; absent for the default"),
  clientFolders: zod
    .array(DownloadclientsClientFolder)
    .max(downloadclientsNewClientClientFoldersMax)
    .nullish(),
  daemon: DownloadclientsDaemon.exactOptional().describe(
    "Deluge's daemon; absent for the only one",
  ),
  folder: zod
    .string()
    .max(downloadclientsNewClientFolderMax)
    .exactOptional()
    .describe("The download folder as the client sees it; absent for the client's default"),
  importDelay: zod.int().exactOptional().describe("Seconds; absent for the default"),
  kind: zod.enum(["qbittorrent", "transmission", "deluge", "rtorrent"]),
  label: zod
    .string()
    .max(downloadclientsNewClientLabelMax)
    .exactOptional()
    .describe("Defaults to slipstream"),
  name: zod
    .string()
    .max(downloadclientsNewClientNameMax)
    .exactOptional()
    .describe("Defaults to the kind's name, such as Transmission"),
  nodeId: zod.uuid().describe("A Node with the Downloading Role"),
  on: zod.boolean().exactOptional().describe("Defaults to true"),
  password: zod
    .string()
    .max(downloadclientsNewClientPasswordMax)
    .exactOptional()
    .describe("Write-only"),
  username: zod.string().max(downloadclientsNewClientUsernameMax).exactOptional(),
});

export type DownloadclientsNewClient = zod.input<typeof DownloadclientsNewClient>;
export type DownloadclientsNewClientOutput = zod.output<typeof DownloadclientsNewClient>;

export const downloadclientsNodeTorrentsDownloadingMin = 0;

export const downloadclientsNodeTorrentsFailuresMin = 0;

export const downloadclientsNodeTorrentsSeedingMin = 0;

export const downloadclientsNodeTorrentsTorrentsMin = 0;

export const downloadclientsNodeTorrentsWarningsMin = 0;

export const DownloadclientsNodeTorrents = zod.object({
  downloading: zod.int().min(downloadclientsNodeTorrentsDownloadingMin),
  failures: zod.int().min(downloadclientsNodeTorrentsFailuresMin),
  nodeId: zod.uuid(),
  seeding: zod.int().min(downloadclientsNodeTorrentsSeedingMin),
  torrents: zod
    .int()
    .min(downloadclientsNodeTorrentsTorrentsMin)
    .describe("Every Torrent it holds, paused, queued and complete ones too"),
  warnings: zod.int().min(downloadclientsNodeTorrentsWarningsMin),
});

export type DownloadclientsNodeTorrents = zod.input<typeof DownloadclientsNodeTorrents>;
export type DownloadclientsNodeTorrentsOutput = zod.output<typeof DownloadclientsNodeTorrents>;

export const DownloadclientsNodeTorrentsList = zod.object({
  nodes: zod.array(DownloadclientsNodeTorrents).describe("One per Downloading Node, in Node order"),
});

export type DownloadclientsNodeTorrentsList = zod.input<typeof DownloadclientsNodeTorrentsList>;
export type DownloadclientsNodeTorrentsListOutput = zod.output<
  typeof DownloadclientsNodeTorrentsList
>;

export const downloadclientsRatioLaneValueMin = 0;

export const DownloadclientsRatioLane = zod.object({
  goal: zod
    .number()
    .exactOptional()
    .describe("The goal's ratio, absent when the goal doesn't count ratio"),
  rule: zod
    .number()
    .exactOptional()
    .describe("The rule's ratio, absent when the rule doesn't count ratio"),
  value: zod.number().min(downloadclientsRatioLaneValueMin),
});

export type DownloadclientsRatioLane = zod.input<typeof DownloadclientsRatioLane>;
export type DownloadclientsRatioLaneOutput = zod.output<typeof DownloadclientsRatioLane>;

export const downloadclientsRetriedFoundMin = 0;

export const DownloadclientsRetried = zod.object({
  at: zod.iso.datetime({ offset: true }),
  found: zod
    .int()
    .min(downloadclientsRetriedFoundMin)
    .exactOptional()
    .describe(
      "The bytes its check found, absent until its Node checked; all of size means it seeds again",
    ),
});

export type DownloadclientsRetried = zod.input<typeof DownloadclientsRetried>;
export type DownloadclientsRetriedOutput = zod.output<typeof DownloadclientsRetried>;

export const downloadclientsTimeLaneGoalMin = 0;

export const downloadclientsTimeLaneMarginMin = 0;

export const downloadclientsTimeLaneRuleMin = 0;

export const downloadclientsTimeLaneValueMin = 0;

export const DownloadclientsTimeLane = zod.object({
  goal: zod
    .int()
    .min(downloadclientsTimeLaneGoalMin)
    .exactOptional()
    .describe("Seconds the goal needs, absent when the goal doesn't count seeding time"),
  margin: zod
    .int()
    .min(downloadclientsTimeLaneMarginMin)
    .exactOptional()
    .describe(
      "Seconds of the margin the rule's mark includes, absent when the rule doesn't count seeding time",
    ),
  rule: zod
    .int()
    .min(downloadclientsTimeLaneRuleMin)
    .exactOptional()
    .describe(
      "Seconds the rule needs plus the margin, absent when the rule doesn't count seeding time",
    ),
  value: zod
    .int()
    .min(downloadclientsTimeLaneValueMin)
    .describe(
      "Seconds of seeding the goal counts: the Tracker's count for a private torrent, the torrent client's for a public one",
    ),
});

export type DownloadclientsTimeLane = zod.input<typeof DownloadclientsTimeLane>;
export type DownloadclientsTimeLaneOutput = zod.output<typeof DownloadclientsTimeLane>;

export const DownloadclientsSeedingView = zod.object({
  action: zod
    .enum(["pause", "remove", "remove-delete"])
    .exactOptional()
    .describe("What its goal does once met, absent for a forever goal"),
  atRisk: zod
    .enum(["no", "yes", "unknown"])
    .describe(
      "Whether a torrent that needs more seeding is at risk of a hit and run: yes while no copy of it announces as a seeder, unknown while every copy's Node is offline",
    ),
  clears: zod
    .enum(["none", "time", "ratio", "either", "both"])
    .describe("What meets the rule in force, or none while no rule is known"),
  combine: zod
    .enum(["first", "both", "forever"])
    .describe(
      "How its goal's ratio and seeding time combine. A forever goal seeds until an Admin removes it",
    ),
  endless: zod
    .enum(["none", "forever", "resumed", "no-tracker", "no-rule", "partial"])
    .describe("Why its goal never acts on it, or none while its goal can act"),
  goalMet: zod.boolean().describe("Its seeding goal is met and its Tracker's seeding rule is met"),
  owes: DownloadclientsOwes.exactOptional().describe(
    "What it still needs to meet its Tracker's rule and the margin, absent unless it needs more seeding under a known rule",
  ),
  ratio: DownloadclientsRatioLane,
  state: zod
    .enum(["none", "owing", "met", "missed", "released"])
    .describe(
      "Its hit and run window's state, or none while no Tracker needs more seeding from it",
    ),
  time: DownloadclientsTimeLane,
});

export type DownloadclientsSeedingView = zod.input<typeof DownloadclientsSeedingView>;
export type DownloadclientsSeedingViewOutput = zod.output<typeof DownloadclientsSeedingView>;

export const DownloadclientsSettings = zod.object({
  activeChecks: SettingCountField,
  activeDownloads: SettingCountField,
  connections: SettingCountField,
  dht: SettingSwitchField,
  downloadLimit: SettingRateField,
  grabsTo: zod
    .uuid()
    .nullable()
    .describe("The external client the Node's new Grabs go to; null for its built-in client"),
  stalledAfter: SettingDurationField,
  uploadLimit: SettingRateField,
  utp: SettingSwitchField,
});

export type DownloadclientsSettings = zod.input<typeof DownloadclientsSettings>;
export type DownloadclientsSettingsOutput = zod.output<typeof DownloadclientsSettings>;

export const DownloadclientsSettingsPatch = zod.object({
  activeChecks: zod.int().nullish().describe("null resets it to its default"),
  activeDownloads: zod.int().nullish().describe("0 for no limit; null resets it to its default"),
  connections: zod.int().nullish().describe("null resets it to its default"),
  dht: zod
    .boolean()
    .nullish()
    .describe(
      "Whether the client runs the DHT, which public torrents use to find peers; null resets it to its default",
    ),
  downloadLimit: zod
    .int()
    .nullish()
    .describe("Bytes a second, 0 for no limit; null resets it to its default"),
  grabsTo: zod
    .uuid()
    .nullish()
    .describe(
      "One of the Node's on external clients, which Grabs for Works whose library root is on the Node go to; null for its built-in client",
    ),
  stalledAfter: zod.int().nullish().describe("Seconds; null resets it to its default"),
  uploadLimit: zod
    .int()
    .nullish()
    .describe("Bytes a second, 0 for no limit; null resets it to its default"),
  utp: zod.boolean().nullish().describe("null resets it to its default"),
});

export type DownloadclientsSettingsPatch = zod.input<typeof DownloadclientsSettingsPatch>;
export type DownloadclientsSettingsPatchOutput = zod.output<typeof DownloadclientsSettingsPatch>;

export const DownloadclientsTestReport = zod.object({
  daemons: zod
    .array(DownloadclientsDaemon)
    .describe("The daemons Deluge's web UI lists; empty for every other kind"),
  nodeFolder: zod.string().describe("The download folder as the Node sees it"),
  product: zod.string().describe("The product's name as it responded, such as Transmission"),
  version: zod.string().describe("Such as 4.1.1"),
  warnings: zod
    .array(zod.string())
    .describe("What could go wrong with these settings, as sentences"),
});

export type DownloadclientsTestReport = zod.input<typeof DownloadclientsTestReport>;
export type DownloadclientsTestReportOutput = zod.output<typeof DownloadclientsTestReport>;

export const DownloadclientsThresholdsPatch = zod.object({
  clientErrorFail: zod
    .int()
    .nullish()
    .describe(
      "Seconds an external client reports an error on a Torrent before its Grab fails; null resets it to its default",
    ),
  faultStall: zod.int().nullish().describe("Seconds; null resets it to its default"),
  metadataWait: zod
    .int()
    .nullish()
    .describe(
      "Seconds a magnet link's metadata search runs before its Grab fails; null resets it to its default",
    ),
  unregisteredGap: zod.int().nullish().describe("Seconds; null resets it to its default"),
});

export type DownloadclientsThresholdsPatch = zod.input<typeof DownloadclientsThresholdsPatch>;
export type DownloadclientsThresholdsPatchOutput = zod.output<
  typeof DownloadclientsThresholdsPatch
>;

export const DownloadclientsTrackerCell = zod.object({
  host: zod.string().describe("Empty when its trackers are unknown"),
  message: zod
    .string()
    .exactOptional()
    .describe("The tracker's failure reason or warning, verbatim"),
  retryAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it tries a failing tracker again"),
  status: zod.enum(["working", "updating", "error", "unregistered", "not_contacted"]),
});

export type DownloadclientsTrackerCell = zod.input<typeof DownloadclientsTrackerCell>;
export type DownloadclientsTrackerCellOutput = zod.output<typeof DownloadclientsTrackerCell>;

export const DownloadclientsTorrentGrab = zod.object({
  id: zod.uuid(),
  release: zod.string(),
  stage: zod
    .enum(["downloading", "importing", "waiting", "imported", "failed"])
    .describe("waiting: a file of its Import waits for the Admin and none is sending or placing"),
  workId: zod.uuid(),
});

export type DownloadclientsTorrentGrab = zod.input<typeof DownloadclientsTorrentGrab>;
export type DownloadclientsTorrentGrabOutput = zod.output<typeof DownloadclientsTorrentGrab>;

export const DownloadclientsTorrentMove = zod.object({
  batchId: zod.uuid(),
  phase: zod.enum(["queued", "transfer", "place", "switch", "failed"]),
  toNodeId: zod.uuid(),
  toNodeName: zod.string(),
  unitId: zod.uuid(),
  waiting: zod
    .enum([
      "pair_busy",
      "low_priority",
      "node_offline",
      "no_route",
      "space",
      "renames",
      "downloading",
      "importing",
      "open_files",
      "playing",
      "media_servers",
      "guard",
      "linked_torrent",
      "reconciling",
    ])
    .exactOptional()
    .describe("What it waits for; absent while it waits for nothing"),
  words: zod.string().describe("What it does now, such as Copying to den"),
});

export type DownloadclientsTorrentMove = zod.input<typeof DownloadclientsTorrentMove>;
export type DownloadclientsTorrentMoveOutput = zod.output<typeof DownloadclientsTorrentMove>;

export const downloadclientsTrackerDetailLeechersMin = 0;

export const downloadclientsTrackerDetailMinIntervalSecondsMin = 0;

export const downloadclientsTrackerDetailSeedersMin = 0;

export const downloadclientsTrackerDetailTierMin = 0;

export const DownloadclientsTrackerDetail = zod.object({
  acceptsAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("The earliest it accepts an announce, set while live"),
  answeredAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it last responded, set while live"),
  leechers: zod
    .int()
    .min(downloadclientsTrackerDetailLeechersMin)
    .exactOptional()
    .describe(
      "The leechers its last announce response counted, set while live and the response carried a count",
    ),
  message: zod
    .string()
    .exactOptional()
    .describe("The tracker's failure reason or warning, verbatim"),
  minIntervalSeconds: zod
    .int()
    .min(downloadclientsTrackerDetailMinIntervalSecondsMin)
    .exactOptional()
    .describe("The tracker's minimum announce interval that SlipStream follows, set while live"),
  nextAnnounce: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When its next announce is due, set while live"),
  retryAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it tries a failing tracker again, from the last report"),
  seeders: zod
    .int()
    .min(downloadclientsTrackerDetailSeedersMin)
    .exactOptional()
    .describe(
      "The seeders its last announce response counted, set while live and the response carried a count",
    ),
  status: zod.enum(["working", "updating", "error", "unregistered", "not_contacted"]),
  tier: zod.int().min(downloadclientsTrackerDetailTierMin),
  url: zod.string().describe("With its passkey hidden"),
});

export type DownloadclientsTrackerDetail = zod.input<typeof DownloadclientsTrackerDetail>;
export type DownloadclientsTrackerDetailOutput = zod.output<typeof DownloadclientsTrackerDetail>;

export const downloadclientsTorrentDetailActiveSecondsMin = 0;

export const downloadclientsTorrentDetailDoneMin = 0;

export const downloadclientsTorrentDetailDownloadedMin = 0;

export const downloadclientsTorrentDetailQueuePositionMin = 0;

export const downloadclientsTorrentDetailRatioMin = 0;

export const downloadclientsTorrentDetailSeedingSecondsMin = 0;

export const downloadclientsTorrentDetailSizeMin = 0;

export const downloadclientsTorrentDetailUploadedMin = 0;

export const DownloadclientsTorrentDetail = zod.object({
  activeSeconds: zod
    .int()
    .min(downloadclientsTorrentDetailActiveSecondsMin)
    .describe("All-time seconds it ran"),
  addedAt: zod.iso.datetime({ offset: true }),
  announce: DownloadclientsTrackerCell.exactOptional().describe(
    "Absent when its .torrent lists no tracker",
  ),
  announceAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("The earliest time every tracker allows another announce, set while live"),
  attached: zod
    .boolean()
    .exactOptional()
    .describe(
      "It was in its external client before SlipStream attached to it, so removing it only stops tracking it",
    ),
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("Its external client; absent for its Node's built-in client"),
  clientKind: zod
    .enum(["qbittorrent", "transmission", "deluge", "rtorrent"])
    .exactOptional()
    .describe("Its external client's kind"),
  clientName: zod.string().exactOptional().describe("Its external client's name"),
  contentType: zod.string().describe("The Content Type it was first grabbed for"),
  deleteFiles: zod
    .boolean()
    .describe(
      "A remove may delete its download copy; false when removing it only stops tracking it, attached or in an off client",
    ),
  done: zod
    .int()
    .min(downloadclientsTorrentDetailDoneMin)
    .describe("Bytes done as its Node last reported them; torrents.live carries the live figure"),
  downloaded: zod
    .int()
    .min(downloadclientsTorrentDetailDownloadedMin)
    .describe("All-time bytes downloaded"),
  edition: zod.string().exactOptional().describe("Its newest Grab's Edition"),
  error: zod
    .string()
    .exactOptional()
    .describe(
      "The engine's error message for the failure, or an external client's own words for its error",
    ),
  fault: DownloadclientsFault.exactOptional().describe(
    "The fault found in the release itself, once there is one",
  ),
  files: zod.array(DownloadclientsFileDetail).describe("In its metainfo's order"),
  grabs: zod.array(DownloadclientsTorrentGrab).describe("The Grabs that used it, newest first"),
  held: zod
    .boolean()
    .describe(
      "A Grab that hasn't finished holds it, so Mark failed can put its Release on the Blocklist",
    ),
  hold: zod
    .enum([
      "wanted",
      "window",
      "disk_full",
      "slot",
      "check_slot",
      "disk_guard",
      "draining",
      "controller",
      "client_error",
    ])
    .exactOptional()
    .describe(
      "Why its Node holds it back, as its Node last reported; client_error is an external client's own error, in error",
    ),
  id: zod.uuid(),
  importAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When a finished external torrent imports, set while its client's Import delay runs"),
  infoHash: zod.string().describe("The v1 info hash in hex"),
  lastKnown: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When its Node last reported it, set while the row is stale for lastKnownCause"),
  lastKnownCause: zod
    .enum(["node", "client", "off"])
    .exactOptional()
    .describe(
      "Why the row shows its last report: its Node isn't connected, its external client isn't responding or refused the sign-in, or its external client is off",
    ),
  live: zod
    .boolean()
    .describe(
      "Its Node responded, so trackers and files are live. Otherwise they are from its last report",
    ),
  move: zod
    .union([DownloadclientsTorrentMove, zod.null()])
    .describe("Its Move in flight, or failed with its copy kept; null for none"),
  name: zod
    .string()
    .describe("The release's name in its metainfo, shown for a Torrent whose Work was deleted"),
  nodeId: zod.uuid(),
  pending: zod
    .enum(["pause", "resume"])
    .exactOptional()
    .describe("An Admin's pause or resume its Node hasn't applied yet"),
  pieceSize: zod.int().min(1).describe("Bytes"),
  private: zod.boolean(),
  quality: zod
    .enum([
      "sdtv",
      "dvd",
      "webrip-480p",
      "hdtv-720p",
      "webrip-720p",
      "webdl-720p",
      "bluray-720p",
      "hdtv-1080p",
      "webrip-1080p",
      "webdl-1080p",
      "bluray-1080p",
      "remux-1080p",
      "hdtv-2160p",
      "webrip-2160p",
      "webdl-2160p",
      "bluray-2160p",
      "remux-2160p",
      "cam",
    ])
    .exactOptional()
    .describe("The quality its newest Grab's release title names"),
  queuePosition: zod
    .int()
    .min(downloadclientsTorrentDetailQueuePositionMin)
    .exactOptional()
    .describe("Its place, from 1, among its Node's downloads waiting for a slot"),
  ratio: zod
    .number()
    .min(downloadclientsTorrentDetailRatioMin)
    .describe("Uploaded over the larger of downloaded and size"),
  retry: DownloadclientsRetried.exactOptional().describe("Its last Retry, absent before one"),
  retryable: zod
    .boolean()
    .describe(
      "It failed in its Node's built-in client after it completed, so retry can check its files again",
    ),
  saveFolder: zod
    .string()
    .exactOptional()
    .describe("Where its Node keeps it, absent until its Node reports it"),
  seeding: zod
    .union([DownloadclientsSeedingView, zod.null()])
    .describe(
      "Its seeding against its Tracker's rule and its seeding goal, null in an external client, whose own limits govern its seeding",
    ),
  seedingSeconds: zod
    .int()
    .min(downloadclientsTorrentDetailSeedingSecondsMin)
    .describe("All-time seconds seeded"),
  severity: zod.enum(["none", "warning", "failure"]),
  size: zod.int().min(downloadclientsTorrentDetailSizeMin).describe("Bytes wanted"),
  state: zod.enum([
    "removing",
    "failed",
    "tracker-error",
    "paused",
    "checking",
    "queued",
    "stalled",
    "downloading",
    "seeding",
  ]),
  stoppedAtLimit: zod
    .boolean()
    .exactOptional()
    .describe("Its external client stopped it at its seeding limit"),
  tabs: zod
    .array(zod.enum(["downloading", "seeding", "problems", "goal-met", "all"]))
    .describe("The Torrents view's tabs it shows under"),
  tracker: zod
    .union([DownloadclientsTrackerRef, zod.null()])
    .describe(
      "The Tracker its first Grab's Release reached, null when none did or it is in an external client",
    ),
  trackers: zod.array(DownloadclientsTrackerDetail).describe("In its metainfo's order"),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it starts after its trackers allow another announce, or resumes after a check"),
  uploaded: zod
    .int()
    .min(downloadclientsTorrentDetailUploadedMin)
    .describe("All-time bytes uploaded"),
  workId: zod
    .uuid()
    .exactOptional()
    .describe("Its newest Grab's Work, absent once no Grab is left"),
});

export type DownloadclientsTorrentDetail = zod.input<typeof DownloadclientsTorrentDetail>;
export type DownloadclientsTorrentDetailOutput = zod.output<typeof DownloadclientsTorrentDetail>;

export const downloadclientsTorrentRowDoneMin = 0;

export const downloadclientsTorrentRowQueuePositionMin = 0;

export const downloadclientsTorrentRowRatioMin = 0;

export const downloadclientsTorrentRowSeedingSecondsMin = 0;

export const downloadclientsTorrentRowSizeMin = 0;

export const downloadclientsTorrentRowUploadedMin = 0;

export const DownloadclientsTorrentRow = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  announce: DownloadclientsTrackerCell.exactOptional().describe(
    "Absent when its .torrent lists no tracker",
  ),
  attached: zod
    .boolean()
    .exactOptional()
    .describe(
      "It was in its external client before SlipStream attached to it, so removing it only stops tracking it",
    ),
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("Its external client; absent for its Node's built-in client"),
  clientKind: zod
    .enum(["qbittorrent", "transmission", "deluge", "rtorrent"])
    .exactOptional()
    .describe("Its external client's kind"),
  clientName: zod.string().exactOptional().describe("Its external client's name"),
  contentType: zod.string().describe("The Content Type it was first grabbed for"),
  deleteFiles: zod
    .boolean()
    .describe(
      "A remove may delete its download copy; false when removing it only stops tracking it, attached or in an off client",
    ),
  done: zod
    .int()
    .min(downloadclientsTorrentRowDoneMin)
    .describe("Bytes done as its Node last reported them; torrents.live carries the live figure"),
  edition: zod.string().exactOptional().describe("Its newest Grab's Edition"),
  error: zod
    .string()
    .exactOptional()
    .describe(
      "The engine's error message for the failure, or an external client's own words for its error",
    ),
  fault: DownloadclientsFault.exactOptional().describe(
    "The fault found in the release itself, once there is one",
  ),
  held: zod
    .boolean()
    .describe(
      "A Grab that hasn't finished holds it, so Mark failed can put its Release on the Blocklist",
    ),
  hold: zod
    .enum([
      "wanted",
      "window",
      "disk_full",
      "slot",
      "check_slot",
      "disk_guard",
      "draining",
      "controller",
      "client_error",
    ])
    .exactOptional()
    .describe(
      "Why its Node holds it back, as its Node last reported; client_error is an external client's own error, in error",
    ),
  id: zod.uuid(),
  importAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When a finished external torrent imports, set while its client's Import delay runs"),
  lastKnown: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When its Node last reported it, set while the row is stale for lastKnownCause"),
  lastKnownCause: zod
    .enum(["node", "client", "off"])
    .exactOptional()
    .describe(
      "Why the row shows its last report: its Node isn't connected, its external client isn't responding or refused the sign-in, or its external client is off",
    ),
  move: zod
    .union([DownloadclientsTorrentMove, zod.null()])
    .describe("Its Move in flight, or failed with its copy kept; null for none"),
  name: zod
    .string()
    .describe("The release's name in its metainfo, shown for a Torrent whose Work was deleted"),
  nodeId: zod.uuid(),
  pending: zod
    .enum(["pause", "resume"])
    .exactOptional()
    .describe("An Admin's pause or resume its Node hasn't applied yet"),
  quality: zod
    .enum([
      "sdtv",
      "dvd",
      "webrip-480p",
      "hdtv-720p",
      "webrip-720p",
      "webdl-720p",
      "bluray-720p",
      "hdtv-1080p",
      "webrip-1080p",
      "webdl-1080p",
      "bluray-1080p",
      "remux-1080p",
      "hdtv-2160p",
      "webrip-2160p",
      "webdl-2160p",
      "bluray-2160p",
      "remux-2160p",
      "cam",
    ])
    .exactOptional()
    .describe("The quality its newest Grab's release title names"),
  queuePosition: zod
    .int()
    .min(downloadclientsTorrentRowQueuePositionMin)
    .exactOptional()
    .describe("Its place, from 1, among its Node's downloads waiting for a slot"),
  ratio: zod
    .number()
    .min(downloadclientsTorrentRowRatioMin)
    .describe("Uploaded over the larger of downloaded and size"),
  retry: DownloadclientsRetried.exactOptional().describe("Its last Retry, absent before one"),
  retryable: zod
    .boolean()
    .describe(
      "It failed in its Node's built-in client after it completed, so retry can check its files again",
    ),
  seeding: zod
    .union([DownloadclientsSeedingView, zod.null()])
    .describe(
      "Its seeding against its Tracker's rule and its seeding goal, null in an external client, whose own limits govern its seeding",
    ),
  seedingSeconds: zod
    .int()
    .min(downloadclientsTorrentRowSeedingSecondsMin)
    .describe("All-time seconds seeded"),
  severity: zod.enum(["none", "warning", "failure"]),
  size: zod.int().min(downloadclientsTorrentRowSizeMin).describe("Bytes wanted"),
  state: zod.enum([
    "removing",
    "failed",
    "tracker-error",
    "paused",
    "checking",
    "queued",
    "stalled",
    "downloading",
    "seeding",
  ]),
  stoppedAtLimit: zod
    .boolean()
    .exactOptional()
    .describe("Its external client stopped it at its seeding limit"),
  tabs: zod
    .array(zod.enum(["downloading", "seeding", "problems", "goal-met", "all"]))
    .describe("The Torrents view's tabs it shows under"),
  tracker: zod
    .union([DownloadclientsTrackerRef, zod.null()])
    .describe(
      "The Tracker its first Grab's Release reached, null when none did or it is in an external client",
    ),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it starts after its trackers allow another announce, or resumes after a check"),
  uploaded: zod.int().min(downloadclientsTorrentRowUploadedMin).describe("All-time bytes uploaded"),
  workId: zod
    .uuid()
    .exactOptional()
    .describe("Its newest Grab's Work, absent once no Grab is left"),
});

export type DownloadclientsTorrentRow = zod.input<typeof DownloadclientsTorrentRow>;
export type DownloadclientsTorrentRowOutput = zod.output<typeof DownloadclientsTorrentRow>;

export const DownloadclientsTorrentList = zod.object({
  counts: DownloadclientsCounts.describe("Every Torrent live or Removing, whatever the filter"),
  rows: zod.array(DownloadclientsTorrentRow).describe("In the order they were added"),
});

export type DownloadclientsTorrentList = zod.input<typeof DownloadclientsTorrentList>;
export type DownloadclientsTorrentListOutput = zod.output<typeof DownloadclientsTorrentList>;

export const emailChangeInputBodyEmailMax = 254;

export const EmailChangeInputBody = zod.object({
  email: zod.email().max(emailChangeInputBodyEmailMax),
});

export type EmailChangeInputBody = zod.input<typeof EmailChangeInputBody>;
export type EmailChangeInputBodyOutput = zod.output<typeof EmailChangeInputBody>;

export const EngineProgress = zod.object({
  done: zod.int(),
  total: zod.int(),
});

export type EngineProgress = zod.input<typeof EngineProgress>;
export type EngineProgressOutput = zod.output<typeof EngineProgress>;

export const EngineChanged = zod.object({
  progress: EngineProgress.exactOptional(),
  run: zod.string(),
  state: zod.string().exactOptional(),
});

export type EngineChanged = zod.input<typeof EngineChanged>;
export type EngineChangedOutput = zod.output<typeof EngineChanged>;

export const NotificationsEvent = zod.object({
  bellByDefault: zod.boolean(),
  fixed: zod.boolean().describe("Never chosen: a Test is sent only when the Admin asks"),
  group: zod.enum([
    "grabs",
    "imports",
    "library",
    "subtitles",
    "health",
    "backups",
    "moves",
    "conversions",
    "requests",
    "updates",
    "trash",
    "system",
  ]),
  id: zod.string(),
  label: zod.string(),
  onByDefault: zod.boolean().describe("A new connection gets it unless the Admin picks otherwise"),
});

export type NotificationsEvent = zod.input<typeof NotificationsEvent>;
export type NotificationsEventOutput = zod.output<typeof NotificationsEvent>;

export const EventsOutputBody = zod.object({
  events: zod
    .array(NotificationsEvent)
    .describe("Grouped by group, in the order the sheet shows them"),
});

export type EventsOutputBody = zod.input<typeof EventsOutputBody>;
export type EventsOutputBodyOutput = zod.output<typeof EventsOutputBody>;

export const FieldError = zod.object({
  location: zod.string(),
  message: zod.string(),
});

export type FieldError = zod.input<typeof FieldError>;
export type FieldErrorOutput = zod.output<typeof FieldError>;

export const fileNamesInputBodyContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const FileNamesInputBody = zod.object({
  contentType: zod.string().regex(fileNamesInputBodyContentTypeRegExp),
  variant: zod
    .enum(["default", "plex", "jellyfin", "emby"])
    .exactOptional()
    .describe(
      "Whose file names: TRaSH Guides' default or a Media Server's; omitted, the linked Media Servers' kind, Jellyfin's for several kinds, and the default for none",
    ),
});

export type FileNamesInputBody = zod.input<typeof FileNamesInputBody>;
export type FileNamesInputBodyOutput = zod.output<typeof FileNamesInputBody>;

export const FilesAdjusted = zod.object({
  did: ConversionsDid,
  older: zod.boolean().describe("The Target's choices changed since"),
  version: zod.int().min(1).describe("The version of the choices that adjusted it"),
});

export type FilesAdjusted = zod.input<typeof FilesAdjusted>;
export type FilesAdjustedOutput = zod.output<typeof FilesAdjusted>;

export const filesAudioTrackChannelsMin = 0;

export const FilesAudioTrack = zod.object({
  atmos: zod.boolean(),
  channels: zod.int().min(filesAudioTrackChannelsMin),
  codec: zod.string().describe("ffprobe's codec name, such as eac3"),
  default: zod.boolean(),
  language: zod.string().nullable().describe("An ISO 639 code; null when the track names none"),
  layout: zod
    .string()
    .describe("ffprobe's channel layout, such as 5.1(side); empty when it names none"),
  profile: zod
    .string()
    .describe("Such as Dolby Digital Plus + Dolby Atmos; empty when ffprobe names none"),
  title: zod.string().describe("Empty when the track has none"),
});

export type FilesAudioTrack = zod.input<typeof FilesAudioTrack>;
export type FilesAudioTrackOutput = zod.output<typeof FilesAudioTrack>;

export const filesUnreleasedCellCandidatesMin = 0;

export const FilesUnreleasedCell = zod.object({
  candidates: zod
    .int()
    .min(filesUnreleasedCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  itemId: zod.uuid(),
  state: zod.enum(["unreleased"]).describe("Its Item has no release date, or a later one"),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesUnreleasedCell = zod.input<typeof FilesUnreleasedCell>;
export type FilesUnreleasedCellOutput = zod.output<typeof FilesUnreleasedCell>;

export const filesMissingCellCandidatesMin = 0;

export const FilesMissingCell = zod.object({
  candidates: zod
    .int()
    .min(filesMissingCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  itemId: zod.uuid(),
  state: zod.enum(["missing"]),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesMissingCell = zod.input<typeof FilesMissingCell>;
export type FilesMissingCellOutput = zod.output<typeof FilesMissingCell>;

export const filesProbeHeightMin = 0;

export const filesProbeWidthMin = 0;

export const FilesProbe = zod.object({
  height: zod.int().min(filesProbeHeightMin),
  width: zod.int().min(filesProbeWidthMin),
});

export type FilesProbe = zod.input<typeof FilesProbe>;
export type FilesProbeOutput = zod.output<typeof FilesProbe>;

export const filesLibraryFileSizeMin = 0;

export const FilesLibraryFile = zod.object({
  id: zod.uuid(),
  path: zod.string().describe("Relative to its root, / separated"),
  probe: FilesProbe,
  quality: zod.enum([
    "sdtv",
    "dvd",
    "webrip-480p",
    "hdtv-720p",
    "webrip-720p",
    "webdl-720p",
    "bluray-720p",
    "hdtv-1080p",
    "webrip-1080p",
    "webdl-1080p",
    "bluray-1080p",
    "remux-1080p",
    "hdtv-2160p",
    "webrip-2160p",
    "webdl-2160p",
    "bluray-2160p",
    "remux-2160p",
    "cam",
  ]),
  size: zod.int().min(filesLibraryFileSizeMin),
});

export type FilesLibraryFile = zod.input<typeof FilesLibraryFile>;
export type FilesLibraryFileOutput = zod.output<typeof FilesLibraryFile>;

export const FilesStep = zod.enum([
  "fetching",
  "downloading",
  "reading",
  "sending",
  "placing",
  "waiting",
]);

export type FilesStep = zod.input<typeof FilesStep>;
export type FilesStepOutput = zod.output<typeof FilesStep>;

export const filesDownloadingCellCandidatesMin = 0;

export const FilesDownloadingCell = zod.object({
  candidates: zod
    .int()
    .min(filesDownloadingCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  file: zod
    .union([FilesLibraryFile, zod.null()])
    .describe("The file the Grab would replace; null when it replaces none"),
  from: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Grab entered its stage; null with step"),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  grabId: zod.uuid().describe("The latest Grab in flight for it"),
  itemId: zod.uuid(),
  state: zod.enum(["downloading"]).describe("A Grab is in flight for it, fetching included"),
  step: zod
    .union([FilesStep, zod.null()])
    .describe(
      "What the Grab or its Import is doing for this Item at this Target; null until SlipStream reads it",
    ),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Import delay ends, for a download that waits for it; null otherwise"),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesDownloadingCell = zod.input<typeof FilesDownloadingCell>;
export type FilesDownloadingCellOutput = zod.output<typeof FilesDownloadingCell>;

export const FilesCellNode = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type FilesCellNode = zod.input<typeof FilesCellNode>;
export type FilesCellNodeOutput = zod.output<typeof FilesCellNode>;

export const filesConvertingCellCandidatesMin = 0;

export const FilesConvertingCell = zod.object({
  candidates: zod
    .int()
    .min(filesConvertingCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  conversionId: zod.uuid(),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  file: zod
    .union([FilesLibraryFile, zod.null()])
    .describe("The file the made file would replace; null when it replaces none"),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  itemId: zod.uuid(),
  node: zod
    .union([FilesCellNode, zod.null()])
    .describe("The Node it is placed on; null until it is placed"),
  stage: zod.enum([
    "queued",
    "copying",
    "ready",
    "running",
    "paused",
    "checking",
    "returning",
    "landing",
  ]),
  state: zod
    .enum(["converting"])
    .describe(
      "An unfinished Conversion makes its file, and it would otherwise be missing or upgradable",
    ),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesConvertingCell = zod.input<typeof FilesConvertingCell>;
export type FilesConvertingCellOutput = zod.output<typeof FilesConvertingCell>;

export const FilesGrabFailure = zod.object({
  grabId: zod.uuid(),
  kind: zod.enum(["grab"]),
});

export type FilesGrabFailure = zod.input<typeof FilesGrabFailure>;
export type FilesGrabFailureOutput = zod.output<typeof FilesGrabFailure>;

export const FilesConversionFailure = zod.object({
  code: zod
    .enum([
      "encoder",
      "filter",
      "device",
      "crash",
      "stalled",
      "short_output",
      "streams",
      "copy_failed",
      "return_failed",
      "unreadable",
      "container_audio",
      "refused",
    ])
    .describe("The fault"),
  conversionId: zod.uuid(),
  kind: zod.enum(["conversion"]),
});

export type FilesConversionFailure = zod.input<typeof FilesConversionFailure>;
export type FilesConversionFailureOutput = zod.output<typeof FilesConversionFailure>;

export const FilesFailure = zod.discriminatedUnion("kind", [
  FilesGrabFailure,
  FilesConversionFailure,
]);

export type FilesFailure = zod.input<typeof FilesFailure>;
export type FilesFailureOutput = zod.output<typeof FilesFailure>;

export const filesFailedCellCandidatesMin = 0;

export const FilesFailedCell = zod.object({
  candidates: zod
    .int()
    .min(filesFailedCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  cause: FilesFailure.describe("The Grab or the Conversion that failed"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  file: zod
    .union([FilesLibraryFile, zod.null()])
    .describe(
      "The file the Grab or the Conversion would have replaced; null when it replaced none",
    ),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  itemId: zod.uuid(),
  state: zod.enum(["failed"]),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesFailedCell = zod.input<typeof FilesFailedCell>;
export type FilesFailedCellOutput = zod.output<typeof FilesFailedCell>;

export const filesUpgradableCellCandidatesMin = 0;

export const FilesUpgradableCell = zod.object({
  candidates: zod
    .int()
    .min(filesUpgradableCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  file: FilesLibraryFile.describe(
    "The file filling it, short of its Target's cutoff or upgrade-until score",
  ),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  itemId: zod.uuid(),
  state: zod
    .enum(["upgradable"])
    .describe("No Grab is in flight for it. A Grab in flight makes it downloading"),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesUpgradableCell = zod.input<typeof FilesUpgradableCell>;
export type FilesUpgradableCellOutput = zod.output<typeof FilesUpgradableCell>;

export const FilesHeldCell = zod.object({
  from: zod.iso.datetime({ offset: true }).describe("When the Grab entered its stage"),
  grabId: zod.uuid().describe("The Grab in flight for this Item at this Target"),
  step: FilesStep,
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Import delay ends, for a download that waits for it; null otherwise"),
});

export type FilesHeldCell = zod.input<typeof FilesHeldCell>;
export type FilesHeldCellOutput = zod.output<typeof FilesHeldCell>;

export const filesMetCellCandidatesMin = 0;

export const FilesMetCell = zod.object({
  candidates: zod
    .int()
    .min(filesMetCellCandidatesMin)
    .describe("How many Releases it is waiting on; 0 while it waits for none"),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  file: FilesLibraryFile.describe("The file filling it"),
  gone: zod
    .boolean()
    .describe(
      "It has no file because its library file is gone from its root. Only a search an Admin starts searches for it",
    ),
  held: zod
    .union([FilesHeldCell, zod.null()])
    .describe("The Grab in flight for it; null while none is"),
  itemId: zod.uuid(),
  state: zod.enum(["met"]),
  stopped: zod
    .boolean()
    .describe(
      "Failed Grabs stopped SlipStream searching it again at once. Backlog search still searches it",
    ),
  targetId: zod.uuid(),
  targetName: zod.string(),
  waitUntil: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When SlipStream grabs the best Release found for it, unless a better one arrives; null while it waits for none",
    ),
  wanted: zod
    .boolean()
    .describe(
      "Missing, failed or upgradable with no Grab in flight, and its Item monitored, listed and released",
    ),
});

export type FilesMetCell = zod.input<typeof FilesMetCell>;
export type FilesMetCellOutput = zod.output<typeof FilesMetCell>;

export const FilesCell = zod.discriminatedUnion("state", [
  FilesUnreleasedCell,
  FilesMissingCell,
  FilesDownloadingCell,
  FilesConvertingCell,
  FilesFailedCell,
  FilesUpgradableCell,
  FilesMetCell,
]);

export type FilesCell = zod.input<typeof FilesCell>;
export type FilesCellOutput = zod.output<typeof FilesCell>;

export const FilesItemStatus = zod.object({
  itemId: zod.uuid(),
  released: zod.boolean().describe("Its availability date is today or earlier"),
  status: zod
    .union([FilesState, zod.null()])
    .describe(
      "Its first state in the order failed, missing, downloading, converting, upgradable, unreleased, met, across its Targets; null for an Item with no Target",
    ),
});

export type FilesItemStatus = zod.input<typeof FilesItemStatus>;
export type FilesItemStatusOutput = zod.output<typeof FilesItemStatus>;

export const FilesStateCounts = zod.object({
  converting: zod.int().min(1).exactOptional(),
  downloading: zod.int().min(1).exactOptional(),
  failed: zod.int().min(1).exactOptional(),
  met: zod.int().min(1).exactOptional(),
  missing: zod.int().min(1).exactOptional(),
  unreleased: zod.int().min(1).exactOptional(),
  upgradable: zod.int().min(1).exactOptional(),
});

export type FilesStateCounts = zod.input<typeof FilesStateCounts>;
export type FilesStateCountsOutput = zod.output<typeof FilesStateCounts>;

export const filesLevelRollupItemsMin = 0;

export const FilesLevelRollup = zod.object({
  cells: FilesStateCounts.describe("Its monitored Items at each of their Targets, by state"),
  itemStatus: FilesStateCounts.describe(
    "Its monitored Items by status; an Item with no Target isn't counted",
  ),
  items: zod
    .int()
    .min(filesLevelRollupItemsMin)
    .describe("Its monitored Items that its source still lists"),
  levelId: zod.uuid(),
  withdrawn: FilesStateCounts.describe(
    "Its Items that its source no longer lists and that still have a file, at each of their Targets, by state",
  ),
});

export type FilesLevelRollup = zod.input<typeof FilesLevelRollup>;
export type FilesLevelRollupOutput = zod.output<typeof FilesLevelRollup>;

export const FilesFailedNeed = zod.object({
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut these Items need at this Target"),
  grabId: zod.uuid().describe("The Grab that failed"),
  itemIds: zod.array(zod.string()).describe("A run of Items in tree order whose entries match"),
  kind: zod.enum(["failed"]),
  targetId: zod.uuid().describe("The Target whose download failed"),
  waiting: zod
    .array(zod.string())
    .describe(
      "The Targets of the same Items and Edition, still missing, that wait on the failed one",
    ),
});

export type FilesFailedNeed = zod.input<typeof FilesFailedNeed>;
export type FilesFailedNeedOutput = zod.output<typeof FilesFailedNeed>;

export const FilesConversionFailedNeed = zod.object({
  class: zod
    .enum(["run", "source"])
    .describe(
      "run: it failed on every Node it may try; source: its source file can't be converted",
    ),
  code: zod
    .enum([
      "encoder",
      "filter",
      "device",
      "crash",
      "stalled",
      "short_output",
      "streams",
      "copy_failed",
      "return_failed",
      "unreadable",
      "container_audio",
      "refused",
    ])
    .describe("The fault"),
  conversionId: zod.uuid(),
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut these Items need at this Target"),
  itemIds: zod.array(zod.string()).describe("A run of Items in tree order whose entries match"),
  kind: zod.enum(["conversion_failed"]),
  targetId: zod.uuid().describe("The Target whose made file failed"),
  words: zod.string().describe("What failed, where, and for a source fault what to change"),
});

export type FilesConversionFailedNeed = zod.input<typeof FilesConversionFailedNeed>;
export type FilesConversionFailedNeedOutput = zod.output<typeof FilesConversionFailedNeed>;

export const FilesUpgradeNeed = zod.object({
  edition: zod.string().describe("any under any cut, else the key of the cut these Items need"),
  itemIds: zod.array(zod.string()).describe("A run of Items in tree order whose entries match"),
  kind: zod.enum(["upgrade"]),
  upgrades: zod.array(zod.string()).describe("Every upgradable Target of the Items and Edition"),
});

export type FilesUpgradeNeed = zod.input<typeof FilesUpgradeNeed>;
export type FilesUpgradeNeedOutput = zod.output<typeof FilesUpgradeNeed>;

export const FilesNotFoundNeed = zod.object({
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut these Items need at this Target"),
  groupKey: zod
    .string()
    .describe(
      "The key of the search group whose latest search found them nothing. Its state in the Work's searching says when it searched and when it searches next",
    ),
  itemIds: zod.array(zod.string()).describe("A run of Items in tree order whose entries match"),
  kind: zod
    .enum(["not_found"])
    .describe(
      "Missing Items whose latest search found no Release, or none acceptable. It shows on the Work page only, and the Library's Needs you count leaves it out",
    ),
});

export type FilesNotFoundNeed = zod.input<typeof FilesNotFoundNeed>;
export type FilesNotFoundNeedOutput = zod.output<typeof FilesNotFoundNeed>;

export const FilesClientError = zod.object({
  client: zod.string().describe("The external Download Client's name"),
  failsAt: zod.iso
    .datetime({ offset: true })
    .describe("When the Grab fails unless the error clears"),
  message: zod.string().describe("The error as the client words it"),
  node: zod.string().describe("The client's Node's name"),
});

export type FilesClientError = zod.input<typeof FilesClientError>;
export type FilesClientErrorOutput = zod.output<typeof FilesClientError>;

export const filesSpaceFreeMin = 0;

export const FilesSpace = zod.object({
  free: zod
    .int()
    .min(filesSpaceFreeMin)
    .describe("Bytes free on the root's volume above its Storage error level"),
  needs: zod.int().min(1).describe("Bytes the file needs"),
});

export type FilesSpace = zod.input<typeof FilesSpace>;
export type FilesSpaceOutput = zod.output<typeof FilesSpace>;

export const FilesImportWait = zod.object({
  rootId: zod.uuid(),
  space: zod
    .union([FilesSpace, zod.null()])
    .describe(
      "For no_space, the bytes free and the bytes the file needs; null when a clone found the volume full or for root_not_ready",
    ),
});

export type FilesImportWait = zod.input<typeof FilesImportWait>;
export type FilesImportWaitOutput = zod.output<typeof FilesImportWait>;

export const FilesWaitingNeed = zod.object({
  clientError: zod
    .union([FilesClientError, zod.null()])
    .describe("The client's error, for client_error; null otherwise"),
  code: zod
    .enum([
      "node_away",
      "client_away",
      "client_off",
      "no_space",
      "root_not_ready",
      "probe_timeout",
      "probe_error",
      "client_error",
    ])
    .describe(
      "Why the Grab waits: node_away while its Node, or the Node of the client its fetch goes to, is out of sync with the Controller, client_away while its Torrent's client isn't responding, refused the sign-in or needs attention, client_off while the client it is pinned to is off or deleted, or its Node doesn't have the Downloading Role. no_space while its root has too little free space for a file, root_not_ready while its root isn't ready, probe_timeout while reading a file timed out three times, probe_error while reading a file failed once and SlipStream tries once more, and client_error while its external client reports an error",
    ),
  grabId: zod.uuid(),
  importWait: zod
    .union([FilesImportWait, zod.null()])
    .describe("The root the Import waits on, for no_space and root_not_ready; null otherwise"),
  kind: zod.enum(["waiting"]),
});

export type FilesWaitingNeed = zod.input<typeof FilesWaitingNeed>;
export type FilesWaitingNeedOutput = zod.output<typeof FilesWaitingNeed>;

export const FilesNoRootNeed = zod.object({
  kind: zod.enum(["no_root"]).describe("The Work has no root. Its downloads wait until it has one"),
});

export type FilesNoRootNeed = zod.input<typeof FilesNoRootNeed>;
export type FilesNoRootNeedOutput = zod.output<typeof FilesNoRootNeed>;

export const FilesNeed = zod.discriminatedUnion("kind", [
  FilesFailedNeed,
  FilesConversionFailedNeed,
  FilesUpgradeNeed,
  FilesNotFoundNeed,
  FilesWaitingNeed,
  FilesNoRootNeed,
]);

export type FilesNeed = zod.input<typeof FilesNeed>;
export type FilesNeedOutput = zod.output<typeof FilesNeed>;

export const filesSummaryItemsMin = 0;

export const FilesSummary = zod.object({
  cells: FilesStateCounts.describe("Its monitored Items at each of their Targets, by state"),
  itemStatus: FilesStateCounts.describe(
    "Its monitored Items by status; an Item with no Target isn't counted",
  ),
  items: zod
    .int()
    .min(filesSummaryItemsMin)
    .describe(
      "Its monitored Items that its source still lists, the only Items the status and counts read",
    ),
  status: zod
    .union([FilesState, zod.null()])
    .describe(
      "Its monitored Items' first status in the order failed, missing, downloading, converting, upgradable, unreleased, met; null while none has a Target",
    ),
});

export type FilesSummary = zod.input<typeof FilesSummary>;
export type FilesSummaryOutput = zod.output<typeof FilesSummary>;

export const FilesCellList = zod.object({
  cells: zod.array(FilesCell).describe("By Item in tree order, then Target in Profile order"),
  items: zod.array(FilesItemStatus).describe("Every Item in tree order"),
  levels: zod
    .array(FilesLevelRollup)
    .describe(
      "The states of each level's Items at their Targets, added up, in the order its first Item comes; empty for a type with no levels",
    ),
  needsYou: zod.array(FilesNeed).describe("What the Work needs from an Admin, failures first"),
  summary: FilesSummary.describe("The states of the Work's Items at their Targets, added up"),
});

export type FilesCellList = zod.input<typeof FilesCellList>;
export type FilesCellListOutput = zod.output<typeof FilesCellList>;

export const FilesChanged = zod.object({
  workId: zod.uuid(),
});

export type FilesChanged = zod.input<typeof FilesChanged>;
export type FilesChangedOutput = zod.output<typeof FilesChanged>;

export const filesConfirmedWorkDigestRegExp = new RegExp("^[0-9a-f]{16}$");

export const FilesConfirmedWork = zod.object({
  digest: zod
    .string()
    .regex(filesConfirmedWorkDigestRegExp)
    .describe("The digest the Work's plan showed"),
  leave: zod
    .array(zod.uuid())
    .nullish()
    .describe(
      "Files to leave as they are; a file that trades or chains paths with another leaves both",
    ),
  work: zod.uuid(),
});

export type FilesConfirmedWork = zod.input<typeof FilesConfirmedWork>;
export type FilesConfirmedWorkOutput = zod.output<typeof FilesConfirmedWork>;

export const filesDolbyVisionCompatibilityMin = 0;

export const filesDolbyVisionLevelMin = 0;

export const filesDolbyVisionProfileMin = 0;

export const FilesDolbyVision = zod.object({
  compatibility: zod
    .int()
    .min(filesDolbyVisionCompatibilityMin)
    .describe("The base layer's signal: 1 HDR10, 2 SDR, 4 HLG, 6 Blu-ray HDR10, 0 none"),
  level: zod.int().min(filesDolbyVisionLevelMin),
  profile: zod.int().min(filesDolbyVisionProfileMin),
});

export type FilesDolbyVision = zod.input<typeof FilesDolbyVision>;
export type FilesDolbyVisionOutput = zod.output<typeof FilesDolbyVision>;

export const FilesFileGrab = zod.object({
  id: zod.uuid(),
  release: zod.string().describe("The Release's title"),
});

export type FilesFileGrab = zod.input<typeof FilesFileGrab>;
export type FilesFileGrabOutput = zod.output<typeof FilesFileGrab>;

export const FilesVideoCodec = zod.enum(["x264", "x265", "AV1", "VP9", "XviD", "MPEG2"]);

export type FilesVideoCodec = zod.input<typeof FilesVideoCodec>;
export type FilesVideoCodecOutput = zod.output<typeof FilesVideoCodec>;

export const FilesFill = zod.object({
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  itemId: zod.uuid(),
  targetId: zod.uuid(),
});

export type FilesFill = zod.input<typeof FilesFill>;
export type FilesFillOutput = zod.output<typeof FilesFill>;

export const FilesMadeFrom = zod.object({
  fileId: zod.uuid().nullable().describe("null once the file is gone"),
  name: zod.string().describe("The file's name, while it is one of this Work's; empty otherwise"),
});

export type FilesMadeFrom = zod.input<typeof FilesMadeFrom>;
export type FilesMadeFromOutput = zod.output<typeof FilesMadeFrom>;

export const FilesSubtitleTrack = zod.object({
  codec: zod.string().describe("ffprobe's codec name, such as subrip"),
  default: zod.boolean(),
  forced: zod.boolean(),
  image: zod.boolean().describe("A bitmap format, such as PGS"),
  language: zod.string().nullable().describe("An ISO 639 code; null when the track names none"),
});

export type FilesSubtitleTrack = zod.input<typeof FilesSubtitleTrack>;
export type FilesSubtitleTrackOutput = zod.output<typeof FilesSubtitleTrack>;

export const FilesHdrFormat = zod.enum(["DV", "HDR10+", "HDR10", "HLG", "SDR"]);

export type FilesHdrFormat = zod.input<typeof FilesHdrFormat>;
export type FilesHdrFormatOutput = zod.output<typeof FilesHdrFormat>;

export const filesVideoInfoBitDepthMin = 0;

export const filesVideoInfoFrameRateMin = 0;

export const filesVideoInfoHeightMin = 0;

export const filesVideoInfoWidthMin = 0;

export const FilesVideoInfo = zod.object({
  bitDepth: zod.int().min(filesVideoInfoBitDepthMin).describe("0 when the stream states none"),
  codec: zod.string().describe("ffprobe's codec name, such as hevc"),
  dolbyVision: zod
    .union([FilesDolbyVision, zod.null()])
    .describe("Null when it carries no Dolby Vision"),
  frameRate: zod
    .number()
    .min(filesVideoInfoFrameRateMin)
    .describe("Frames per second to three decimals; 0 when the stream states none"),
  hdr: zod.array(FilesHdrFormat).describe("Every HDR format it carries, or SDR alone"),
  height: zod.int().min(filesVideoInfoHeightMin),
  profile: zod.string().describe("Such as Main 10; empty when ffprobe names none"),
  width: zod.int().min(filesVideoInfoWidthMin),
});

export type FilesVideoInfo = zod.input<typeof FilesVideoInfo>;
export type FilesVideoInfoOutput = zod.output<typeof FilesVideoInfo>;

export const filesMediaInfoBitrateMin = 0;

export const filesMediaInfoDurationSecondsMin = 0;

export const FilesMediaInfo = zod.object({
  audio: zod.array(FilesAudioTrack).describe("In stream order"),
  bitrate: zod
    .int()
    .min(filesMediaInfoBitrateMin)
    .describe("Bits per second; 0 when the container states none"),
  container: zod.string().describe("ffprobe's format name, such as matroska,webm"),
  durationSeconds: zod
    .int()
    .min(filesMediaInfoDurationSecondsMin)
    .describe("0 when the container states none"),
  subtitles: zod.array(FilesSubtitleTrack).describe("In stream order"),
  video: FilesVideoInfo.describe("Its first video stream that isn't cover art"),
});

export type FilesMediaInfo = zod.input<typeof FilesMediaInfo>;
export type FilesMediaInfoOutput = zod.output<typeof FilesMediaInfo>;

export const filesListedFileSizeMin = 0;

export const FilesListedFile = zod.object({
  adjust: zod
    .union([ConversionsFileAdjust, zod.null()])
    .describe(
      "The Conversion adjusting it, waiting, running, failed or canceled, or that its Target's After download choices would change it; null otherwise",
    ),
  adjusted: zod
    .union([FilesAdjusted, zod.null()])
    .describe(
      "What adjusting it by its Target's After download choices changed; null for a file SlipStream didn't adjust",
    ),
  codec: zod
    .union([FilesVideoCodec, zod.null()])
    .describe(
      "Its video codec in the words a Target filters on; null for a codec they have no word for",
    ),
  cut: zod.string().describe("The key of its own cut"),
  fills: zod
    .array(FilesFill)
    .describe("The Items and Targets it is the file for; empty for a Kept or gone file"),
  folder: zod.string().describe("The folder it sits in, relative to its root, / separated"),
  goneAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a library scan found it missing from its root; null while it is there"),
  grab: zod
    .union([FilesFileGrab, zod.null()])
    .describe("The Grab whose download it came from; null for a file no Grab brought"),
  id: zod.uuid(),
  kept: zod.boolean().describe("A Kept file, which no Target uses"),
  label: zod.string().describe("The Target name its file name carries, before any suffix"),
  madeFrom: zod
    .union([FilesMadeFrom, zod.null()])
    .describe("The file a Conversion made it from; null for a file no Conversion made"),
  media: zod
    .union([FilesMediaInfo, zod.null()])
    .describe("What ffprobe read of it; null for a file read before SlipStream kept its tracks"),
  modifiedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "Its modification time as a library scan or its import last read it; null until one did",
    ),
  path: zod.string().describe("Relative to its root, / separated"),
  placedBy: zod
    .union([
      zod.literal("link"),
      zod.literal("clone"),
      zod.literal("copy"),
      zod.literal("transfer"),
      zod.literal("move"),
      zod.literal("in_place"),
      zod.literal("converted"),
      zod.literal(null),
    ])
    .nullable()
    .describe("How its import put it into the library; null for a file no import recorded"),
  probeError: zod
    .string()
    .nullable()
    .describe(
      "The first line ffprobe printed when the last library scan couldn't read the file, in which case media is from the read before; null when the last read worked",
    ),
  quality: zod.enum([
    "sdtv",
    "dvd",
    "webrip-480p",
    "hdtv-720p",
    "webrip-720p",
    "webdl-720p",
    "bluray-720p",
    "hdtv-1080p",
    "webrip-1080p",
    "webdl-1080p",
    "bluray-1080p",
    "remux-1080p",
    "hdtv-2160p",
    "webrip-2160p",
    "webdl-2160p",
    "bluray-2160p",
    "remux-2160p",
    "cam",
  ]),
  size: zod.int().min(filesListedFileSizeMin),
});

export type FilesListedFile = zod.input<typeof FilesListedFile>;
export type FilesListedFileOutput = zod.output<typeof FilesListedFile>;

export const FilesFileList = zod.object({
  files: zod
    .array(FilesListedFile)
    .describe(
      "Filling files first, in Profile order of the first Target each fills, then Kept and gone files, oldest first",
    ),
  folder: zod
    .string()
    .describe(
      "The Work's folder under its root, the one its naming template gives while it has no file",
    ),
});

export type FilesFileList = zod.input<typeof FilesFileList>;
export type FilesFileListOutput = zod.output<typeof FilesFileList>;

export const FilesInputBody = zod.object({
  certFile: zod.string().describe("The absolute path of the certificate chain, PEM"),
  keyFile: zod.string().describe("The absolute path of its private key, PEM"),
});

export type FilesInputBody = zod.input<typeof FilesInputBody>;
export type FilesInputBodyOutput = zod.output<typeof FilesInputBody>;

export const FilesMoved = zod.object({
  workIds: zod.array(zod.string()),
});

export type FilesMoved = zod.input<typeof FilesMoved>;
export type FilesMovedOutput = zod.output<typeof FilesMoved>;

export const FilesReadyChanged = zod.object({});

export type FilesReadyChanged = zod.input<typeof FilesReadyChanged>;
export type FilesReadyChangedOutput = zod.output<typeof FilesReadyChanged>;

export const FilesRenameDraft = zod.object({
  contentType: zod.string().describe("The Content Type whose naming settings the draft changes"),
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each naming setting's unsaved value by key, over the stored ones"),
});

export type FilesRenameDraft = zod.input<typeof FilesRenameDraft>;
export type FilesRenameDraftOutput = zod.output<typeof FilesRenameDraft>;

export const filesWorkLineBlockedMin = 0;

export const filesWorkLineMovingMin = 0;

export const filesWorkLineRenameMin = 0;

export const FilesWorkLine = zod.object({
  blocked: zod.int().min(filesWorkLineBlockedMin).describe("Files that can't be renamed now"),
  contentType: zod.string(),
  digest: zod.string().describe("A hash of the Work's rows, which a confirm sends back"),
  moving: zod
    .int()
    .min(filesWorkLineMovingMin)
    .describe("Files the disk queue still moves, which the plan leaves out"),
  rename: zod.int().min(filesWorkLineRenameMin).describe("Files that can be renamed now"),
  title: zod.string(),
  workId: zod.uuid(),
});

export type FilesWorkLine = zod.input<typeof FilesWorkLine>;
export type FilesWorkLineOutput = zod.output<typeof FilesWorkLine>;

export const filesRenamePlanBlockedMin = 0;

export const filesRenamePlanFilesMin = 0;

export const FilesRenamePlan = zod.object({
  blocked: zod
    .int()
    .min(filesRenamePlanBlockedMin)
    .describe("Files that can't be renamed now, in every Work"),
  files: zod
    .int()
    .min(filesRenamePlanFilesMin)
    .describe("Files that can be renamed now, in every Work"),
  works: zod
    .array(FilesWorkLine)
    .describe("Each Work with a file to rename, a blocked file or a file still moving"),
});

export type FilesRenamePlan = zod.input<typeof FilesRenamePlan>;
export type FilesRenamePlanOutput = zod.output<typeof FilesRenamePlan>;

export const filesRenameResultQueuedMin = 0;

export const FilesRenameResult = zod.object({
  changed: zod
    .array(zod.uuid())
    .describe("Works left as they are because their plans differ now; plan them again"),
  queued: zod
    .int()
    .min(filesRenameResultQueuedMin)
    .describe("Files queued to move to their new paths"),
});

export type FilesRenameResult = zod.input<typeof FilesRenameResult>;
export type FilesRenameResultOutput = zod.output<typeof FilesRenameResult>;

export const FilesRowBlock = zod.object({
  detail: zod.string().describe("Why the file can't be renamed now, then what to do"),
  otherWorkId: zod
    .uuid()
    .exactOptional()
    .describe("For clash, the Work whose file ends at the same path"),
  reason: zod.enum(["occupied", "too_long", "clash"]),
});

export type FilesRowBlock = zod.input<typeof FilesRowBlock>;
export type FilesRowBlockOutput = zod.output<typeof FilesRowBlock>;

export const filesRenameRowGroupMin = 0;

export const FilesRenameRow = zod.object({
  blocked: FilesRowBlock.exactOptional().describe(
    "Why it can't be renamed now; absent when it can",
  ),
  companions: zod
    .array(zod.string())
    .describe("Files beside it that move with it, such as its subtitles"),
  fileId: zod.uuid(),
  from: zod.string().describe("Where the file is now, relative to its root"),
  group: zod
    .int()
    .min(filesRenameRowGroupMin)
    .describe(
      "0 for a row joined to no other; rows with one number trade or chain paths, so they are renamed or left together",
    ),
  to: zod.string().describe("Where the naming templates put it; empty when its name doesn't fit"),
});

export type FilesRenameRow = zod.input<typeof FilesRenameRow>;
export type FilesRenameRowOutput = zod.output<typeof FilesRenameRow>;

export const FilesRenameScope = zod.object({
  id: zod
    .string()
    .exactOptional()
    .describe("The Work's id for work, the Content Type's id for type; left out for library"),
  kind: zod.enum(["work", "type", "library"]),
});

export type FilesRenameScope = zod.input<typeof FilesRenameScope>;
export type FilesRenameScopeOutput = zod.output<typeof FilesRenameScope>;

export const FilesUnmatchedType = zod.object({
  contentType: zod.string(),
  files: zod.int().min(1),
});

export type FilesUnmatchedType = zod.input<typeof FilesUnmatchedType>;
export type FilesUnmatchedTypeOutput = zod.output<typeof FilesUnmatchedType>;

export const filesWorkRenamePlanMovingMin = 0;

export const FilesWorkRenamePlan = zod.object({
  contentType: zod.string(),
  digest: zod.string().describe("A hash of the Work's rows, which a confirm sends back"),
  moving: zod
    .int()
    .min(filesWorkRenamePlanMovingMin)
    .describe("Files the disk queue still moves, which the plan leaves out"),
  rows: zod
    .array(FilesRenameRow)
    .describe("Each file whose path differs from what the naming templates make"),
  title: zod.string(),
  workId: zod.uuid(),
});

export type FilesWorkRenamePlan = zod.input<typeof FilesWorkRenamePlan>;
export type FilesWorkRenamePlanOutput = zod.output<typeof FilesWorkRenamePlan>;

export const trashFirstRunRowContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const TrashFirstRunRow = zod.object({
  contentType: zod.string().regex(trashFirstRunRowContentTypeRegExp),
  name: zod
    .string()
    .exactOptional()
    .describe("The Target's name; omitted, the one its quality profile offers"),
  qualityProfile: zod
    .string()
    .describe("The quality profile's trash_id; empty keeps SlipStream's starter Target"),
});

export type TrashFirstRunRow = zod.input<typeof TrashFirstRunRow>;
export type TrashFirstRunRowOutput = zod.output<typeof TrashFirstRunRow>;

export const FirstRunInputBody = zod.object({
  fileNames: zod
    .enum(["default", "plex", "jellyfin", "emby"])
    .exactOptional()
    .describe("Whose file names each row's Content Type takes; omitted keeps SlipStream's"),
  rows: zod
    .array(TrashFirstRunRow)
    .describe("One per enabled Content Type reading TRaSH Guides' data"),
});

export type FirstRunInputBody = zod.input<typeof FirstRunInputBody>;
export type FirstRunInputBodyOutput = zod.output<typeof FirstRunInputBody>;

export const FirstRunStepInputBody = zod.object({
  outcome: zod.enum(["done", "skipped"]).describe("done for Continue, skipped for Skip"),
});

export type FirstRunStepInputBody = zod.input<typeof FirstRunStepInputBody>;
export type FirstRunStepInputBodyOutput = zod.output<typeof FirstRunStepInputBody>;

export const FirstrunChanged = zod.object({});

export type FirstrunChanged = zod.input<typeof FirstrunChanged>;
export type FirstrunChangedOutput = zod.output<typeof FirstrunChanged>;

export const FirstrunStepID = zod.enum([
  "address",
  "passkey",
  "backup",
  "media",
  "language",
  "roots",
  "downloads",
  "trash",
  "targets",
  "remote-access",
  "slipstream-v1",
]);

export type FirstrunStepID = zod.input<typeof FirstrunStepID>;
export type FirstrunStepIDOutput = zod.output<typeof FirstrunStepID>;

export const FirstrunStepState = zod.object({
  id: FirstrunStepID,
  state: zod.enum(["todo", "done", "skipped"]),
});

export type FirstrunStepState = zod.input<typeof FirstrunStepState>;
export type FirstrunStepStateOutput = zod.output<typeof FirstrunStepState>;

export const FirstrunFirstRun = zod.object({
  open: zod.boolean().describe("False once an Admin finished first setup, which never reopens"),
  steps: zod.array(FirstrunStepState).describe("The shown steps, in order"),
});

export type FirstrunFirstRun = zod.input<typeof FirstrunFirstRun>;
export type FirstrunFirstRunOutput = zod.output<typeof FirstrunFirstRun>;

export const ForgetInputBody = zod.object({
  fileIds: zod.array(zod.uuid()).min(1),
});

export type ForgetInputBody = zod.input<typeof ForgetInputBody>;
export type ForgetInputBodyOutput = zod.output<typeof ForgetInputBody>;

export const FormatsCondition = zod.object({
  fields: zod
    .record(zod.string(), zod.unknown())
    .describe(
      "Each field by name, as Radarr and Sonarr export them, such as value, or min and max; a value is a number in the radarr and sonarr dialects and a name in slipstream's",
    ),
  kind: zod
    .string()
    .describe("Radarr's and Sonarr's implementation name, such as ReleaseTitleSpecification"),
  name: zod.string(),
  negate: zod.boolean().describe("The condition matches when its test fails"),
  required: zod
    .boolean()
    .describe(
      "This condition must match for the format to match; without required, any one condition of the same kind is enough",
    ),
});

export type FormatsCondition = zod.input<typeof FormatsCondition>;
export type FormatsConditionOutput = zod.output<typeof FormatsCondition>;

export const FormatsTargetRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type FormatsTargetRef = zod.input<typeof FormatsTargetRef>;
export type FormatsTargetRefOutput = zod.output<typeof FormatsTargetRef>;

export const formatsCustomFormatSlowReleasesMin = 0;

export const FormatsCustomFormat = zod.object({
  conditions: zod.array(FormatsCondition),
  dialect: zod
    .enum(["slipstream", "radarr", "sonarr"])
    .describe(
      "The app whose values its conditions hold: radarr or sonarr for a pasted format, slipstream for one made here",
    ),
  id: zod.uuid(),
  includeWhenRenaming: zod
    .boolean()
    .describe("A file that matches it gets its name in the {Custom Formats} naming token"),
  name: zod.string(),
  scoredBy: zod.array(FormatsTargetRef).describe("Every Target that scores it, by name"),
  slowReleases: zod
    .int()
    .min(formatsCustomFormatSlowReleasesMin)
    .describe(
      "How many releases a pattern of this format timed out on since it was last saved; those releases count as not matching",
    ),
});

export type FormatsCustomFormat = zod.input<typeof FormatsCustomFormat>;
export type FormatsCustomFormatOutput = zod.output<typeof FormatsCustomFormat>;

export const FormatsKindValue = zod.object({
  value: Bare.describe(
    "As the value field holds it: a number in the radarr and sonarr dialects, a name in slipstream's",
  ),
  words: zod.string(),
});

export type FormatsKindValue = zod.input<typeof FormatsKindValue>;
export type FormatsKindValueOutput = zod.output<typeof FormatsKindValue>;

export const FormatsOfferedKind = zod.object({
  fields: zod.array(zod.string()).describe("The fields its conditions take, in upstream's order"),
  kind: zod.string(),
  pattern: zod.boolean().describe("Its value is a .NET regular expression, matched ignoring case"),
  values: zod
    .array(FormatsKindValue)
    .describe(
      "What its value field takes, in upstream's order; empty for a kind whose value is a pattern or a number",
    ),
  words: zod.string(),
});

export type FormatsOfferedKind = zod.input<typeof FormatsOfferedKind>;
export type FormatsOfferedKindOutput = zod.output<typeof FormatsOfferedKind>;

export const FormatsDialectSchema = zod.object({
  dialect: zod.enum(["slipstream", "radarr", "sonarr"]),
  kinds: zod
    .array(FormatsOfferedKind)
    .describe("In upstream's order; a kind only the other app has is left out"),
});

export type FormatsDialectSchema = zod.input<typeof FormatsDialectSchema>;
export type FormatsDialectSchemaOutput = zod.output<typeof FormatsDialectSchema>;

export const formatsDraftNameMax = 100;

export const FormatsDraft = zod.object({
  conditions: zod.array(FormatsCondition),
  formatId: zod
    .uuid()
    .exactOptional()
    .describe(
      "The saved Custom Format the draft replaces in the test, whose app the draft's values use; omit it to test the draft as a new SlipStream format",
    ),
  includeWhenRenaming: zod.boolean().exactOptional(),
  name: zod.string().min(1).max(formatsDraftNameMax),
});

export type FormatsDraft = zod.input<typeof FormatsDraft>;
export type FormatsDraftOutput = zod.output<typeof FormatsDraft>;

export const FormatsEvaluated = zod.object({
  kind: zod.string(),
  matched: zod.boolean().describe("After negate"),
  name: zod.string(),
  negate: zod.boolean(),
  required: zod.boolean(),
  timedOut: zod
    .boolean()
    .describe("Its pattern ran past the match limit, which counts as not matching"),
});

export type FormatsEvaluated = zod.input<typeof FormatsEvaluated>;
export type FormatsEvaluatedOutput = zod.output<typeof FormatsEvaluated>;

export const FormatsExplained = zod.object({
  conditions: zod.array(FormatsEvaluated),
  draft: zod.boolean().describe("It is the request's draft"),
  id: zod.uuid(),
  matched: zod.boolean(),
  name: zod.string(),
  timedOut: zod.boolean(),
});

export type FormatsExplained = zod.input<typeof FormatsExplained>;
export type FormatsExplainedOutput = zod.output<typeof FormatsExplained>;

export const targetsAdjustDropsCommentaryMin = 0;

export const TargetsAdjustDrops = zod.object({
  commentary: zod
    .int()
    .min(targetsAdjustDropsCommentaryMin)
    .describe("The commentary tracks it drops"),
  languages: zod.array(zod.string()).describe("The ISO 639 codes of the audio languages it drops"),
});

export type TargetsAdjustDrops = zod.input<typeof TargetsAdjustDrops>;
export type TargetsAdjustDropsOutput = zod.output<typeof TargetsAdjustDrops>;

export const targetsAdjustWorkSecondsMin = 0;

export const TargetsAdjustWork = zod.object({
  adds: zod.array(zod.enum(["stereo", "ac3"])),
  bytes: zod.int().describe("About how much more it takes on disk"),
  drops: TargetsAdjustDrops,
  lost: zod.boolean().describe("Its dropped audio can't come back: its download is gone"),
  seconds: zod.int().min(targetsAdjustWorkSecondsMin).describe("About how long it takes"),
  title: zod.string(),
  workId: zod.uuid(),
});

export type TargetsAdjustWork = zod.input<typeof TargetsAdjustWork>;
export type TargetsAdjustWorkOutput = zod.output<typeof TargetsAdjustWork>;

export const targetsAdjustImpactLostMin = 0;

export const targetsAdjustImpactSecondsMin = 0;

export const TargetsAdjustImpact = zod.object({
  bytes: zod.int().describe("About how much more they take on disk"),
  lost: zod
    .int()
    .min(targetsAdjustImpactLostMin)
    .describe("Works whose dropped audio can't come back"),
  nodes: zod.array(zod.string()).describe("The Nodes forecast to adjust them"),
  seconds: zod.int().min(targetsAdjustImpactSecondsMin).describe("About how long they all take"),
  works: zod.array(TargetsAdjustWork).describe("By title"),
});

export type TargetsAdjustImpact = zod.input<typeof TargetsAdjustImpact>;
export type TargetsAdjustImpactOutput = zod.output<typeof TargetsAdjustImpact>;

export const targetsMadeRowBytesMin = 0;

export const targetsMadeRowFilesMin = 0;

export const targetsMadeRowSecondsMin = 0;

export const TargetsMadeRow = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  bytes: zod.int().min(targetsMadeRowBytesMin),
  files: zod.int().min(targetsMadeRowFilesMin),
  requested: zod
    .boolean()
    .describe("Whether an approved Request names the Work, for the Requested by Members filter"),
  seconds: zod.int().min(targetsMadeRowSecondsMin),
  title: zod.string(),
  workId: zod.uuid(),
});

export type TargetsMadeRow = zod.input<typeof TargetsMadeRow>;
export type TargetsMadeRowOutput = zod.output<typeof TargetsMadeRow>;

export const targetsMadeImpactBytesMin = 0;

export const targetsMadeImpactFilesMin = 0;

export const targetsMadeImpactMatchingMin = 0;

export const targetsMadeImpactSecondsMin = 0;

export const targetsMadeImpactWorksMin = 0;

export const TargetsMadeImpact = zod.object({
  bytes: zod.int().min(targetsMadeImpactBytesMin).describe("About how much they take on disk"),
  files: zod.int().min(targetsMadeImpactFilesMin).describe("Files the save has SlipStream make"),
  matching: zod
    .int()
    .min(targetsMadeImpactMatchingMin)
    .describe(
      "The Works the backfill's rest moves to a Profile that matches without the made-from Target",
    ),
  nodes: zod.array(zod.string()).describe("The Nodes forecast to make them"),
  rows: zod.array(TargetsMadeRow),
  seconds: zod.int().min(targetsMadeImpactSecondsMin).describe("About how long they take to make"),
  unconvertible: zod.array(zod.uuid()).describe("The Works no Node can convert today"),
  works: zod.int().min(targetsMadeImpactWorksMin),
});

export type TargetsMadeImpact = zod.input<typeof TargetsMadeImpact>;
export type TargetsMadeImpactOutput = zod.output<typeof TargetsMadeImpact>;

export const targetsRemakeImpactOlderMin = 0;

export const TargetsRemakeImpact = zod.object({
  older: zod
    .int()
    .min(targetsRemakeImpactOlderMin)
    .describe("Made files the Target's older settings made"),
  rows: zod.array(TargetsMadeRow),
});

export type TargetsRemakeImpact = zod.input<typeof TargetsRemakeImpact>;
export type TargetsRemakeImpactOutput = zod.output<typeof TargetsRemakeImpact>;

export const TargetsRenamedFile = zod.object({
  fileId: zod.uuid(),
  from: zod.string().describe("The file's path in its root now"),
  to: zod.string().describe("The file's path in its root after the change"),
});

export type TargetsRenamedFile = zod.input<typeof TargetsRenamedFile>;
export type TargetsRenamedFileOutput = zod.output<typeof TargetsRenamedFile>;

export const TargetsWorkRenames = zod.object({
  files: zod.array(TargetsRenamedFile).describe("In the order the files were added"),
  title: zod.string(),
  workId: zod.uuid(),
});

export type TargetsWorkRenames = zod.input<typeof TargetsWorkRenames>;
export type TargetsWorkRenamesOutput = zod.output<typeof TargetsWorkRenames>;

export const targetsDroppedLanguageDeletedMin = 0;

export const TargetsDroppedLanguage = zod.object({
  deleted: zod
    .int()
    .min(targetsDroppedLanguageDeletedMin)
    .describe(
      "Subtitles SlipStream downloaded that the save deletes. Uploads and subtitles found beside the files stay",
    ),
  forced: zod.boolean(),
  language: zod.string(),
});

export type TargetsDroppedLanguage = zod.input<typeof TargetsDroppedLanguage>;
export type TargetsDroppedLanguageOutput = zod.output<typeof TargetsDroppedLanguage>;

export const targetsGainedLanguageNeedScanMin = 0;

export const targetsGainedLanguageSearchesMin = 0;

export const TargetsGainedLanguage = zod.object({
  forced: zod.boolean(),
  language: zod.string(),
  needScan: zod
    .int()
    .min(targetsGainedLanguageNeedScanMin)
    .describe("Of those, files whose audio is scanned first"),
  searches: zod
    .int()
    .min(targetsGainedLanguageSearchesMin)
    .describe("Files SlipStream searches subtitles for"),
});

export type TargetsGainedLanguage = zod.input<typeof TargetsGainedLanguage>;
export type TargetsGainedLanguageOutput = zod.output<typeof TargetsGainedLanguage>;

export const targetsSubtitlesDaysMin = 0;

export const TargetsSubtitles = zod.object({
  days: zod
    .int()
    .min(targetsSubtitlesDaysMin)
    .describe(
      "About how many days the gained searches take at the providers' last reported download allowance, 0 when none reported one",
    ),
  dropped: zod.array(TargetsDroppedLanguage).describe("Each subtitle language the change removes"),
  gained: zod
    .array(TargetsGainedLanguage)
    .describe("Each subtitle language the change adds, in the Profile's order"),
});

export type TargetsSubtitles = zod.input<typeof TargetsSubtitles>;
export type TargetsSubtitlesOutput = zod.output<typeof TargetsSubtitles>;

export const targetsUnwantedFilesBytesMin = 0;

export const targetsUnwantedFilesFilesMin = 0;

export const TargetsUnwantedFiles = zod.object({
  bytes: zod.int().min(targetsUnwantedFilesBytesMin),
  files: zod.int().min(targetsUnwantedFilesFilesMin),
});

export type TargetsUnwantedFiles = zod.input<typeof TargetsUnwantedFiles>;
export type TargetsUnwantedFilesOutput = zod.output<typeof TargetsUnwantedFiles>;

export const targetsImpactDownloadingMin = 0;

export const targetsImpactNewlyWantedMin = 0;

export const targetsImpactOwnListMin = 0;

export const targetsImpactRenamedMin = 0;

export const targetsImpactWorksMin = 0;

export const TargetsImpact = zod.object({
  adjust: TargetsAdjustImpact.describe(
    "The downloaded files a Target's After download choices would change, which only the Works the save picks adjust",
  ),
  downloading: zod
    .int()
    .min(targetsImpactDownloadingMin)
    .describe(
      "Downloads in progress that are no longer needed. Each waits in Pending imports once it finishes",
    ),
  made: TargetsMadeImpact.describe(
    "The files a change of a Profile's made-from Targets has SlipStream make",
  ),
  newlyWanted: zod
    .int()
    .min(targetsImpactNewlyWantedMin)
    .describe("How many more files SlipStream will look for"),
  ownList: zod
    .int()
    .min(targetsImpactOwnListMin)
    .describe("Works that keep their own Edition list through a change to their Profile's"),
  remake: TargetsRemakeImpact.describe("The made files a Target's older Conversion settings made"),
  renamed: zod
    .int()
    .min(targetsImpactRenamedMin)
    .describe("Files whose path changes, Kept files included"),
  renames: zod
    .array(TargetsWorkRenames)
    .describe("The first 500 of the renamed files, by Work in title order"),
  subtitles: TargetsSubtitles.describe("What a change of a Profile's subtitle languages does"),
  unwanted: TargetsUnwantedFiles.describe(
    "Files a Target uses now and none uses after: deleted, or kept as Kept files, as the save chooses",
  ),
  works: zod
    .int()
    .min(targetsImpactWorksMin)
    .describe("Works whose Targets, files or file names change"),
});

export type TargetsImpact = zod.input<typeof TargetsImpact>;
export type TargetsImpactOutput = zod.output<typeof TargetsImpact>;

export const FormatsFormatChange = zod.object({
  format: FormatsCustomFormat,
  impact: TargetsImpact,
});

export type FormatsFormatChange = zod.input<typeof FormatsFormatChange>;
export type FormatsFormatChangeOutput = zod.output<typeof FormatsFormatChange>;

export const FormatsFormatDeletion = zod.object({
  impact: TargetsImpact,
  scoredBy: zod
    .array(FormatsTargetRef)
    .describe("The Targets whose scores for it the delete drops, by name"),
});

export type FormatsFormatDeletion = zod.input<typeof FormatsFormatDeletion>;
export type FormatsFormatDeletionOutput = zod.output<typeof FormatsFormatDeletion>;

export const formatsFormatListMatchLimitMillisecondsMin = 0;

export const FormatsFormatList = zod.object({
  formats: zod.array(FormatsCustomFormat).describe("By name"),
  matchLimitMilliseconds: zod
    .int()
    .min(formatsFormatListMatchLimitMillisecondsMin)
    .describe("How long one pattern may run against one name before it counts as not matching"),
});

export type FormatsFormatList = zod.input<typeof FormatsFormatList>;
export type FormatsFormatListOutput = zod.output<typeof FormatsFormatList>;

export const FormatsFormatRef = zod.object({
  dialect: zod.enum(["slipstream", "radarr", "sonarr"]),
  id: zod.uuid(),
  name: zod.string(),
});

export type FormatsFormatRef = zod.input<typeof FormatsFormatRef>;
export type FormatsFormatRefOutput = zod.output<typeof FormatsFormatRef>;

export const formatsNewFormatNameMax = 100;

export const FormatsNewFormat = zod.object({
  conditions: zod
    .array(FormatsCondition)
    .describe(
      "Conditions of a kind match when one of them does and every required one does; the format matches when every kind's do",
    ),
  includeWhenRenaming: zod
    .boolean()
    .exactOptional()
    .describe("A file that matches it gets its name in the {Custom Formats} naming token"),
  name: zod
    .string()
    .min(1)
    .max(formatsNewFormatNameMax)
    .describe("Unique among Custom Formats, ignoring case"),
});

export type FormatsNewFormat = zod.input<typeof FormatsNewFormat>;
export type FormatsNewFormatOutput = zod.output<typeof FormatsNewFormat>;

export const formatsParseKindDefault = `release`;
export const formatsParseNamesMax = 100;

export const FormatsParse = zod.object({
  draft: FormatsDraft.exactOptional().describe(
    "A Custom Format matched as if saved, in place of formatId's",
  ),
  kind: zod
    .enum(["release", "file"])
    .default(formatsParseKindDefault)
    .describe(
      "How each name is read. release reads it as a release title. file reads it as a file path, and reads its folder's name when the file name gives no title.",
    ),
  names: zod
    .array(zod.string())
    .min(1)
    .max(formatsParseNamesMax)
    .nullable()
    .describe("Release names, or file paths when kind is file"),
  workId: zod
    .uuid()
    .exactOptional()
    .describe(
      "The Work to judge every name against; left out, each name is matched to the Works whose titles it gives, read as each Content Type in turn",
    ),
});

export type FormatsParse = zod.input<typeof FormatsParse>;
export type FormatsParseOutput = zod.output<typeof FormatsParse>;

export const FormatsReadFacts = zod.object({
  audio: zod.array(zod.string()).describe("Audio codecs, best first"),
  channels: zod.array(zod.string()).describe("Channel layouts, best first"),
  cut: zod.string().describe("The cut's key, standard when the name names none"),
  edition: zod.string().nullable().describe("The edition text as the name gives it"),
  group: zod.string().nullable().describe("The release group"),
  hdr: zod.array(zod.string()).describe("In words, such as Dolby Vision, best first"),
  ids: zod
    .record(zod.string(), zod.string())
    .describe("The id tags the name carries, by Torznab's names: tmdbid, imdbid, tvdbid"),
  languages: zod.array(zod.string()).describe("In words, such as French"),
  marks: zod.array(zod.string()).describe("What the name numbers, such as S01E02, in words"),
  modifier: zod.string().nullable().describe("The quality modifier in words, such as Remux"),
  quality: zod
    .string()
    .nullable()
    .describe("The Quality's name, such as WEBDL-1080p; null when the name gives none"),
  resolution: zod.string().nullable(),
  revision: zod
    .string()
    .nullable()
    .describe("The revision in words, such as v2 REPACK; null for the original release"),
  source: zod.string().nullable().describe("The source, such as WEB-DL or Blu-ray"),
  span: zod
    .enum(["", "one", "several", "level", "levels"])
    .describe(
      "One Item, several Items of one level, a whole level or several levels; empty when the name numbers nothing",
    ),
  titles: zod.array(zod.string()).describe("Every title the name gives, as in A AKA B"),
  video: zod.string().nullable().describe("The video codec"),
  year: zod.int().nullable(),
});

export type FormatsReadFacts = zod.input<typeof FormatsReadFacts>;
export type FormatsReadFactsOutput = zod.output<typeof FormatsReadFacts>;

export const GrabsWordedReason = zod.object({
  attribute: zod
    .enum(["hdr", "video_codec", "audio_codec", "channels", "language"])
    .exactOptional()
    .describe("The attribute a failed filter rules on"),
  code: zod
    .enum([
      "wrong_work",
      "wrong_item",
      "wrong_title",
      "cut_not_wanted",
      "quality_not_in_target",
      "filter",
      "size_below",
      "size_above",
      "size_not_checked",
      "score_below_minimum",
      "not_an_upgrade",
      "repack_other_group",
      "blocklisted",
      "not_aired",
      "tried",
    ])
    .describe(
      "Why the release was refused, or a note on it. wrong_item is a release whose title names another Item, no Item, or none of the searched Items. wrong_title is a release whose title or year doesn't match the Work's. blocklisted is a release whose info hash is on the Blocklist. not_aired is a pack listing an Item that hasn't aired, its value the Item's code. tried is a release a failed Grab of the Work already tried.",
    ),
  soft: zod
    .boolean()
    .describe(
      "Whether the reason keeps only an automatic search from grabbing the release. A Manual search can grab past it. False for a hard refusal and for a note.",
    ),
  targetId: zod
    .uuid()
    .exactOptional()
    .describe("The Target whose verdict it is, absent for wrong_work, wrong_item and wrong_title"),
  value: zod
    .string()
    .exactOptional()
    .describe(
      "The value a filter failed on, the quality a Target doesn't accept, the cut the Edition doesn't include, the score under the minimum, what a wrong_item title names, such as S01E02, or the title and year a wrong_title release gives, such as Heat (1986)",
    ),
  words: zod.string().describe("The reason as a sentence"),
});

export type GrabsWordedReason = zod.input<typeof GrabsWordedReason>;
export type GrabsWordedReasonOutput = zod.output<typeof GrabsWordedReason>;

export const FormatsTriedTarget = zod.object({
  name: zod.string(),
  reasons: zod
    .array(GrabsWordedReason)
    .describe(
      "The name's own refusals, then the reasons at the first Target an automatic search would grab it for, else at the first Target it was judged at",
    ),
  score: zod.int(),
  targetId: zod.uuid(),
  wouldFill: zod.boolean().describe("An automatic search would grab it for this Target"),
});

export type FormatsTriedTarget = zod.input<typeof FormatsTriedTarget>;
export type FormatsTriedTargetOutput = zod.output<typeof FormatsTriedTarget>;

export const FormatsWorkRef = zod.object({
  id: zod.uuid(),
  label: zod.string(),
});

export type FormatsWorkRef = zod.input<typeof FormatsWorkRef>;
export type FormatsWorkRefOutput = zod.output<typeof FormatsWorkRef>;

export const FormatsParsed = zod.object({
  covers: zod
    .array(zod.uuid())
    .describe("The Items the name covers of the one Work it was judged against"),
  facts: FormatsReadFacts,
  formats: zod.array(FormatsExplained).describe("Every Custom Format, the draft included, by name"),
  name: zod.string(),
  sentence: zod
    .string()
    .describe(
      "What the name reads as, the Works it matches and the Targets an automatic search would grab it for, or why it would grab it for none",
    ),
  targets: zod
    .array(FormatsTriedTarget)
    .describe(
      "With one Work, its Profile's Targets judged against its held files; with several or none, every Target with no held file",
    ),
  words: zod
    .string()
    .describe(
      "The facts in words, joined with a middle dot: Quality, the revision when it isn't the original, HDR, audio and channels, release group and size",
    ),
  work: zod
    .union([FormatsWorkRef, zod.null()])
    .describe(
      "The one Work the name is judged against: the given Work, or the only Work it matches; null when it matches several or none",
    ),
  works: zod
    .array(FormatsWorkRef)
    .describe(
      "The given Work when the name matches it, else every Work whose title and year it gives",
    ),
});

export type FormatsParsed = zod.input<typeof FormatsParsed>;
export type FormatsParsedOutput = zod.output<typeof FormatsParsed>;

export const FormatsParseResults = zod.object({
  results: zod.array(FormatsParsed).describe("In the order of names"),
});

export type FormatsParseResults = zod.input<typeof FormatsParseResults>;
export type FormatsParseResultsOutput = zod.output<typeof FormatsParseResults>;

export const FormatsPaste = zod.object({
  app: zod
    .enum(["radarr", "sonarr"])
    .exactOptional()
    .describe(
      "The app the text was written for; omitted, SlipStream infers it from the condition kinds: Edition, Quality modifier or Year mean Radarr and Release type means Sonarr",
    ),
  replace: zod
    .array(zod.uuid())
    .nullish()
    .describe(
      "The Custom Formats of a pasted one's name that it replaces; a pasted one whose name is taken and not listed here is added beside the other, with a number after its name",
    ),
  text: zod
    .string()
    .min(1)
    .describe(
      "One Custom Format's JSON or a list of them, as TRaSH Guides, Radarr and Sonarr export them or as Sonarr's API returns them",
    ),
});

export type FormatsPaste = zod.input<typeof FormatsPaste>;
export type FormatsPasteOutput = zod.output<typeof FormatsPaste>;

export const FormatsPastedFormat = zod.object({
  name: zod.string().describe("Its name in the text"),
  outcome: zod
    .enum(["add", "replace", "keep_both"])
    .describe("Added, replacing sameName, or added beside sameName"),
  sameName: FormatsFormatRef.exactOptional().describe(
    "The Custom Format that already has its name",
  ),
  savedAs: zod
    .string()
    .describe(
      "The name it is saved under: its own, or with a number after it when another Custom Format has its name",
    ),
});

export type FormatsPastedFormat = zod.input<typeof FormatsPastedFormat>;
export type FormatsPastedFormatOutput = zod.output<typeof FormatsPastedFormat>;

export const FormatsPasted = zod.object({
  app: zod
    .enum(["radarr", "sonarr"])
    .describe(
      "The app the formats are read for: the one given, or the one SlipStream infers from their condition kinds",
    ),
  formats: zod.array(FormatsPastedFormat).describe("In the text's order"),
  impact: TargetsImpact,
});

export type FormatsPasted = zod.input<typeof FormatsPasted>;
export type FormatsPastedOutput = zod.output<typeof FormatsPasted>;

export const FormatsSchema = zod.object({
  dialects: zod
    .array(FormatsDialectSchema)
    .describe("SlipStream's own, then Radarr's and Sonarr's"),
});

export type FormatsSchema = zod.input<typeof FormatsSchema>;
export type FormatsSchemaOutput = zod.output<typeof FormatsSchema>;

export const GrabsClientChoice = zod.object({
  builtInOn: zod
    .uuid()
    .exactOptional()
    .describe("A downloading Node, for its built-in client; send this or clientId"),
  clientId: zod.uuid().exactOptional().describe("An external client; send this or builtInOn"),
});

export type GrabsClientChoice = zod.input<typeof GrabsClientChoice>;
export type GrabsClientChoiceOutput = zod.output<typeof GrabsClientChoice>;

export const GrabsLiftKey = zod.object({
  code: zod.enum([
    "wrong_title",
    "size_below",
    "size_above",
    "score_below_minimum",
    "not_an_upgrade",
    "repack_other_group",
    "not_aired",
    "tried",
  ]),
  targetId: zod
    .uuid()
    .exactOptional()
    .describe("Absent for a release's own refusals: wrong_title, not_aired and tried"),
});

export type GrabsLiftKey = zod.input<typeof GrabsLiftKey>;
export type GrabsLiftKeyOutput = zod.output<typeof GrabsLiftKey>;

export const grabsGrabPickCellsMax = 100;

export const grabsGrabPickLiftsMax = 100;

export const GrabsGrabPick = zod.object({
  cancelGrabId: zod
    .uuid()
    .exactOptional()
    .describe("The Grab downloading an Item and Target it covers, canceled first"),
  cells: zod
    .array(zod.string())
    .max(grabsGrabPickCellsMax)
    .describe("The Items and Targets the row or the release showed"),
  client: GrabsClientChoice.exactOptional().describe("Absent to go where Tracker routing sends it"),
  edition: zod.string().min(1).exactOptional().describe("The Edition the row showed"),
  lifts: zod.array(GrabsLiftKey).max(grabsGrabPickLiftsMax).describe("The lifts the row showed"),
  releaseId: zod.string(),
  unblock: zod
    .boolean()
    .exactOptional()
    .describe("Remove the Release from the Blocklist and grab it"),
});

export type GrabsGrabPick = zod.input<typeof GrabsGrabPick>;
export type GrabsGrabPickOutput = zod.output<typeof GrabsGrabPick>;

export const grabManualInputBodyPicksMax = 2000;

export const GrabManualInputBody = zod.object({
  manualSearchId: zod.uuid(),
  picks: zod.array(GrabsGrabPick).min(1).max(grabManualInputBodyPicksMax),
});

export type GrabManualInputBody = zod.input<typeof GrabManualInputBody>;
export type GrabManualInputBodyOutput = zod.output<typeof GrabManualInputBody>;

export const GrabsCellKey = zod.object({
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  itemId: zod.uuid(),
  targetId: zod.uuid(),
});

export type GrabsCellKey = zod.input<typeof GrabsCellKey>;
export type GrabsCellKeyOutput = zod.output<typeof GrabsCellKey>;

export const GrabWaitingInputBody = zod.object({
  cells: zod
    .array(GrabsCellKey)
    .nullish()
    .describe("The waiting Items and Targets to grab now; left out, every waiting one of the Work"),
});

export type GrabWaitingInputBody = zod.input<typeof GrabWaitingInputBody>;
export type GrabWaitingInputBodyOutput = zod.output<typeof GrabWaitingInputBody>;

export const grabsBehindAheadMin = 0;

export const GrabsBehind = zod.object({
  ahead: zod.int().min(grabsBehindAheadMin).describe("Works ahead of it in its lane"),
  aheadFrom: zod
    .union([
      zod.literal("search"),
      zod.literal("search_all"),
      zod.literal("add"),
      zod.literal("monitor"),
      zod.literal("profile"),
      zod.literal("editions"),
      zod.literal("retarget"),
      zod.literal("release_date"),
      zod.literal("refresh"),
      zod.literal("backlog"),
      zod.literal("failed_grab"),
      zod.literal("request"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "What queued the Works ahead, as in Queued behind 140 Works from Search all; null when none are",
    ),
  aheadLane: zod
    .union([
      zod.literal("now"),
      zod.literal("request"),
      zod.literal("bulk"),
      zod.literal("backlog"),
      zod.literal(null),
    ])
    .nullable()
    .describe("The lane of the Works ahead; null when none are"),
  indexerId: zod
    .uuid()
    .nullable()
    .describe("The Indexer whose search limit it waits for; null when it waits for none"),
  indexerName: zod.string().nullable().describe("That Indexer's name; null when it waits for none"),
  starved: zod
    .boolean()
    .describe(
      "RSS sync uses all of the Indexer's search limit, so Backlog search and Search all wait for it",
    ),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Indexer's search limit frees a search; null when it waits for none"),
});

export type GrabsBehind = zod.input<typeof GrabsBehind>;
export type GrabsBehindOutput = zod.output<typeof GrabsBehind>;

export const GrabsReleaseFacts = zod.object({
  audio: zod
    .string()
    .exactOptional()
    .describe(
      "The first audio codec and channel layout the title names, such as DD+ 5.1; absent when it names neither",
    ),
  group: zod
    .string()
    .exactOptional()
    .describe("The Release group, such as FLUX; absent when the title names none"),
  hdr: zod
    .string()
    .exactOptional()
    .describe(
      "The first HDR format the title names, such as Dolby Vision; absent when it names none",
    ),
  quality: zod
    .enum([
      "sdtv",
      "dvd",
      "webrip-480p",
      "hdtv-720p",
      "webrip-720p",
      "webdl-720p",
      "bluray-720p",
      "hdtv-1080p",
      "webrip-1080p",
      "webdl-1080p",
      "bluray-1080p",
      "remux-1080p",
      "hdtv-2160p",
      "webrip-2160p",
      "webdl-2160p",
      "bluray-2160p",
      "remux-2160p",
      "cam",
    ])
    .exactOptional()
    .describe("The quality the title names; absent when it names none"),
  revision: zod
    .string()
    .exactOptional()
    .describe("Such as v2 or v2 REPACK; absent for the original release"),
});

export type GrabsReleaseFacts = zod.input<typeof GrabsReleaseFacts>;
export type GrabsReleaseFactsOutput = zod.output<typeof GrabsReleaseFacts>;

export const GrabsWorkRef = zod.object({
  id: zod.uuid(),
  title: zod.string(),
});

export type GrabsWorkRef = zod.input<typeof GrabsWorkRef>;
export type GrabsWorkRefOutput = zod.output<typeof GrabsWorkRef>;

export const grabsBlockEntryInfoHashRegExp = new RegExp("^[0-9a-f]{40}$");
export const grabsBlockEntrySizeMin = 0;

export const GrabsBlockEntry = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  because: zod
    .string()
    .describe("The cause in a sentence, such as TorrentLeech reported it unregistered."),
  cause: zod.enum([
    "unregistered",
    "no_payload",
    "engine_error",
    "marked_failed",
    "by_hand",
    "no_video",
    "unreadable",
    "misdescribed",
  ]),
  facts: GrabsReleaseFacts.describe("Empty once the Work is deleted"),
  indexer: zod
    .string()
    .nullable()
    .describe("The name of the Indexer that listed it; null when none is known"),
  infoHash: zod.string().regex(grabsBlockEntryInfoHashRegExp),
  size: zod.int().min(grabsBlockEntrySizeMin).describe("Bytes"),
  title: zod.string(),
  work: zod
    .union([GrabsWorkRef, zod.null()])
    .describe("The Work it was grabbed for; null once the Work is deleted"),
});

export type GrabsBlockEntry = zod.input<typeof GrabsBlockEntry>;
export type GrabsBlockEntryOutput = zod.output<typeof GrabsBlockEntry>;

export const grabsBlocklistTotalMin = 0;

export const GrabsBlocklist = zod.object({
  entries: zod.array(GrabsBlockEntry).describe("Up to 50, newest first"),
  total: zod.int().min(grabsBlocklistTotalMin).describe("How many entries match in all"),
});

export type GrabsBlocklist = zod.input<typeof GrabsBlocklist>;
export type GrabsBlocklistOutput = zod.output<typeof GrabsBlocklist>;

export const GrabsBlocklistChanged = zod.object({});

export type GrabsBlocklistChanged = zod.input<typeof GrabsBlocklistChanged>;
export type GrabsBlocklistChangedOutput = zod.output<typeof GrabsBlocklistChanged>;

export const GrabsChanged = zod.object({
  grabId: zod.uuid(),
  progress: zod.boolean().describe("True when only the download's progress moved"),
  workId: zod.uuid(),
});

export type GrabsChanged = zod.input<typeof GrabsChanged>;
export type GrabsChangedOutput = zod.output<typeof GrabsChanged>;

export const GrabsEditionOverride = zod.object({
  edition: zod.string().min(1).describe("Send it back as the pick's edition"),
  words: zod
    .string()
    .describe(
      "Such as Its name gives the Extended Edition, which the Work doesn't want. It's grabbed as the Standard Edition.",
    ),
});

export type GrabsEditionOverride = zod.input<typeof GrabsEditionOverride>;
export type GrabsEditionOverrideOutput = zod.output<typeof GrabsEditionOverride>;

export const GrabsLostAt = zod.object({
  own: zod
    .string()
    .describe(
      "This Release's value at the step: a Target's name for want, a count of the missing files it has for fewer_releases, a quality's name for tier, such as v2 or v1 REPACK for revision, a score, whether SlipStream already picked it for another missing file for chosen_by_another, a count of the files it has that SlipStream doesn't need for fewer_unwanted, an Indexer priority, a download factor from 0 to 1, a seeder count, bytes, or the title",
    ),
  ref: zod
    .string()
    .describe(
      "The reference Release's value at the step, written as own is. The reference is the grabbed Release, or the first a search could take when the run grabbed none.",
    ),
  step: zod
    .enum([
      "want",
      "fewer_releases",
      "tier",
      "revision",
      "score",
      "chosen_by_another",
      "fewer_unwanted",
      "priority",
      "freeleech",
      "seeders",
      "size",
      "title",
    ])
    .describe("The first step of the ranking where the reference Release ranked above this one"),
  targetId: zod
    .uuid()
    .nullable()
    .describe(
      "The Target the tier, revision and score steps compare at; null at the other steps and once the Target is deleted",
    ),
});

export type GrabsLostAt = zod.input<typeof GrabsLostAt>;
export type GrabsLostAtOutput = zod.output<typeof GrabsLostAt>;

export const grabsReleaseDetailsSeedersMin = 0;

export const grabsReleaseDetailsSizeMin = 0;

export const GrabsReleaseDetails = zod.object({
  blocked: zod
    .string()
    .nullable()
    .describe("Since when and why it is on the Blocklist; null when it isn't"),
  facts: GrabsReleaseFacts,
  formatIds: zod
    .array(zod.uuid())
    .describe("The Custom Formats it matched of those the Work's Targets score"),
  freeleech: zod.boolean(),
  id: zod.string().describe("Send it back as a pick's releaseId"),
  indexers: zod.array(zod.string()).describe("The Indexers that listed it, by priority"),
  lostAt: zod
    .union([GrabsLostAt, zod.null()])
    .describe(
      "Where it lost to the release picked for its first Item and Target; null when it didn't",
    ),
  publishedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null when the Indexer sent no date"),
  seeders: zod.int().min(grabsReleaseDetailsSeedersMin),
  size: zod.int().min(grabsReleaseDetailsSizeMin).describe("Bytes"),
  title: zod.string(),
  tracker: zod
    .string()
    .exactOptional()
    .describe("The Tracker its link reaches, absent when none is known"),
  verdicts: zod
    .array(zod.string())
    .describe("Its verdict at each Target of its Item, such as It would be the 1080p file."),
});

export type GrabsReleaseDetails = zod.input<typeof GrabsReleaseDetails>;
export type GrabsReleaseDetailsOutput = zod.output<typeof GrabsReleaseDetails>;

export const GrabsChoice = zod.object({
  cells: zod
    .array(zod.string())
    .describe(
      "The Items and Targets its row downloads for once it is pinned, the row's first leading",
    ),
  edition: zod
    .union([GrabsEditionOverride, zod.null()])
    .describe("The Edition it is grabbed as; null unless that is another Edition than its cut's"),
  lifts: zod.array(GrabsWordedReason),
  note: zod
    .string()
    .exactOptional()
    .describe("Such as From TorrentLeech, which automatic search doesn't use."),
  pin: zod.string().describe("Send it in pins to swap this Release into its row"),
  release: GrabsReleaseDetails,
});

export type GrabsChoice = zod.input<typeof GrabsChoice>;
export type GrabsChoiceOutput = zod.output<typeof GrabsChoice>;

export const GrabsChosenWhy = zod.object({
  fills: zod.int().min(1).describe("How many of the group's Items it was chosen for"),
  kind: zod
    .enum(["fewer_releases"])
    .describe(
      "fewer_releases is a Release with more of the group's Items, so the group needs fewer Releases",
    ),
});

export type GrabsChosenWhy = zod.input<typeof GrabsChosenWhy>;
export type GrabsChosenWhyOutput = zod.output<typeof GrabsChosenWhy>;

export const GrabsGrabClient = zod.object({
  id: zod.uuid(),
  kind: zod.enum(["qbittorrent", "transmission", "deluge", "rtorrent"]),
  name: zod.string(),
});

export type GrabsGrabClient = zod.input<typeof GrabsGrabClient>;
export type GrabsGrabClientOutput = zod.output<typeof GrabsGrabClient>;

export const GrabsClientWait = zod.object({
  client: zod
    .union([GrabsGrabClient, zod.null()])
    .describe("The external client; null for the Node's built-in client"),
  nodeId: zod.uuid().describe("The client's Node"),
  off: zod
    .boolean()
    .describe(
      "The Grab is pinned to this client and the client can't take it: it is off or deleted, or its Node doesn't have the Downloading Role. False while the client's Node is offline",
    ),
});

export type GrabsClientWait = zod.input<typeof GrabsClientWait>;
export type GrabsClientWaitOutput = zod.output<typeof GrabsClientWait>;

export const GrabsConversionFailure = zod.object({
  words: zod.string().describe("What failed, where, and for a source fault what to change"),
});

export type GrabsConversionFailure = zod.input<typeof GrabsConversionFailure>;
export type GrabsConversionFailureOutput = zod.output<typeof GrabsConversionFailure>;

export const GrabsConversion = zod.object({
  conversionId: zod.uuid(),
  failure: zod
    .union([GrabsConversionFailure, zod.null()])
    .describe("Why it failed; null unless it failed"),
  stage: zod.enum([
    "queued",
    "copying",
    "ready",
    "running",
    "paused",
    "checking",
    "returning",
    "landing",
    "done",
    "failed",
    "canceled",
  ]),
});

export type GrabsConversion = zod.input<typeof GrabsConversion>;
export type GrabsConversionOutput = zod.output<typeof GrabsConversion>;

export const GrabsEntered = zod.object({
  at: zod.iso.datetime({ offset: true }),
  stage: zod.enum(["fetching", "downloading", "importing", "imported", "failed"]),
});

export type GrabsEntered = zod.input<typeof GrabsEntered>;
export type GrabsEnteredOutput = zod.output<typeof GrabsEntered>;

export const GrabsFailure = zod.object({
  cause: zod.string().describe("Why the Grab failed, in words"),
  code: zod.enum([
    "indexer_unavailable",
    "indexer_removed",
    "indexer_stopped",
    "home_offline",
    "torrent_unreachable",
    "magnet_invalid",
    "no_metadata",
    "no_peer_source",
    "torrent_invalid",
    "infohash_mismatch",
    "torrent_v2_only",
    "download_failed",
    "marked_failed",
    "removed",
    "client_removed",
    "client_deleted",
    "goal_met",
    "no_video_file",
    "probe_failed",
    "name_taken",
    "name_too_long",
    "transfer_failed",
    "import_failed",
    "node_written_off",
    "root_changed",
    "canceled",
    "blocklisted",
    "release_fault",
    "client_error",
    "declined",
    "unreadable",
    "restored",
  ]),
  current: zod
    .boolean()
    .describe(
      "No later Grab is downloading any of the same files. Needs you lists a failure only while it is current.",
    ),
  message: zod.string(),
  needsYou: zod
    .boolean()
    .describe(
      "True when Needs you lists the failure. False for a cancel, for a failure SlipStream searches again by itself, and for a Manual Grab whose fetched torrent was on the Blocklist, because the Manual search sheet already showed that.",
    ),
  recovery: zod
    .string()
    .nullable()
    .describe("What to do next, in words; null when there is nothing to do"),
  stage: zod.enum(["fetching", "downloading", "importing"]),
});

export type GrabsFailure = zod.input<typeof GrabsFailure>;
export type GrabsFailureOutput = zod.output<typeof GrabsFailure>;

export const GrabsFailureAt = zod.object({
  at: zod.iso.datetime({ offset: true }),
  cause: zod.string().describe("Why the Grab failed, in words"),
  code: zod.enum([
    "indexer_unavailable",
    "indexer_removed",
    "indexer_stopped",
    "home_offline",
    "torrent_unreachable",
    "magnet_invalid",
    "no_metadata",
    "no_peer_source",
    "torrent_invalid",
    "infohash_mismatch",
    "torrent_v2_only",
    "download_failed",
    "marked_failed",
    "removed",
    "client_removed",
    "client_deleted",
    "goal_met",
    "no_video_file",
    "probe_failed",
    "name_taken",
    "name_too_long",
    "transfer_failed",
    "import_failed",
    "node_written_off",
    "root_changed",
    "canceled",
    "blocklisted",
    "release_fault",
    "client_error",
    "declined",
    "unreadable",
    "restored",
  ]),
  grabId: zod.uuid().nullable().describe("The failed Grab; null once it is pruned"),
});

export type GrabsFailureAt = zod.input<typeof GrabsFailureAt>;
export type GrabsFailureAtOutput = zod.output<typeof GrabsFailureAt>;

export const GrabsFetchWait = zod.object({
  sentence: zod
    .string()
    .describe(
      "Why the fetch waits, such as Waiting to fetch the .torrent from TorrentLeech. SlipStream retries at 14:20.",
    ),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When SlipStream retries; null while it waits for the Indexer's home Node"),
});

export type GrabsFetchWait = zod.input<typeof GrabsFetchWait>;
export type GrabsFetchWaitOutput = zod.output<typeof GrabsFetchWait>;

export const GrabsFoldGroup = zod.object({
  fault: zod.boolean().describe("A fault in the Releases, as opposed to a refusal"),
  words: zod.string().describe("Such as 8 are 4K, which no Target here takes."),
});

export type GrabsFoldGroup = zod.input<typeof GrabsFoldGroup>;
export type GrabsFoldGroupOutput = zod.output<typeof GrabsFoldGroup>;

export const GrabsFolded = zod.object({
  groups: zod.array(GrabsFoldGroup),
  line: zod.string().describe("Such as SlipStream wouldn't grab 14 more releases."),
});

export type GrabsFolded = zod.input<typeof GrabsFolded>;
export type GrabsFoldedOutput = zod.output<typeof GrabsFolded>;

export const GrabsGrabActions = zod.object({
  blocklistable: zod
    .boolean()
    .describe("A cancel can also put its Release on the Blocklist: its info hash is known"),
  cancel: zod.boolean().describe("cancelGrab can cancel it"),
  sendTo: zod.boolean().describe("sendGrabTo can send it to another client"),
});

export type GrabsGrabActions = zod.input<typeof GrabsGrabActions>;
export type GrabsGrabActionsOutput = zod.output<typeof GrabsGrabActions>;

export const grabsGrabImportPlacedMin = 0;

export const grabsGrabImportPlannedMin = 0;

export const grabsGrabImportSendingMin = 0;

export const grabsGrabImportWaitingMin = 0;

export const GrabsGrabImport = zod.object({
  id: zod.uuid(),
  placed: zod.int().min(grabsGrabImportPlacedMin).describe("Its files placed into the library"),
  planned: zod
    .int()
    .min(grabsGrabImportPlannedMin)
    .describe("Its files that are or were sending, placing, placed or waiting"),
  sending: zod.int().min(grabsGrabImportSendingMin).describe("Its files a Transfer is sending"),
  waiting: zod.int().min(grabsGrabImportWaitingMin).describe("Its files that wait for the Admin"),
  words: zod.string().describe("Its progress in words, such as Importing 6 of 10 episodes"),
});

export type GrabsGrabImport = zod.input<typeof GrabsGrabImport>;
export type GrabsGrabImportOutput = zod.output<typeof GrabsGrabImport>;

export const grabsMetadataSearchPeersMin = 0;

export const GrabsMetadataSearch = zod.object({
  endsAt: zod.iso
    .datetime({ offset: true })
    .describe("When the Grab fails unless a peer has sent the metadata"),
  peers: zod
    .int()
    .min(grabsMetadataSearchPeersMin)
    .describe("Peers connected at the Downloading Node's last response"),
});

export type GrabsMetadataSearch = zod.input<typeof GrabsMetadataSearch>;
export type GrabsMetadataSearchOutput = zod.output<typeof GrabsMetadataSearch>;

export const grabsProgressDoneMin = 0;

export const grabsProgressTotalMin = 0;

export const GrabsProgress = zod.object({
  done: zod.int().min(grabsProgressDoneMin).describe("Bytes downloaded"),
  total: zod.int().min(grabsProgressTotalMin).describe("Bytes wanted"),
});

export type GrabsProgress = zod.input<typeof GrabsProgress>;
export type GrabsProgressOutput = zod.output<typeof GrabsProgress>;

export const GrabsGrabTarget = zod.object({
  forced: zod
    .boolean()
    .describe("An Admin forced it: a file goes in even when it isn't an upgrade"),
  itemId: zod.uuid(),
  settled: zod
    .union([zod.literal("placed"), zod.literal("none"), zod.literal("declined"), zod.literal(null)])
    .nullable()
    .describe(
      "How the Grab finished at this Target: it placed a file, it placed none, or the Admin declined it. Null while the Grab is still downloading for it",
    ),
  targetId: zod.uuid(),
});

export type GrabsGrabTarget = zod.input<typeof GrabsGrabTarget>;
export type GrabsGrabTargetOutput = zod.output<typeof GrabsGrabTarget>;

export const grabsGrabReleaseSizeMin = 0;

export const GrabsGrab = zod.object({
  actions: GrabsGrabActions,
  chosenBecause: zod
    .union([GrabsChosenWhy, zod.null()])
    .describe("Why the decision chose its Release; null when the ranking alone chose it"),
  conversion: zod
    .union([GrabsConversion, zod.null()])
    .describe(
      "The Conversion that adjusts its imported file by its Target's After download choices, while unfinished or failed; null otherwise",
    ),
  createdAt: zod.iso.datetime({ offset: true }),
  downloadClient: zod
    .union([GrabsGrabClient, zod.null()])
    .describe(
      "Its Torrent's external Download Client, null for its Node's built-in client or until the .torrent is fetched",
    ),
  edition: zod
    .string()
    .describe("The Edition it was grabbed for: any when the Work takes any cut, else a cut key"),
  failure: GrabsFailure.exactOptional().describe("Why it failed, absent unless it did"),
  fetchNodeId: zod
    .uuid()
    .nullable()
    .describe(
      "The Node that fetched the .torrent: the Indexer's Searching Node, or the Downloading Node that got a magnet link's metadata from peers. Null until one did",
    ),
  fetchWait: GrabsFetchWait.exactOptional().describe(
    "Why fetching the .torrent waits on its Indexer, absent unless it does",
  ),
  foundBy: zod
    .enum(["search", "backlog", "rss", "failed_grab", "manual"])
    .describe(
      "What found its Release: a press of Search, Backlog search, RSS sync, a search again after a failed Grab, or an Admin in a Manual search",
    ),
  grabbedBy: zod.string().nullable().describe("A name, or the API key; null for a search's Grab"),
  history: zod
    .array(GrabsEntered)
    .describe("Each stage it entered, when it last entered it, oldest first"),
  id: zod.uuid(),
  import: zod
    .union([GrabsGrabImport, zod.null()])
    .describe("Its download's Import, from importing on; null before"),
  inFlight: zod
    .boolean()
    .describe(
      "It is neither imported nor failed, so it counts in Activity and no other Grab can download the same files",
    ),
  indexerId: zod
    .uuid()
    .nullable()
    .describe("The Indexer it was grabbed from, null once the Indexer is deleted"),
  infoHash: zod
    .string()
    .nullable()
    .describe("The v1 info hash in hex, null until the .torrent is fetched"),
  items: zod
    .array(zod.string())
    .describe("The ids of the Items its Release covers in the Work, in tree order"),
  manualSearchId: zod
    .uuid()
    .nullable()
    .describe(
      "The Manual search it came from; null for a search's Grab and once a later Manual search of the Work replaced it",
    ),
  metadata: GrabsMetadataSearch.exactOptional().describe(
    "The search for the magnet link's metadata, absent unless it is fetching from a magnet link and has asked its Downloading Node",
  ),
  nodeId: zod
    .uuid()
    .describe(
      "The Node that downloads it: the Indexer's home Node until the fetch, then the Downloading Node the fetch handed the .torrent to",
    ),
  overrides: zod
    .array(zod.string())
    .describe("Each choice the Admin made past the decision, as a sentence"),
  progress: GrabsProgress.exactOptional().describe(
    "The download's progress, absent unless it is downloading and its Node reported it",
  ),
  releaseFacts: GrabsReleaseFacts,
  releaseSize: zod.int().min(grabsGrabReleaseSizeMin),
  releaseTitle: zod.string(),
  rssIndexerName: zod
    .string()
    .nullable()
    .describe(
      "The Indexer whose feed RSS sync found it in; null unless foundBy is rss, and once the Indexer is deleted",
    ),
  searchId: zod
    .uuid()
    .nullable()
    .describe("The search run that made it; null for a Manual Grab and once the run is pruned"),
  source: zod
    .enum(["search", "manual", "rss"])
    .describe(
      "How it was chosen: by a search's decision, by an Admin in a Manual search, or by RSS sync's decision",
    ),
  stage: zod.enum(["fetching", "downloading", "importing", "imported", "failed"]),
  targetIds: zod.array(zod.string()).describe("The Targets it was grabbed for, in Profile order"),
  targets: zod
    .array(GrabsGrabTarget)
    .describe("Each Target of its Items it downloads for, in plan order"),
  torrentId: zod
    .uuid()
    .nullable()
    .describe("The Torrent it downloads, null until the .torrent is fetched"),
  trackerId: zod
    .uuid()
    .nullable()
    .describe("The Tracker its release came from, null for a Grab older than Trackers"),
  waitsFor: GrabsClientWait.exactOptional().describe(
    "The client a fetching Grab goes to, absent unless it waits for that client: its Node to be back online, or a pinned client that can't take it",
  ),
  workId: zod.uuid(),
});

export type GrabsGrab = zod.input<typeof GrabsGrab>;
export type GrabsGrabOutput = zod.output<typeof GrabsGrab>;

export const GrabsGrabList = zod.object({
  grabs: zod.array(GrabsGrab).describe("Newest first"),
});

export type GrabsGrabList = zod.input<typeof GrabsGrabList>;
export type GrabsGrabListOutput = zod.output<typeof GrabsGrabList>;

export const GrabsHeldCell = zod.object({
  grabId: zod.uuid(),
  stage: zod.enum(["fetching", "downloading", "importing"]),
  words: zod
    .string()
    .describe("Such as A Grab is downloading WEBDL-1080p · FLUX · 6.2 GB for 1080p."),
});

export type GrabsHeldCell = zod.input<typeof GrabsHeldCell>;
export type GrabsHeldCellOutput = zod.output<typeof GrabsHeldCell>;

export const GrabsGrabOffer = zod.object({
  cancels: zod
    .array(GrabsHeldCell)
    .describe("The Grabs downloading an Item and Target it would also download"),
  cells: zod
    .array(zod.string())
    .describe(
      "The Items and Targets a Grab of it alone downloads for, including any a Grab is already downloading. Send them back as the pick's cells.",
    ),
  edition: zod
    .union([GrabsEditionOverride, zod.null()])
    .describe("The Edition it is grabbed as; null unless that is another Edition than its cut's"),
  grabbable: zod
    .boolean()
    .describe(
      "Some Target accepts it and its Indexer would take it now. One on the Blocklist is grabbed only with unblock.",
    ),
  lifts: zod.array(GrabsWordedReason),
  outcome: zod.string().exactOptional().describe("What a Grab of it alone gets"),
  refusal: zod.string().exactOptional().describe("Why it can't be grabbed"),
  waits: zod
    .string()
    .exactOptional()
    .describe(
      "Why its Indexer won't take it now, such as TorrentLeech is at its grab limit until 14:05.",
    ),
});

export type GrabsGrabOffer = zod.input<typeof GrabsGrabOffer>;
export type GrabsGrabOfferOutput = zod.output<typeof GrabsGrabOffer>;

export const grabsGrabbingGrabbingMin = 0;

export const GrabsGrabbing = zod.object({
  grabbing: zod
    .int()
    .min(grabsGrabbingGrabbingMin)
    .describe("The Releases grabbed now. 0 when nothing waited, because the wait already ended"),
});

export type GrabsGrabbing = zod.input<typeof GrabsGrabbing>;
export type GrabsGrabbingOutput = zod.output<typeof GrabsGrabbing>;

export const grabsGroupStateLastFoundMin = 0;

export const grabsGroupStateLastGrabsMin = 0;

export const GrabsGroupState = zod.object({
  again: zod.boolean().describe("Queued again behind its own running search"),
  behind: zod
    .union([GrabsBehind, zod.null()])
    .describe("What it waits on; null when nothing holds it"),
  key: zod.string().describe("The search group's key, to compare and never to parse"),
  label: zod.string().describe("The group in words, such as season 3"),
  lane: zod
    .union([
      zod.literal("now"),
      zod.literal("request"),
      zod.literal("bulk"),
      zod.literal("backlog"),
      zod.literal(null),
    ])
    .nullable()
    .describe("The queued entry's lane, else the running search's; null while idle"),
  lastFound: zod
    .int()
    .min(grabsGroupStateLastFoundMin)
    .describe("The Releases its last search found"),
  lastGrabs: zod
    .int()
    .min(grabsGroupStateLastGrabsMin)
    .describe("The Grabs its last search made or joined"),
  lastResult: zod
    .union([
      zod.literal("grabbed"),
      zod.literal("waiting"),
      zod.literal("nothing_found"),
      zod.literal("nothing_acceptable"),
      zod.literal("no_indexer"),
      zod.literal("no_root"),
      zod.literal(null),
    ])
    .nullable()
    .describe("How its last search finished; null before one did"),
  lastSearchedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its last search finished; null before one did"),
  nextSearchAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When Backlog search searches it next; null while queued or searching, and while Backlog search is off",
    ),
  state: zod.enum(["idle", "queued", "searching"]),
  trigger: zod
    .union([
      zod.literal("search"),
      zod.literal("search_all"),
      zod.literal("add"),
      zod.literal("monitor"),
      zod.literal("profile"),
      zod.literal("editions"),
      zod.literal("retarget"),
      zod.literal("release_date"),
      zod.literal("refresh"),
      zod.literal("backlog"),
      zod.literal("failed_grab"),
      zod.literal("request"),
      zod.literal(null),
    ])
    .nullable()
    .describe("What queued it, else what started the running search; null while idle"),
});

export type GrabsGroupState = zod.input<typeof GrabsGroupState>;
export type GrabsGroupStateOutput = zod.output<typeof GrabsGroupState>;

export const GrabsIndexerGrabList = zod.object({
  grabs: zod.array(GrabsGrab).describe("Newest first"),
  nextOffset: zod.int().nullable().describe("The offset of the next page; null on the last"),
});

export type GrabsIndexerGrabList = zod.input<typeof GrabsIndexerGrabList>;
export type GrabsIndexerGrabListOutput = zod.output<typeof GrabsIndexerGrabList>;

export const GrabsIndexerLine = zod.object({
  automatic: zod.boolean().describe("Automatic search uses it"),
  done: zod.boolean().describe("It has an outcome for every Item it was asked about"),
  failed: zod.boolean().describe("A fault at the site, as opposed to a limit or no Releases"),
  indexerId: zod.uuid().nullable().describe("Null once the Indexer is deleted"),
  name: zod.string(),
  sentence: zod
    .string()
    .describe(
      "Its outcome in words, such as Limit reached until 14:05, or TorrentLeech searched 6 of 10 episodes. Its limit resets at 14:05.",
    ),
});

export type GrabsIndexerLine = zod.input<typeof GrabsIndexerLine>;
export type GrabsIndexerLineOutput = zod.output<typeof GrabsIndexerLine>;

export const GrabsItemRange = zod.object({
  first: zod.string().describe("The code of the first Item of the run, such as S02E01"),
  last: zod.string().describe("The code of the last Item of the run, the first's for a run of one"),
});

export type GrabsItemRange = zod.input<typeof GrabsItemRange>;
export type GrabsItemRangeOutput = zod.output<typeof GrabsItemRange>;

export const GrabsWaiting = zod.object({
  candidates: zod.int().min(1).describe("The Releases it holds"),
  cell: GrabsCellKey,
  until: zod.iso
    .datetime({ offset: true })
    .describe("When the wait ends and SlipStream grabs the best Release it holds"),
});

export type GrabsWaiting = zod.input<typeof GrabsWaiting>;
export type GrabsWaitingOutput = zod.output<typeof GrabsWaiting>;

export const grabsLeadOfMin = 0;

export const GrabsLead = zod.object({
  groupKey: zod
    .string()
    .nullable()
    .describe("The group the line is about; null for a waiting or idle Work"),
  of: zod
    .int()
    .min(grabsLeadOfMin)
    .describe("The Work's groups queued or searching, as in Searching season 3 of 10"),
  wait: zod
    .union([GrabsWaiting, zod.null()])
    .describe("The wait the line is about; null unless the Work only waits"),
});

export type GrabsLead = zod.input<typeof GrabsLead>;
export type GrabsLeadOutput = zod.output<typeof GrabsLead>;

export const GrabsLimitUntil = zod.object({
  indexerId: zod.uuid(),
  indexerName: zod.string(),
  starved: zod
    .boolean()
    .describe(
      "RSS sync uses all of its search limit, so Backlog search and Search all wait for it",
    ),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its search limit frees a search; null while starved"),
});

export type GrabsLimitUntil = zod.input<typeof GrabsLimitUntil>;
export type GrabsLimitUntilOutput = zod.output<typeof GrabsLimitUntil>;

export const GrabsTargetScore = zod.object({
  score: zod.int(),
  targetId: zod.uuid(),
});

export type GrabsTargetScore = zod.input<typeof GrabsTargetScore>;
export type GrabsTargetScoreOutput = zod.output<typeof GrabsTargetScore>;

export const grabsListedReleaseCopyOfMin = 0;

export const grabsListedReleasePositionMin = 0;

export const grabsListedReleaseSeedersMin = 0;

export const grabsListedReleaseSizeMin = 0;

export const GrabsListedRelease = zod.object({
  copyOf: zod
    .int()
    .min(grabsListedReleaseCopyOfMin)
    .nullable()
    .describe(
      "The position of the Release this is a copy of, listed by an Indexer of no better priority; null when it is no copy",
    ),
  covers: zod.array(zod.uuid()).describe("The Items of the Work it holds"),
  facts: GrabsReleaseFacts,
  formatIds: zod
    .array(zod.uuid())
    .describe(
      "The Custom Formats it matched of those the Work's Targets score, as the run saw them",
    ),
  indexerId: zod.uuid().nullable().describe("Null once the Indexer is deleted"),
  indexerName: zod.string().describe("The Indexer's name when the run started"),
  lostAt: zod
    .union([GrabsLostAt, zod.null()])
    .describe(
      "Where an outranked or kept Release lost to the reference Release; null for the others and for one that ties it at every step",
    ),
  outcome: zod
    .enum(["grabbed", "not_taken", "outranked", "kept", "refused", "waiting"])
    .describe(
      "grabbed is the run's Grab. not_taken ranked above it, but its Indexer had stopped, reached its limit or no longer listed it. outranked ranked below it. kept ranked, but the run grabbed nothing. refused has a refusal of its own, or no Target accepts it. waiting is a candidate SlipStream keeps during a Target's Hold, until it grabs the best one.",
    ),
  position: zod
    .int()
    .min(grabsListedReleasePositionMin)
    .describe("Its place in the order the Indexers listed the run's Releases"),
  rank: zod
    .int()
    .min(1)
    .nullable()
    .describe(
      "Its place among the releases some Target accepts, from 1; null for one no Target accepts",
    ),
  reasons: zod
    .array(GrabsWordedReason)
    .describe("Its own refusals, then the failures and notes at each Target, in Profile order"),
  scores: zod
    .array(GrabsTargetScore)
    .describe("Its score at each Target it was judged at, in Profile order"),
  seeders: zod.int().min(grabsListedReleaseSeedersMin),
  size: zod.int().min(grabsListedReleaseSizeMin).describe("Bytes"),
  title: zod.string(),
});

export type GrabsListedRelease = zod.input<typeof GrabsListedRelease>;
export type GrabsListedReleaseOutput = zod.output<typeof GrabsListedRelease>;

export const GrabsManualCell = zod.object({
  edition: zod.string().min(1).describe("The Edition at the Item's Target: any, or a cut key"),
  itemId: zod.uuid(),
  targetId: zod.uuid(),
});

export type GrabsManualCell = zod.input<typeof GrabsManualCell>;
export type GrabsManualCellOutput = zod.output<typeof GrabsManualCell>;

export const GrabsManualScope = zod.object({
  cell: GrabsManualCell.exactOptional().describe(
    "The one Item and Target it plans for, absent for a wider scope",
  ),
  itemIds: zod.array(zod.uuid()),
  levelIds: zod.array(zod.uuid()).describe("Each level stands for every Item under it"),
});

export type GrabsManualScope = zod.input<typeof GrabsManualScope>;
export type GrabsManualScopeOutput = zod.output<typeof GrabsManualScope>;

export const GrabsPinned = zod.object({
  key: zod.string().describe("The key of the row it fills"),
  pin: zod.string(),
});

export type GrabsPinned = zod.input<typeof GrabsPinned>;
export type GrabsPinnedOutput = zod.output<typeof GrabsPinned>;

export const GrabsPlanPick = zod.object({
  cells: zod
    .array(zod.string())
    .describe(
      "The Items and Targets it downloads for, its row's first leading. Send them back as the pick's cells.",
    ),
  edition: zod
    .union([GrabsEditionOverride, zod.null()])
    .describe("The Edition it is grabbed as; null unless that is another Edition than its cut's"),
  lifts: zod
    .array(GrabsWordedReason)
    .describe(
      "The soft refusals it is grabbed past; send their codes and Targets back as the pick's lifts",
    ),
  release: GrabsReleaseDetails,
  routed: zod
    .string()
    .exactOptional()
    .describe(
      "The client Tracker routing sends it to, such as qBittorrent on Den; absent while no Node can take it",
    ),
});

export type GrabsPlanPick = zod.input<typeof GrabsPlanPick>;
export type GrabsPlanPickOutput = zod.output<typeof GrabsPlanPick>;

export const GrabsPlanRow = zod.object({
  cause: zod
    .string()
    .exactOptional()
    .describe(
      "For an Item and Target no release covers, its plain cause, such as No Indexer listed a 720p release.",
    ),
  choices: zod
    .array(GrabsChoice)
    .describe("Every other release that could download its first Item and Target, ranked"),
  failure: zod
    .string()
    .exactOptional()
    .describe("For a failed Item and Target, its last Grab's failure"),
  key: zod
    .string()
    .describe(
      "The row's first Item and Target, stable while it leads the row. A pin chosen from its choices replaces the pin with this key.",
    ),
  missing: zod
    .string()
    .exactOptional()
    .describe("For an Item and Target no release covers, such as Missing: 720p for E05."),
  outcome: zod
    .string()
    .exactOptional()
    .describe("What a Grab of it gets, such as It gets you 1080p and 720p for E05."),
  pick: zod
    .union([GrabsPlanPick, zod.null()])
    .describe("Null for an Item and Target no release covers"),
  pinned: zod.boolean().describe("Its Release was swapped in by a pin"),
});

export type GrabsPlanRow = zod.input<typeof GrabsPlanRow>;
export type GrabsPlanRowOutput = zod.output<typeof GrabsPlanRow>;

export const GrabsPlan = zod.object({
  headline: zod.string(),
  held: zod
    .array(GrabsHeldCell)
    .describe("The Items and Targets a Grab is already downloading, which the plan leaves out"),
  rows: zod
    .array(GrabsPlanRow)
    .describe(
      "Each Grab and each Item and Target no release covers, in the order the plan walks them",
    ),
});

export type GrabsPlan = zod.input<typeof GrabsPlan>;
export type GrabsPlanOutput = zod.output<typeof GrabsPlan>;

export const grabsManualSearchReleaseCountMin = 0;

export const GrabsManualSearch = zod.object({
  folded: GrabsFolded.describe("The Releases SlipStream wouldn't grab, in groups"),
  id: zod.uuid(),
  indexers: zod.array(GrabsIndexerLine),
  line: zod.string().describe("Such as Searching 6 Indexers. 4 have responded."),
  pins: zod.array(GrabsPinned).describe("The pins still in effect; send these next"),
  plan: GrabsPlan,
  query: zod
    .string()
    .nullable()
    .describe("The typed query; null when each run sent its Item's terms"),
  queryable: zod.boolean().describe("The scope is one Item, so a typed query can search it"),
  releaseCount: zod
    .int()
    .min(grabsManualSearchReleaseCountMin)
    .describe("How many Releases listManualSearchReleases lists"),
  scope: GrabsManualScope.describe(
    "What it was started for; no levels, Items or Target for the whole Work",
  ),
  searching: zod.boolean().describe("An Indexer asked hasn't responded yet"),
  startedAt: zod.iso.datetime({ offset: true }),
  startedBy: zod.string().describe("A name, or the API key"),
  title: zod.string().describe("The scope in words"),
});

export type GrabsManualSearch = zod.input<typeof GrabsManualSearch>;
export type GrabsManualSearchOutput = zod.output<typeof GrabsManualSearch>;

export const GrabsManualStarted = zod.object({
  manualSearchId: zod.uuid(),
});

export type GrabsManualStarted = zod.input<typeof GrabsManualStarted>;
export type GrabsManualStartedOutput = zod.output<typeof GrabsManualStarted>;

export const grabsOfferQualityMin = 0;

export const GrabsOffer = zod.object({
  grab: GrabsGrabOffer,
  quality: zod
    .int()
    .min(grabsOfferQualityMin)
    .describe("Its quality's place in its best Target's tiers, for sorting; higher is better"),
  rank: zod
    .int()
    .min(1)
    .nullable()
    .describe("Its place in the ranking from 1; null when no Target accepts it"),
  release: GrabsReleaseDetails,
  score: zod.int().describe("Its score at its best Target"),
});

export type GrabsOffer = zod.input<typeof GrabsOffer>;
export type GrabsOfferOutput = zod.output<typeof GrabsOffer>;

export const GrabsOfferList = zod.object({
  releases: zod.array(GrabsOffer).describe("One per group of copies, in rank order"),
});

export type GrabsOfferList = zod.input<typeof GrabsOfferList>;
export type GrabsOfferListOutput = zod.output<typeof GrabsOfferList>;

export const GrabsPickProblem = zod.object({
  code: zod.enum([
    "pick_conflict",
    "cell_held",
    "pick_changed",
    "not_taken",
    "not_grabbable",
    "grab_busy",
    "download_client_field_refused",
    "node_not_downloading",
  ]),
  detail: zod.string(),
  grabId: zod
    .uuid()
    .exactOptional()
    .describe("cell_held: the Grab downloading that Item and Target"),
});

export type GrabsPickProblem = zod.input<typeof GrabsPickProblem>;
export type GrabsPickProblemOutput = zod.output<typeof GrabsPickProblem>;

export const GrabsPickResult = zod.object({
  grabId: zod.uuid().nullable().describe("Null when the pick was refused"),
  problem: zod.union([GrabsPickProblem, zod.null()]).describe("Null when the pick made a Grab"),
});

export type GrabsPickResult = zod.input<typeof GrabsPickResult>;
export type GrabsPickResultOutput = zod.output<typeof GrabsPickResult>;

export const GrabsPickResults = zod.object({
  results: zod.array(GrabsPickResult).describe("One for each pick, in the order sent"),
});

export type GrabsPickResults = zod.input<typeof GrabsPickResults>;
export type GrabsPickResultsOutput = zod.output<typeof GrabsPickResults>;

export const GrabsQueueChanged = zod.object({
  workIds: zod.array(zod.string()),
});

export type GrabsQueueChanged = zod.input<typeof GrabsQueueChanged>;
export type GrabsQueueChangedOutput = zod.output<typeof GrabsQueueChanged>;

export const grabsQueueStatusQueuedMin = 0;

export const grabsQueueStatusSearchingMin = 0;

export const GrabsQueueStatus = zod.object({
  limits: zod
    .array(GrabsLimitUntil)
    .describe("Each Indexer whose search limit holds queued searches"),
  nextBacklogAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When Backlog search runs next; null while Backlog search is off"),
  queued: zod.int().min(grabsQueueStatusQueuedMin).describe("Search groups queued"),
  searching: zod.int().min(grabsQueueStatusSearchingMin).describe("Search groups searching now"),
});

export type GrabsQueueStatus = zod.input<typeof GrabsQueueStatus>;
export type GrabsQueueStatusOutput = zod.output<typeof GrabsQueueStatus>;

export const grabsQueuedCanceledCanceledMin = 0;

export const GrabsQueuedCanceled = zod.object({
  canceled: zod
    .int()
    .min(grabsQueuedCanceledCanceledMin)
    .describe("The queued searches canceled. A search already running finishes"),
});

export type GrabsQueuedCanceled = zod.input<typeof GrabsQueuedCanceled>;
export type GrabsQueuedCanceledOutput = zod.output<typeof GrabsQueuedCanceled>;

export const GrabsQueuedGroup = zod.object({
  itemIds: zod
    .array(zod.uuid())
    .describe("The group's wanted Items the press searches, in tree order"),
  key: zod.string().describe("The search group's key, to compare and never to parse"),
  label: zod.string().describe("The group in words, such as season 3"),
  state: zod
    .enum(["queued", "merged"])
    .describe("merged is a group already queued or searching with this scope"),
});

export type GrabsQueuedGroup = zod.input<typeof GrabsQueuedGroup>;
export type GrabsQueuedGroupOutput = zod.output<typeof GrabsQueuedGroup>;

export const GrabsReason = zod.object({
  attribute: zod
    .enum(["hdr", "video_codec", "audio_codec", "channels", "language"])
    .exactOptional()
    .describe("The attribute a failed filter rules on"),
  code: zod
    .enum([
      "wrong_work",
      "wrong_item",
      "wrong_title",
      "cut_not_wanted",
      "quality_not_in_target",
      "filter",
      "size_below",
      "size_above",
      "size_not_checked",
      "score_below_minimum",
      "not_an_upgrade",
      "repack_other_group",
      "blocklisted",
      "not_aired",
      "tried",
    ])
    .describe(
      "Why the release was refused, or a note on it. wrong_item is a release whose title names another Item, no Item, or none of the searched Items. wrong_title is a release whose title or year doesn't match the Work's. blocklisted is a release whose info hash is on the Blocklist. not_aired is a pack listing an Item that hasn't aired, its value the Item's code. tried is a release a failed Grab of the Work already tried.",
    ),
  soft: zod
    .boolean()
    .describe(
      "Whether the reason keeps only an automatic search from grabbing the release. A Manual search can grab past it. False for a hard refusal and for a note.",
    ),
  targetId: zod
    .uuid()
    .exactOptional()
    .describe("The Target whose verdict it is, absent for wrong_work, wrong_item and wrong_title"),
  value: zod
    .string()
    .exactOptional()
    .describe(
      "The value a filter failed on, the quality a Target doesn't accept, the cut the Edition doesn't include, the score under the minimum, what a wrong_item title names, such as S01E02, or the title and year a wrong_title release gives, such as Heat (1986)",
    ),
});

export type GrabsReason = zod.input<typeof GrabsReason>;
export type GrabsReasonOutput = zod.output<typeof GrabsReason>;

export const GrabsReleaseList = zod.object({
  releases: zod
    .array(GrabsListedRelease)
    .describe("Ranked ones first, in rank order, then the rest in the order they were listed"),
});

export type GrabsReleaseList = zod.input<typeof GrabsReleaseList>;
export type GrabsReleaseListOutput = zod.output<typeof GrabsReleaseList>;

export const grabsSearchIndexerReleasesMin = 0;

export const GrabsSearchIndexer = zod.object({
  indexerId: zod.uuid().nullable().describe("Null once the Indexer is deleted"),
  name: zod.string().describe("The Indexer's name when the run started"),
  outcome: zod
    .union([
      zod.literal("found"),
      zod.literal("no_releases"),
      zod.literal("limited"),
      zod.literal("failing"),
      zod.literal("stopped"),
      zod.literal("waiting"),
      zod.literal("late"),
      zod.literal("limit_reached"),
      zod.literal("no_categories"),
      zod.literal("removed"),
      zod.literal("rss_only"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Null while its search runs"),
  releases: zod.int().min(grabsSearchIndexerReleasesMin).describe("The Releases it found"),
  sentence: zod.string().describe("The outcome in words, such as Limit reached until 14:05"),
});

export type GrabsSearchIndexer = zod.input<typeof GrabsSearchIndexer>;
export type GrabsSearchIndexerOutput = zod.output<typeof GrabsSearchIndexer>;

export const grabsSearchCandidatesMin = 0;

export const grabsSearchGrabsMin = 0;

export const GrabsSearch = zod.object({
  candidates: zod
    .int()
    .min(grabsSearchCandidatesMin)
    .describe("The Releases the Indexers found, each Release listed twice counted once"),
  finishedAt: zod.iso.datetime({ offset: true }).nullable().describe("Null while the run searches"),
  grabIds: zod
    .array(zod.uuid())
    .describe(
      "The Grabs the run made, then those it joined: the decision's, or the rerun's once a dropped Grab reran it",
    ),
  grabs: zod
    .int()
    .min(grabsSearchGrabsMin)
    .describe("The Grabs it made or joined when it finished, still counted once one is pruned"),
  groupKey: zod
    .string()
    .nullable()
    .describe(
      "The search group the run searched, to compare and never to parse; null for a Manual search's run",
    ),
  groupLabel: zod
    .string()
    .nullable()
    .describe(
      "The group in words, such as season 3; null for a Manual search's run, and until its Content Type names its groups",
    ),
  id: zod.uuid(),
  indexers: zod
    .array(GrabsSearchIndexer)
    .describe("Each Indexer the run asked or skipped, by priority"),
  itemIds: zod.array(zod.uuid()).describe("The Items the run searched"),
  lane: zod
    .union([
      zod.literal("now"),
      zod.literal("request"),
      zod.literal("bulk"),
      zod.literal("backlog"),
      zod.literal(null),
    ])
    .nullable()
    .describe("The lane it was queued in; null for a Manual search's run"),
  notes: zod
    .array(GrabsReason)
    .describe(
      "The grabbed Release's notes, such as size_not_checked, for each Target it was grabbed for",
    ),
  outcome: zod
    .union([
      zod.literal("grabbed"),
      zod.literal("waiting"),
      zod.literal("nothing_found"),
      zod.literal("nothing_acceptable"),
      zod.literal("no_indexer"),
      zod.literal("no_root"),
      zod.literal("listed"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "Null while the run searches. waiting is a run that waits out a Target's Hold for a better Release. nothing_found is a run that found no Release, and nothing_acceptable one whose Releases fit no Target. no_indexer is a run that no Indexer responded to, and no_root one whose Work had no reachable root. listed is a Manual search's run, which takes nothing.",
    ),
  startedAt: zod.iso.datetime({ offset: true }),
  trigger: zod
    .union([
      zod.literal("search"),
      zod.literal("search_all"),
      zod.literal("add"),
      zod.literal("monitor"),
      zod.literal("profile"),
      zod.literal("editions"),
      zod.literal("retarget"),
      zod.literal("release_date"),
      zod.literal("refresh"),
      zod.literal("backlog"),
      zod.literal("failed_grab"),
      zod.literal("rss"),
      zod.literal("request"),
      zod.literal(null),
    ])
    .nullable()
    .describe("What started it; null for a Manual search's run"),
});

export type GrabsSearch = zod.input<typeof GrabsSearch>;
export type GrabsSearchOutput = zod.output<typeof GrabsSearch>;

export const GrabsSearchChanged = zod.object({
  manualSearchId: zod
    .uuid()
    .nullable()
    .describe("The Manual search the run belongs to; null for an automatic run"),
  searchId: zod.uuid(),
  workId: zod.uuid(),
});

export type GrabsSearchChanged = zod.input<typeof GrabsSearchChanged>;
export type GrabsSearchChangedOutput = zod.output<typeof GrabsSearchChanged>;

export const GrabsSearchList = zod.object({
  searches: zod.array(GrabsSearch).describe("Newest first"),
});

export type GrabsSearchList = zod.input<typeof GrabsSearchList>;
export type GrabsSearchListOutput = zod.output<typeof GrabsSearchList>;

export const GrabsSearchQueued = zod.object({
  groups: zod.array(GrabsQueuedGroup).describe("Each search group the press queued, in tree order"),
});

export type GrabsSearchQueued = zod.input<typeof GrabsSearchQueued>;
export type GrabsSearchQueuedOutput = zod.output<typeof GrabsSearchQueued>;

export const grabsSearchScopeItemIdsMax = 20000;

export const grabsSearchScopeLevelIdsMax = 20000;

export const GrabsSearchScope = zod.object({
  itemIds: zod.array(zod.uuid()).max(grabsSearchScopeItemIdsMax),
  levelIds: zod
    .array(zod.uuid())
    .max(grabsSearchScopeLevelIdsMax)
    .describe("Each level stands for every Item under it"),
});

export type GrabsSearchScope = zod.input<typeof GrabsSearchScope>;
export type GrabsSearchScopeOutput = zod.output<typeof GrabsSearchScope>;

export const GrabsSearchSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "Backlog search and how often it runs, RSS sync, how long a search waits for each Indexer and when SlipStream stops searching again after failed Grabs",
    ),
});

export type GrabsSearchSettings = zod.input<typeof GrabsSearchSettings>;
export type GrabsSearchSettingsOutput = zod.output<typeof GrabsSearchSettings>;

export const grabsWantedFilterContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const GrabsWantedFilter = zod.object({
  contentType: zod
    .string()
    .regex(grabsWantedFilterContentTypeRegExp)
    .exactOptional()
    .describe("Left out, every Content Type"),
  reasons: zod
    .array(zod.enum(["failed", "missing", "upgrade", "gone"]))
    .nullish()
    .describe("Left out, every reason but gone"),
});

export type GrabsWantedFilter = zod.input<typeof GrabsWantedFilter>;
export type GrabsWantedFilterOutput = zod.output<typeof GrabsWantedFilter>;

export const GrabsSeveralBody = zod.object({
  wanted: GrabsWantedFilter.exactOptional().describe(
    "Every Work Wanted lists for this filter; send this or workIds",
  ),
  workIds: zod.array(zod.uuid()).nullish().describe("The Works to search; send this or wanted"),
});

export type GrabsSeveralBody = zod.input<typeof GrabsSeveralBody>;
export type GrabsSeveralBodyOutput = zod.output<typeof GrabsSeveralBody>;

export const GrabsWorkOutcome = zod.object({
  outcome: zod.enum(["queued", "merged", "skipped"]),
  reason: zod
    .union([
      zod.literal("nothing_wanted"),
      zod.literal("gone_only"),
      zod.literal("no_root"),
      zod.literal("not_searchable"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Why it was skipped; null unless skipped"),
  workId: zod.uuid(),
});

export type GrabsWorkOutcome = zod.input<typeof GrabsWorkOutcome>;
export type GrabsWorkOutcomeOutput = zod.output<typeof GrabsWorkOutcome>;

export const grabsSeveralQueuedLeftGoneMin = 0;

export const grabsSeveralQueuedMergedMin = 0;

export const grabsSeveralQueuedQueuedMin = 0;

export const GrabsSeveralQueued = zod.object({
  leftGone: zod
    .int()
    .min(grabsSeveralQueuedLeftGoneMin)
    .describe("Works left out because only gone files want a Release"),
  merged: zod
    .int()
    .min(grabsSeveralQueuedMergedMin)
    .describe("Works whose every group was already queued or searching"),
  queued: zod
    .int()
    .min(grabsSeveralQueuedQueuedMin)
    .describe("Works with at least one group newly queued"),
  works: zod.array(GrabsWorkOutcome).describe("One per Work, in request order"),
});

export type GrabsSeveralQueued = zod.input<typeof GrabsSeveralQueued>;
export type GrabsSeveralQueuedOutput = zod.output<typeof GrabsSeveralQueued>;

export const grabsStartManualItemIdsMax = 20000;

export const grabsStartManualLevelIdsMax = 20000;

export const grabsStartManualQueryMax = 200;

export const GrabsStartManual = zod.object({
  again: zod
    .boolean()
    .exactOptional()
    .describe("Start a new search even when the Work's Manual search has this scope and query"),
  cell: GrabsManualCell.exactOptional().describe(
    "One Item and Target to plan for; send it without levelIds and itemIds",
  ),
  itemIds: zod.array(zod.uuid()).max(grabsStartManualItemIdsMax).exactOptional(),
  levelIds: zod
    .array(zod.uuid())
    .max(grabsStartManualLevelIdsMax)
    .exactOptional()
    .describe("Each level stands for every Item under it"),
  query: zod
    .string()
    .max(grabsStartManualQueryMax)
    .exactOptional()
    .describe(
      "Text every Indexer searches for in place of the Item's terms; only for a scope of one Item",
    ),
});

export type GrabsStartManual = zod.input<typeof GrabsStartManual>;
export type GrabsStartManualOutput = zod.output<typeof GrabsStartManual>;

export const GrabsStopped = zod.object({
  cell: GrabsCellKey,
  failures: zod.array(GrabsFailureAt).describe("The failed Grabs that stopped it, oldest first"),
  nextSearchAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When Backlog search searches it next; null while Backlog search is off"),
});

export type GrabsStopped = zod.input<typeof GrabsStopped>;
export type GrabsStoppedOutput = zod.output<typeof GrabsStopped>;

export const grabsWantedWorkContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const GrabsWantedWork = zod.object({
  contentType: zod.string().regex(grabsWantedWorkContentTypeRegExp),
  id: zod.uuid(),
  label: zod.string(),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route for its poster, without a size; null when it has none"),
});

export type GrabsWantedWork = zod.input<typeof GrabsWantedWork>;
export type GrabsWantedWorkOutput = zod.output<typeof GrabsWantedWork>;

export const GrabsWantedRow = zod.object({
  lastResult: zod
    .union([
      zod.literal("grabbed"),
      zod.literal("waiting"),
      zod.literal("nothing_found"),
      zod.literal("nothing_acceptable"),
      zod.literal("no_indexer"),
      zod.literal("no_root"),
      zod.literal(null),
    ])
    .nullable()
    .describe("How its last search finished; null before one did"),
  lastSearchedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its last search finished; null before one did"),
  nextSearchAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When Backlog search searches it next; null for a gone row, which only a press searches, and while Backlog search is off",
    ),
  others: zod
    .record(zod.string(), zod.int())
    .describe("The count of Items under each other reason, by reason"),
  ranges: zod
    .array(GrabsItemRange)
    .describe("The Items it lists, as runs in tree order; empty for a Work of one Item"),
  reason: zod
    .enum(["failed", "missing", "upgrade", "gone"])
    .describe("The reason the row lists, the first in this order the Work has"),
  state: zod.enum(["idle", "queued", "searching"]),
  work: GrabsWantedWork,
});

export type GrabsWantedRow = zod.input<typeof GrabsWantedRow>;
export type GrabsWantedRowOutput = zod.output<typeof GrabsWantedRow>;

export const grabsWantedPageLeftGoneMin = 0;

export const grabsWantedPageTotalMin = 0;

export const GrabsWantedPage = zod.object({
  leftGone: zod
    .int()
    .min(grabsWantedPageLeftGoneMin)
    .describe("Works with only gone files, left out unless the filter asks for gone"),
  next: zod.string().nullable().describe("The cursor of the next page; null on the last"),
  rows: zod.array(GrabsWantedRow).describe("In the sort's order, ties by Work id"),
  status: GrabsQueueStatus,
  total: zod.int().min(grabsWantedPageTotalMin).describe("The Works the filter lists"),
});

export type GrabsWantedPage = zod.input<typeof GrabsWantedPage>;
export type GrabsWantedPageOutput = zod.output<typeof GrabsWantedPage>;

export const GrabsWorkSearching = zod.object({
  groups: zod.array(GrabsGroupState).describe("Each search group of the Work, in tree order"),
  lead: GrabsLead.describe("The one line the Work's header shows"),
  stops: zod
    .array(GrabsStopped)
    .describe("Each Item and Target SlipStream stopped searching again for after failed Grabs"),
  waits: zod
    .array(GrabsWaiting)
    .describe("Each Item and Target waiting for a better Release, by when it grabs"),
});

export type GrabsWorkSearching = zod.input<typeof GrabsWorkSearching>;
export type GrabsWorkSearchingOutput = zod.output<typeof GrabsWorkSearching>;

export const HandoverAbandon = zod.object({
  offered: zod.boolean().describe("The Admin may finish the change without the other machine"),
  since: zod.iso.datetime({ offset: true }).describe("When this machine last reached the other"),
});

export type HandoverAbandon = zod.input<typeof HandoverAbandon>;
export type HandoverAbandonOutput = zod.output<typeof HandoverAbandon>;

export const HandoverAsk = zod.object({
  kind: zod
    .enum(["cantConnect", "straggler"])
    .describe(
      "cantConnect is a Worker that can't connect to the target; straggler is a Worker that hasn't connected to its Controller since an earlier change",
    ),
  name: zod.string(),
  nodeId: zod.uuid(),
});

export type HandoverAsk = zod.input<typeof HandoverAsk>;
export type HandoverAskOutput = zod.output<typeof HandoverAsk>;

export const HandoverPairFact = zod.object({
  a: zod.string().describe("A Node's name"),
  b: zod.string().describe("The other Node's name"),
  count: zod.int(),
});

export type HandoverPairFact = zod.input<typeof HandoverPairFact>;
export type HandoverPairFactOutput = zod.output<typeof HandoverPairFact>;

export const HandoverDetails = zod.object({
  allConnect: zod.boolean().describe("Every live Worker can connect to the target"),
  homeFolderBecomesDestination: zod
    .boolean()
    .describe("The Controller's Backups folder becomes a Backup destination"),
  mediaServers: zod
    .array(zod.string())
    .describe("The Media Servers whose fallback address is tested again after the change"),
  need: zod.int().describe("Bytes the target needs free"),
  nodeLinkTransfers: zod
    .array(HandoverPairFact)
    .describe(
      "The pairs of Nodes whose Transfers go through the Node link, neither of them the target",
    ),
  pagesThroughTarget: zod
    .boolean()
    .describe("The two machines share no network, so pages load through the target"),
  postersAgain: zod.boolean().describe("The target downloads posters and artwork again"),
  relayHttpsPauses: zod
    .boolean()
    .describe("HTTPS through the Relay Node pauses until the target has its certificate"),
  targetFree: zod.int().describe("Bytes free on the target"),
  targetVersion: zod.string(),
});

export type HandoverDetails = zod.input<typeof HandoverDetails>;
export type HandoverDetailsOutput = zod.output<typeof HandoverDetails>;

export const HandoverMailTell = zod.object({
  host: zod.string(),
  port: zod.int(),
});

export type HandoverMailTell = zod.input<typeof HandoverMailTell>;
export type HandoverMailTellOutput = zod.output<typeof HandoverMailTell>;

export const HandoverRefusal = zod.object({
  free: zod.int().exactOptional().describe("Bytes free on the target; set when reason is space"),
  need: zod.int().exactOptional().describe("Bytes the target needs free; set when reason is space"),
  reason: zod.enum([
    "not_a_worker",
    "offline",
    "version",
    "restoring",
    "updating",
    "wiping",
    "changing",
    "reconciling",
    "superseded",
    "space",
    "unanswered",
  ]),
  selfVersion: zod.string().exactOptional().describe("Set when reason is version"),
  targetVersion: zod.string().exactOptional().describe("Set when reason is version"),
});

export type HandoverRefusal = zod.input<typeof HandoverRefusal>;
export type HandoverRefusalOutput = zod.output<typeof HandoverRefusal>;

export const HandoverTells = zod.object({
  certificateFiles: zod
    .string()
    .exactOptional()
    .describe("The certificate file path the target can't open"),
  mail: HandoverMailTell.exactOptional().describe(
    "The mail server the target can't reach; absent when it can or none is set",
  ),
  offline: zod.array(zod.string()).describe("The names of the Workers that are offline"),
  onlyOnTarget: zod.boolean().describe("Every Backup destination is on the target"),
  rollback: zod
    .string()
    .exactOptional()
    .describe("The version Roll back offers now, which the change stops offering"),
  timeZone: zod
    .boolean()
    .describe("The two machines' clocks differ and no time zone is set, so the start needs one"),
});

export type HandoverTells = zod.input<typeof HandoverTells>;
export type HandoverTellsOutput = zod.output<typeof HandoverTells>;

export const HandoverPreview = zod.object({
  asks: zod
    .array(HandoverAsk)
    .describe(
      "The Workers the Admin must continue without, those that can't connect first, each by name",
    ),
  bytes: zod.int().describe("The size of the library the target receives"),
  case: zod.enum(["refused", "asks", "ready"]),
  details: HandoverDetails,
  estimateSeconds: zod.int().describe("About how long the Controller is paused"),
  refusal: HandoverRefusal.exactOptional().describe(
    "Why the Node can't become the Controller; set when case is refused",
  ),
  self: zod.string().describe("The name of the Controller now"),
  target: zod.string().describe("The name of the Node that becomes the Controller"),
  tells: HandoverTells,
});

export type HandoverPreview = zod.input<typeof HandoverPreview>;
export type HandoverPreviewOutput = zod.output<typeof HandoverPreview>;

export const HandoverProgress = zod.object({
  abandon: HandoverAbandon,
  id: zod.string(),
  leftSeconds: zod
    .int()
    .exactOptional()
    .describe("About how long the copy still takes; Admins only, while shipping"),
  peer: zod.string().describe("The other machine's name"),
  rate: zod.number().exactOptional().describe("Bytes a second; Admins only, while shipping"),
  reason: zod
    .enum([
      "canceled",
      "stalled",
      "backup_failed",
      "receiver_refused",
      "receiver_restarted",
      "staging_failed",
      "crashed",
      "abandoned",
    ])
    .exactOptional()
    .describe("Why the change didn't finish; set at aborted and abandoned"),
  self: zod.string().describe("This machine's name"),
  sent: zod.int().exactOptional().describe("Bytes copied; Admins only, while shipping"),
  side: zod
    .enum(["sender", "receiver"])
    .describe("sender is the Controller giving the library, receiver the Node taking it"),
  stage: zod.enum([
    "pausing",
    "freezing",
    "shipping",
    "committed",
    "stepping-down",
    "aborted",
    "abandoned",
    "receiving",
    "staged",
    "swapping",
    "swapped",
    "going",
    "swapping-back",
  ]),
  total: zod.int().exactOptional().describe("Bytes to copy; Admins only, while shipping"),
  until: zod.iso.datetime({ offset: true }).describe("When the pause should end"),
});

export type HandoverProgress = zod.input<typeof HandoverProgress>;
export type HandoverProgressOutput = zod.output<typeof HandoverProgress>;

export const HandoverStarted = zod.object({
  id: zod.string().describe("The change's id"),
});

export type HandoverStarted = zod.input<typeof HandoverStarted>;
export type HandoverStartedOutput = zod.output<typeof HandoverStarted>;

export const HealthAction = zod.object({
  href: zod.string().exactOptional(),
  kind: zod
    .enum(["check", "run", "link"])
    .describe("check: Check now on the item; run: Run now on taskId; link: a page in the web"),
  label: zod.string().exactOptional().describe("The link's words"),
  taskId: zod.string().exactOptional(),
});

export type HealthAction = zod.input<typeof HealthAction>;
export type HealthActionOutput = zod.output<typeof HealthAction>;

export const HealthCategoryID = zod.enum([
  "storage",
  "library",
  "nodes",
  "download-clients",
  "media-servers",
  "remote-access",
  "seeding",
  "indexers",
  "subtitles",
  "scheduled-tasks",
  "backups",
  "updates",
  "notifications",
]);

export type HealthCategoryID = zod.input<typeof HealthCategoryID>;
export type HealthCategoryIDOutput = zod.output<typeof HealthCategoryID>;

export const HealthFact = zod.object({
  at: zod.iso.datetime({ offset: true }).exactOptional(),
  bytes: zod.int().exactOptional(),
  label: zod.string(),
  text: zod.string().exactOptional().describe("Exactly one of text, bytes and at is present"),
});

export type HealthFact = zod.input<typeof HealthFact>;
export type HealthFactOutput = zod.output<typeof HealthFact>;

export const HealthItem = zod.object({
  action: zod.union([HealthAction, zod.null()]).describe("Its one action, null when it has none"),
  changedAt: zod.iso.datetime({ offset: true }).describe("When its level last changed"),
  detail: zod.array(HealthFact),
  key: zod.string().describe("Stable within its category and safe as one path segment"),
  level: zod.enum(["warn", "fail"]),
  since: zod.iso.datetime({ offset: true }).describe("When it first appeared at any level"),
  subject: zod.string(),
  text: zod.string().describe("What to do first"),
  unsure: zod.boolean().describe("SlipStream couldn't check it, so it shows the last known state"),
});

export type HealthItem = zod.input<typeof HealthItem>;
export type HealthItemOutput = zod.output<typeof HealthItem>;

export const HealthCategory = zod.object({
  canCheck: zod.boolean().describe("It has a Check now"),
  id: HealthCategoryID,
  items: zod.array(HealthItem).describe("Errors first, then the oldest"),
  label: zod.string(),
  level: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe("Its worst item's level, null while it has none"),
  phrase: zod.string().describe("The label inside a sentence, such as storage"),
  unread: zod
    .string()
    .exactOptional()
    .describe(
      "Why its last check failed. Its items then show their last known state. Absent while checks succeed",
    ),
});

export type HealthCategory = zod.input<typeof HealthCategory>;
export type HealthCategoryOutput = zod.output<typeof HealthCategory>;

export const HealthChanged = zod.object({
  categories: zod.array(zod.string()),
});

export type HealthChanged = zod.input<typeof HealthChanged>;
export type HealthChangedOutput = zod.output<typeof HealthChanged>;

export const HealthPointer = zod.object({
  category: HealthCategoryID,
  key: zod.string(),
  text: zod.string(),
});

export type HealthPointer = zod.input<typeof HealthPointer>;
export type HealthPointerOutput = zod.output<typeof HealthPointer>;

export const HealthReport = zod.object({
  categories: zod.array(HealthCategory).describe("In page order"),
  first: zod
    .union([HealthPointer, zod.null()])
    .describe(
      "The item the Health summary names first: the worst, then the oldest, then in page order; null while nothing is wrong",
    ),
  level: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe("The worst level over every category, null while nothing is wrong"),
});

export type HealthReport = zod.input<typeof HealthReport>;
export type HealthReportOutput = zod.output<typeof HealthReport>;

export const HealthUnreached = zod.object({
  key: zod.string().exactOptional().describe("The item it was for; absent for a whole category"),
  words: zod.string().describe("What couldn't be reached, as a sentence"),
});

export type HealthUnreached = zod.input<typeof HealthUnreached>;
export type HealthUnreachedOutput = zod.output<typeof HealthUnreached>;

export const HealthChecked = zod.object({
  report: HealthReport.describe("What is wrong right after the check"),
  unreached: zod
    .array(HealthUnreached)
    .describe("What the check couldn't reach; those items stay as they were"),
});

export type HealthChecked = zod.input<typeof HealthChecked>;
export type HealthCheckedOutput = zod.output<typeof HealthChecked>;

export const HealthNotReporting = zod.object({
  errorBelow: zod
    .union([SettingAmount, zod.null()])
    .describe("Its own error level, null while it follows the global one"),
  mount: zod.string(),
  nodeId: zod.uuid(),
  nodeName: zod.string(),
  warnBelow: zod
    .union([SettingAmount, zod.null()])
    .describe("Its own warning level, null while it follows the global one"),
});

export type HealthNotReporting = zod.input<typeof HealthNotReporting>;
export type HealthNotReportingOutput = zod.output<typeof HealthNotReporting>;

export const HealthSettings = zod.object({
  errorBelow: SettingSpaceField,
  warnBelow: SettingSpaceField,
});

export type HealthSettings = zod.input<typeof HealthSettings>;
export type HealthSettingsOutput = zod.output<typeof HealthSettings>;

export const HealthSettingsInputBody = zod.object({
  errorBelow: zod
    .union([SettingAmount, zod.null()])
    .exactOptional()
    .describe("null resets it to its default"),
  warnBelow: zod
    .union([SettingAmount, zod.null()])
    .exactOptional()
    .describe("null resets it to its default"),
});

export type HealthSettingsInputBody = zod.input<typeof HealthSettingsInputBody>;
export type HealthSettingsInputBodyOutput = zod.output<typeof HealthSettingsInputBody>;

export const HealthVolume = zod.object({
  errorBelow: SettingSpaceField.describe(
    "Its own error level, the default while it follows the global one",
  ),
  errorBytes: zod.int().describe("The error level it follows, in bytes"),
  free: zod.int().describe("The bytes SlipStream may write"),
  level: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe("Its Storage item's level, null while it has none"),
  live: zod
    .boolean()
    .describe(
      "Its Node is connected and on the Controller's version, so its figures are current. Otherwise they're from sampledAt",
    ),
  mount: zod.string().describe("As its Node names it, such as D:\\ or /mnt/media"),
  name: zod.string().describe("Such as D: (Media)"),
  nodeId: zod.uuid(),
  nodeName: zod.string(),
  sampledAt: zod.iso.datetime({ offset: true }),
  skipsWarning: zod
    .boolean()
    .describe("Its error level is at or above its warning level, so it goes straight to error"),
  total: zod.int(),
  warnBelow: SettingSpaceField.describe(
    "Its own warning level, the default while it follows the global one",
  ),
  warnBytes: zod.int().describe("The warning level it follows, in bytes"),
});

export type HealthVolume = zod.input<typeof HealthVolume>;
export type HealthVolumeOutput = zod.output<typeof HealthVolume>;

export const HealthVolumeInputBody = zod.object({
  errorBelow: zod
    .union([SettingAmount, zod.null()])
    .exactOptional()
    .describe("null makes it follow the global level"),
  mount: zod.string().min(1),
  nodeId: zod.uuid(),
  warnBelow: zod
    .union([SettingAmount, zod.null()])
    .exactOptional()
    .describe("null makes it follow the global level"),
});

export type HealthVolumeInputBody = zod.input<typeof HealthVolumeInputBody>;
export type HealthVolumeInputBodyOutput = zod.output<typeof HealthVolumeInputBody>;

export const HealthVolumeList = zod.object({
  notReporting: zod
    .array(HealthNotReporting)
    .describe("Volumes with levels of their own that no Node reports now, by Node then mount"),
  volumes: zod.array(HealthVolume).describe("Every volume a Node reports, by Node then mount"),
});

export type HealthVolumeList = zod.input<typeof HealthVolumeList>;
export type HealthVolumeListOutput = zod.output<typeof HealthVolumeList>;

export const HistoryChanged = zod.object({});

export type HistoryChanged = zod.input<typeof HistoryChanged>;
export type HistoryChangedOutput = zod.output<typeof HistoryChanged>;

export const HistoryCleared = zod.object({});

export type HistoryCleared = zod.input<typeof HistoryCleared>;
export type HistoryClearedOutput = zod.output<typeof HistoryCleared>;

export const HistoryFile = zod.object({
  items: zod.array(zod.string()).describe("Such as Episode 1"),
  placedBy: zod
    .string()
    .describe("How the file was placed: a placed-by value of GET /works/{workId}/files"),
  quality: zod.string(),
  replaced: zod.string().describe("The qualities it replaced, in words; empty for none"),
  replacedLabel: zod.string().describe("The label of the file it replaced; empty for none"),
});

export type HistoryFile = zod.input<typeof HistoryFile>;
export type HistoryFileOutput = zod.output<typeof HistoryFile>;

export const HistoryKind = zod.object({
  kind: zod.string(),
  label: zod.string(),
});

export type HistoryKind = zod.input<typeof HistoryKind>;
export type HistoryKindOutput = zod.output<typeof HistoryKind>;

export const HistoryGroup = zod.object({
  group: zod.enum([
    "grabs",
    "imports",
    "library",
    "subtitles",
    "health",
    "backups",
    "moves",
    "conversions",
    "requests",
    "updates",
    "trash",
  ]),
  kinds: zod.array(HistoryKind),
  label: zod.string(),
});

export type HistoryGroup = zod.input<typeof HistoryGroup>;
export type HistoryGroupOutput = zod.output<typeof HistoryGroup>;

export const HistoryHealthItem = zod.object({
  level: zod.enum(["warn", "fail"]),
  subject: zod.string(),
  text: zod.string(),
});

export type HistoryHealthItem = zod.input<typeof HistoryHealthItem>;
export type HistoryHealthItemOutput = zod.output<typeof HistoryHealthItem>;

export const HistoryKindsAnswer = zod.object({
  groups: zod.array(HistoryGroup).describe("In filter order"),
});

export type HistoryKindsAnswer = zod.input<typeof HistoryKindsAnswer>;
export type HistoryKindsAnswerOutput = zod.output<typeof HistoryKindsAnswer>;

export const HistoryLinks = zod.object({
  grab: zod
    .uuid()
    .nullable()
    .describe("The Grab it is about; null for none, and once that Grab is deleted"),
  health: zod
    .string()
    .nullable()
    .describe(
      "The key, <category>.<key>, of a one-item Health entry's item while it is on Health; null otherwise",
    ),
  import: zod
    .uuid()
    .nullable()
    .describe("The Import it is about; null for none, and once that Import is deleted"),
});

export type HistoryLinks = zod.input<typeof HistoryLinks>;
export type HistoryLinksOutput = zod.output<typeof HistoryLinks>;

export const historyWorkSummaryContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const HistoryWorkSummary = zod.object({
  contentType: zod.string().regex(historyWorkSummaryContentTypeRegExp),
  id: zod.uuid(),
  label: zod.string(),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route for its poster, without a size; null when it has none"),
});

export type HistoryWorkSummary = zod.input<typeof HistoryWorkSummary>;
export type HistoryWorkSummaryOutput = zod.output<typeof HistoryWorkSummary>;

export const HistoryListEntry = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When it was captured"),
  group: zod.enum([
    "grabs",
    "imports",
    "library",
    "subtitles",
    "health",
    "backups",
    "moves",
    "conversions",
    "requests",
    "updates",
    "trash",
  ]),
  id: zod.int(),
  kind: zod.string().describe("A kind GET /history/kinds lists"),
  links: HistoryLinks,
  tone: zod.enum(["info", "good", "warn", "fail"]),
  words: zod.string().describe("Such as Imported 10 episodes of Severance"),
  work: zod
    .union([HistoryWorkSummary, zod.null()])
    .describe("The one Work it is about; null for none or many, and once that Work is deleted"),
});

export type HistoryListEntry = zod.input<typeof HistoryListEntry>;
export type HistoryListEntryOutput = zod.output<typeof HistoryListEntry>;

export const HistoryListed = zod.object({
  entries: zod.array(HistoryListEntry).describe("Newest first"),
  next: zod.int().nullable().describe("The before of the next page; null on the last page"),
});

export type HistoryListed = zod.input<typeof HistoryListed>;
export type HistoryListedOutput = zod.output<typeof HistoryListed>;

export const HistoryStageAt = zod.object({
  at: zod.iso.datetime({ offset: true }),
  stage: zod.string().describe("A stage of GET /grabs"),
});

export type HistoryStageAt = zod.input<typeof HistoryStageAt>;
export type HistoryStageAtOutput = zod.output<typeof HistoryStageAt>;

export const HistoryOneEntry = zod.object({
  entry: HistoryListEntry,
  files: zod.array(HistoryFile).describe("Each file an Import placed"),
  health: zod.array(HistoryHealthItem).describe("A Health entry's items"),
  lines: zod.array(zod.string()).describe("Whole sentences, with times in zone and hourCycle"),
  stages: zod.array(HistoryStageAt).describe("Each stage a failed Grab reached, in order"),
});

export type HistoryOneEntry = zod.input<typeof HistoryOneEntry>;
export type HistoryOneEntryOutput = zod.output<typeof HistoryOneEntry>;

export const historySentenceNeedsYouMin = 0;
export const historySentenceNeedsYouMax = 100;

export const HistorySentence = zod.object({
  needsYou: zod
    .int()
    .min(historySentenceNeedsYouMin)
    .max(historySentenceNeedsYouMax)
    .describe("The failed Grabs that need attention, at most 100; 0 when the words count the week"),
  words: zod.string(),
});

export type HistorySentence = zod.input<typeof HistorySentence>;
export type HistorySentenceOutput = zod.output<typeof HistorySentence>;

export const MediaserversNodeRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type MediaserversNodeRef = zod.input<typeof MediaserversNodeRef>;
export type MediaserversNodeRefOutput = zod.output<typeof MediaserversNodeRef>;

export const MediaserversHolderView = zod.object({
  current: zod.boolean().describe("This Node is the server's Connect from Node now"),
  fetchedAt: zod.iso.datetime({ offset: true }),
  node: MediaserversNodeRef,
});

export type MediaserversHolderView = zod.input<typeof MediaserversHolderView>;
export type MediaserversHolderViewOutput = zod.output<typeof MediaserversHolderView>;

export const HoldersOutputBody = zod.object({
  holders: zod
    .array(MediaserversHolderView)
    .describe(
      "Every Node that fetched the server's credential, newest first. A Worker that fetched a Jellyfin or Emby key holds it until the key is replaced on the server",
    ),
});

export type HoldersOutputBody = zod.input<typeof HoldersOutputBody>;
export type HoldersOutputBodyOutput = zod.output<typeof HoldersOutputBody>;

export const HomeWork = zod.object({
  backdropUrl: zod
    .string()
    .nullable()
    .describe("The artwork route without a size; null when it has none"),
  contentType: zod.string(),
  failed: zod.boolean().describe("Its status is failed, so it never tints Home"),
  id: zod.uuid(),
  label: zod.string(),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route without a size; null when it has none"),
});

export type HomeWork = zod.input<typeof HomeWork>;
export type HomeWorkOutput = zod.output<typeof HomeWork>;

export const HomeArrival = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When SlipStream imported its last file"),
  importId: zod.uuid(),
  words: zod.string().describe("What it did, such as Imported 10 episodes · 2 upgrades"),
  work: HomeWork,
});

export type HomeArrival = zod.input<typeof HomeArrival>;
export type HomeArrivalOutput = zod.output<typeof HomeArrival>;

export const HomeJob = zod.object({
  grab: GrabsGrab,
  torrent: zod
    .union([DownloadclientsTorrentRow, zod.null()])
    .describe(
      "Its Torrent as the Torrents view lists it, without queuePosition; null until the .torrent is fetched",
    ),
  work: HomeWork,
});

export type HomeJob = zod.input<typeof HomeJob>;
export type HomeJobOutput = zod.output<typeof HomeJob>;

export const homeJobsMovingMin = 0;

export const HomeJobs = zod.object({
  moving: zod.int().min(homeJobsMovingMin).describe("Every moving Grab"),
  rows: zod
    .array(HomeJob)
    .describe("The moving Grabs, nearest Available first, at most Rows on Home"),
});

export type HomeJobs = zod.input<typeof HomeJobs>;
export type HomeJobsOutput = zod.output<typeof HomeJobs>;

export const HomeMoveNeed = zod.object({
  batchId: zod.uuid(),
  kind: zod.enum(["failed", "waiting"]),
  since: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When it began to wait; absent for a failed Move"),
  switchNow: zod.boolean().describe("Whether Switch now can end its wait"),
  unitId: zod.uuid(),
  words: zod
    .string()
    .describe(
      "What happened and what to do, such as Heat (1995) has waited 1 hour to switch to den. Someone is playing it on a Media Server.",
    ),
  work: HomeWork,
});

export type HomeMoveNeed = zod.input<typeof HomeMoveNeed>;
export type HomeMoveNeedOutput = zod.output<typeof HomeMoveNeed>;

export const HomeNeed = zod.object({
  grab: GrabsGrab,
  wait: zod
    .union([FilesWaitingNeed, zod.null()])
    .describe("What it waits on, as the Work page words it; null for a failed Grab"),
  work: HomeWork,
});

export type HomeNeed = zod.input<typeof HomeNeed>;
export type HomeNeedOutput = zod.output<typeof HomeNeed>;

export const HomeTrashNeed = zod.object({
  waiting: zod.int().min(1),
  words: zod.string().describe("Such as 3 changes from TRaSH Guides need your review."),
});

export type HomeTrashNeed = zod.input<typeof HomeTrashNeed>;
export type HomeTrashNeedOutput = zod.output<typeof HomeTrashNeed>;

export const homeNeedsYouFailedMin = 0;
export const homeNeedsYouFailedMax = 100;

export const homeNeedsYouWaitingMin = 0;

export const HomeNeedsYou = zod.object({
  failed: zod
    .int()
    .min(homeNeedsYouFailedMin)
    .max(homeNeedsYouFailedMax)
    .describe("Failed Grabs that need attention, counted up to 100; 100 means 100 or more"),
  moves: zod
    .array(HomeMoveNeed)
    .describe(
      "Moves that failed, or waited past the moves.needsYouAfter setting, newest first, at most Rows on Home",
    ),
  rows: zod.array(HomeNeed).describe("Newest first, at most Rows on Home"),
  trash: zod
    .union([HomeTrashNeed, zod.null()])
    .describe(
      "The changes from TRaSH Guides waiting for the Admin's review, which the TRaSH Guides section lists; null while none wait",
    ),
  waiting: zod.int().min(homeNeedsYouWaitingMin).describe("Grabs that wait on an Admin"),
});

export type HomeNeedsYou = zod.input<typeof HomeNeedsYou>;
export type HomeNeedsYouOutput = zod.output<typeof HomeNeedsYou>;

export const homeTodayImportedMin = 0;

export const homeTodayUpgradedMin = 0;

export const HomeToday = zod.object({
  imported: zod
    .int()
    .min(homeTodayImportedMin)
    .describe(
      "Finished Imports, other than upgrades, that imported a file at or after the time in the since parameter",
    ),
  upgraded: zod
    .int()
    .min(homeTodayUpgradedMin)
    .describe(
      "Finished Imports that imported a file at or after the time in the since parameter and whose every file replaced one",
    ),
});

export type HomeToday = zod.input<typeof HomeToday>;
export type HomeTodayOutput = zod.output<typeof HomeToday>;

export const HomeRecent = zod.object({
  rows: zod.array(HomeArrival).describe("Finished Imports, newest first, at most Rows on Home"),
  today: HomeToday,
});

export type HomeRecent = zod.input<typeof HomeRecent>;
export type HomeRecentOutput = zod.output<typeof HomeRecent>;

export const HomeRelayOutage = zod.object({
  name: zod.string(),
  nodeId: zod.uuid(),
  routes: zod
    .array(zod.string())
    .describe("The names of the routes through it, which don't work while it is offline"),
});

export type HomeRelayOutage = zod.input<typeof HomeRelayOutage>;
export type HomeRelayOutageOutput = zod.output<typeof HomeRelayOutage>;

export const HomeSettings = zod.object({
  settings: zod.array(SettingField).describe("Rows on Home"),
});

export type HomeSettings = zod.input<typeof HomeSettings>;
export type HomeSettingsOutput = zod.output<typeof HomeSettings>;

export const HomeSettingsChanged = zod.object({});

export type HomeSettingsChanged = zod.input<typeof HomeSettingsChanged>;
export type HomeSettingsChangedOutput = zod.output<typeof HomeSettingsChanged>;

export const HomeSummary = zod.object({
  jobs: HomeJobs,
  needsYou: HomeNeedsYou,
  recent: HomeRecent,
  relay: zod
    .union([HomeRelayOutage, zod.null()])
    .describe(
      "The Relay Node while it has been offline past the Offline grace; null while it is online or no Node has the Relaying Role",
    ),
});

export type HomeSummary = zod.input<typeof HomeSummary>;
export type HomeSummaryOutput = zod.output<typeof HomeSummary>;

export const identityAccountDisplayNameMax = 100;

export const identityAccountEmailMax = 254;

export const IdentityAccount = zod.object({
  admin: zod.boolean(),
  displayName: zod.string().min(1).max(identityAccountDisplayNameMax),
  email: zod.email().max(identityAccountEmailMax),
  id: zod.uuid(),
});

export type IdentityAccount = zod.input<typeof IdentityAccount>;
export type IdentityAccountOutput = zod.output<typeof IdentityAccount>;

export const IdentityPinState = zod.object({
  state: zod
    .enum(["fine", "waiting", "off", "unset"])
    .describe("unset: no PIN yet, until a Reset link sets one"),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When the wait ends, while it waits"),
});

export type IdentityPinState = zod.input<typeof IdentityPinState>;
export type IdentityPinStateOutput = zod.output<typeof IdentityPinState>;

export const identityAccountRowDisplayNameMax = 100;

export const identityAccountRowEmailMax = 254;

export const IdentityAccountRow = zod.object({
  admin: zod.boolean(),
  disabled: zod.boolean().describe("Turned off: it can't sign in and holds no session"),
  displayName: zod.string().min(1).max(identityAccountRowDisplayNameMax),
  email: zod
    .email()
    .max(identityAccountRowEmailMax)
    .exactOptional()
    .describe("Absent for an Account with no email"),
  id: zod.uuid(),
  lastSignInAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("Absent until it first signs in"),
  passkeyCount: zod.int(),
  pin: IdentityPinState,
});

export type IdentityAccountRow = zod.input<typeof IdentityAccountRow>;
export type IdentityAccountRowOutput = zod.output<typeof IdentityAccountRow>;

export const IdentityPasskey = zod.object({
  createdAt: zod.iso.datetime({ offset: true }),
  host: zod.string().describe("The host name the passkey is registered for"),
  id: zod.uuid(),
  lastUsedAt: zod.iso.datetime({ offset: true }).exactOptional(),
  name: zod.string(),
});

export type IdentityPasskey = zod.input<typeof IdentityPasskey>;
export type IdentityPasskeyOutput = zod.output<typeof IdentityPasskey>;

export const IdentitySessionRow = zod.object({
  address: zod.string().describe("The client address it signed in from"),
  createdAt: zod.iso.datetime({ offset: true }),
  current: zod.boolean().describe("The session making this request"),
  device: zod.string().describe("Such as Safari on iPhone, from the browser at sign-in"),
  id: zod.uuid(),
  lastSeenAt: zod.iso.datetime({ offset: true }),
});

export type IdentitySessionRow = zod.input<typeof IdentitySessionRow>;
export type IdentitySessionRowOutput = zod.output<typeof IdentitySessionRow>;

export const IdentityAccountDetail = zod.object({
  account: IdentityAccountRow,
  passkeys: zod.array(IdentityPasskey),
  sessions: zod.array(IdentitySessionRow),
});

export type IdentityAccountDetail = zod.input<typeof IdentityAccountDetail>;
export type IdentityAccountDetailOutput = zod.output<typeof IdentityAccountDetail>;

export const IdentityAccountRows = zod.object({
  accounts: zod.array(IdentityAccountRow),
});

export type IdentityAccountRows = zod.input<typeof IdentityAccountRows>;
export type IdentityAccountRowsOutput = zod.output<typeof IdentityAccountRows>;

export const IdentityAccountsChanged = zod.object({});

export type IdentityAccountsChanged = zod.input<typeof IdentityAccountsChanged>;
export type IdentityAccountsChangedOutput = zod.output<typeof IdentityAccountsChanged>;

export const IdentityAddress = zod.object({
  address: zod.string().describe("The origin links are built on, empty until set"),
  suggestedAddress: zod
    .string()
    .describe(
      "The address this request reached SlipStream at, or this machine's name when that was an IP address",
    ),
});

export type IdentityAddress = zod.input<typeof IdentityAddress>;
export type IdentityAddressOutput = zod.output<typeof IdentityAddress>;

export const identityAddressChangeAddressMax = 2048;

export const IdentityAddressChange = zod.object({
  address: zod.string().max(identityAddressChangeAddressMax),
});

export type IdentityAddressChange = zod.input<typeof IdentityAddressChange>;
export type IdentityAddressChangeOutput = zod.output<typeof IdentityAddressChange>;

export const IdentityAddressChanged = zod.object({});

export type IdentityAddressChanged = zod.input<typeof IdentityAddressChanged>;
export type IdentityAddressChangedOutput = zod.output<typeof IdentityAddressChanged>;

export const IdentityApiKeyMade = zod.object({
  createdAt: zod.iso.datetime({ offset: true }),
});

export type IdentityApiKeyMade = zod.input<typeof IdentityApiKeyMade>;
export type IdentityApiKeyMadeOutput = zod.output<typeof IdentityApiKeyMade>;

export const IdentityCeremony = zod.object({
  ceremony: zod.string().describe("The id the finish carries in its path"),
  options: zod
    .unknown()
    .describe(
      "PublicKeyCredentialCreationOptionsJSON for a registration, PublicKeyCredentialRequestOptionsJSON for an assertion: the browser's parseCreationOptionsFromJSON or parseRequestOptionsFromJSON takes it",
    ),
});

export type IdentityCeremony = zod.input<typeof IdentityCeremony>;
export type IdentityCeremonyOutput = zod.output<typeof IdentityCeremony>;

export const identityClaimBodyDisplayNameMax = 100;

export const identityClaimBodyEmailMax = 254;

export const identityClaimBodyPinRegExp = new RegExp("^[0-9]{4}$");

export const IdentityClaimBody = zod.object({
  displayName: zod.string().min(1).max(identityClaimBodyDisplayNameMax),
  email: zod.email().max(identityClaimBodyEmailMax),
  pin: zod.string().regex(identityClaimBodyPinRegExp),
});

export type IdentityClaimBody = zod.input<typeof IdentityClaimBody>;
export type IdentityClaimBodyOutput = zod.output<typeof IdentityClaimBody>;

export const IdentityDeadLink = zod.object({
  adminName: zod
    .string()
    .exactOptional()
    .describe(
      "Who to ask: absent for unknown, which names nobody, and for a link the API key or the host command issued",
    ),
  expiresAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("Every reason but unknown"),
  issuedAt: zod.iso.datetime({ offset: true }).exactOptional().describe("Every reason but unknown"),
  reason: zod.enum(["unknown", "withdrawn", "expired", "used"]),
  state: zod.enum(["dead"]),
});

export type IdentityDeadLink = zod.input<typeof IdentityDeadLink>;
export type IdentityDeadLinkOutput = zod.output<typeof IdentityDeadLink>;

export const MailOutcome = zod.object({
  detail: zod
    .string()
    .exactOptional()
    .describe("The mail server's reply, or why it didn't respond, when the email failed"),
  outcome: zod.enum(["sent", "failed", "not-set-up"]),
});

export type MailOutcome = zod.input<typeof MailOutcome>;
export type MailOutcomeOutput = zod.output<typeof MailOutcome>;

export const IdentityEmailChangeStarted = zod.object({
  email: MailOutcome.describe("What became of the confirmation link's email to the new address"),
});

export type IdentityEmailChangeStarted = zod.input<typeof IdentityEmailChangeStarted>;
export type IdentityEmailChangeStartedOutput = zod.output<typeof IdentityEmailChangeStarted>;

export const IdentityGrantedLimit = zod.object({
  contentType: zod.string(),
  noun: zod.string().describe("The Content Type's plural noun, such as Movies"),
  present: zod.boolean().describe("False once Members can no longer request the Content Type"),
  weekly: zod
    .int()
    .nullable()
    .describe("Requests a week approved automatically; null for No limit"),
});

export type IdentityGrantedLimit = zod.input<typeof IdentityGrantedLimit>;
export type IdentityGrantedLimitOutput = zod.output<typeof IdentityGrantedLimit>;

export const IdentityGrantedRequests = zod.object({
  autoApprove: zod.boolean(),
  limits: zod
    .array(IdentityGrantedLimit)
    .describe("A Content Type left out uses the default limit"),
});

export type IdentityGrantedRequests = zod.input<typeof IdentityGrantedRequests>;
export type IdentityGrantedRequestsOutput = zod.output<typeof IdentityGrantedRequests>;

export const IdentityGrantedServer = zod.object({
  kind: zod.string().describe("The kind's product name, such as Plex"),
  name: zod.string(),
  plexHome: zod
    .boolean()
    .describe(
      "Plex only: true adds the Member to the Plex Home; false shares the server as a friend",
    ),
  present: zod.boolean().describe("False once the server is removed"),
  server: zod.uuid(),
  shareAtSignIn: zod
    .boolean()
    .describe("Plex only: the library is shared as soon as the Member signs in to Plex"),
  shown: zod
    .boolean()
    .describe(
      "Whether Show to Members is on. A server that is off isn't offered when the link is used",
    ),
});

export type IdentityGrantedServer = zod.input<typeof IdentityGrantedServer>;
export type IdentityGrantedServerOutput = zod.output<typeof IdentityGrantedServer>;

export const IdentityIssuedResetLink = zod.object({
  email: MailOutcome,
  url: zod.url().describe("The link itself, shown only in this response"),
});

export type IdentityIssuedResetLink = zod.input<typeof IdentityIssuedResetLink>;
export type IdentityIssuedResetLinkOutput = zod.output<typeof IdentityIssuedResetLink>;

export const IdentityPendingLink = zod.object({
  email: zod.email(),
  expiresAt: zod.iso.datetime({ offset: true }),
  id: zod.uuid(),
  issuedAt: zod.iso.datetime({ offset: true }),
  issuedBy: zod
    .string()
    .exactOptional()
    .describe("The Admin who issued it; absent for the API key"),
  mediaServers: zod.array(IdentityGrantedServer).describe("The Media Servers the link offers"),
  requests: zod
    .union([IdentityGrantedRequests, zod.null()])
    .describe(
      "The Member's request settings the link offers; null when it offers none, and the defaults apply",
    ),
});

export type IdentityPendingLink = zod.input<typeof IdentityPendingLink>;
export type IdentityPendingLinkOutput = zod.output<typeof IdentityPendingLink>;

export const IdentityIssuedSignupLink = zod.object({
  dropped: zod
    .array(zod.string())
    .nullish()
    .describe(
      "Send again only: the names of what the old link offered that the new one doesn't, Media Servers first. A Media Server drops out when it is removed or no longer shown to Members, a Content Type's limit when Members can no longer request that type",
    ),
  email: MailOutcome,
  link: IdentityPendingLink,
  url: zod.url().describe("The link itself, to copy"),
});

export type IdentityIssuedSignupLink = zod.input<typeof IdentityIssuedSignupLink>;
export type IdentityIssuedSignupLinkOutput = zod.output<typeof IdentityIssuedSignupLink>;

export const IdentityNoun = zod.object({
  many: zod.string(),
  one: zod.string(),
});

export type IdentityNoun = zod.input<typeof IdentityNoun>;
export type IdentityNounOutput = zod.output<typeof IdentityNoun>;

export const identityLibraryCountWorksMin = 0;

export const IdentityLibraryCount = zod.object({
  contentType: zod.string(),
  noun: IdentityNoun,
  works: zod.int().min(identityLibraryCountWorksMin),
});

export type IdentityLibraryCount = zod.input<typeof IdentityLibraryCount>;
export type IdentityLibraryCountOutput = zod.output<typeof IdentityLibraryCount>;

export const IdentityOfferedServer = zod.object({
  kind: zod.string().describe("The kind's product name, such as Plex"),
  name: zod.string(),
});

export type IdentityOfferedServer = zod.input<typeof IdentityOfferedServer>;
export type IdentityOfferedServerOutput = zod.output<typeof IdentityOfferedServer>;

export const IdentityLiveLink = zod.object({
  adminName: zod
    .string()
    .exactOptional()
    .describe("Who issued the link; absent when the API key or the host command did"),
  email: zod
    .email()
    .describe("Where the link went: the Account's email, or the new one it confirms"),
  expiresAt: zod.iso.datetime({ offset: true }),
  library: zod
    .array(IdentityLibraryCount)
    .exactOptional()
    .describe("Signup links only: Works ready to watch by Content Type"),
  mail: zod.boolean().describe("Mail is set up, so Joining offers the email row"),
  mediaServers: zod
    .array(IdentityOfferedServer)
    .exactOptional()
    .describe(
      "Signup links only: the Media Servers the link offers that are still shown to Members. Absent on Reset and email links",
    ),
  posters: zod
    .array(zod.string())
    .exactOptional()
    .describe("Signup links only: up to 16 poster image paths, newest first"),
  requests: zod
    .boolean()
    .exactOptional()
    .describe("Signup links only: whether Members can request anything now"),
  serverName: zod.string(),
  setPin: zod
    .boolean()
    .exactOptional()
    .describe("Reset links only: the Account has no PIN yet, so the page reads Set your PIN"),
  state: zod.enum(["live"]),
});

export type IdentityLiveLink = zod.input<typeof IdentityLiveLink>;
export type IdentityLiveLinkOutput = zod.output<typeof IdentityLiveLink>;

export const IdentityLinkView = zod.discriminatedUnion("state", [
  IdentityLiveLink,
  IdentityDeadLink,
]);

export type IdentityLinkView = zod.input<typeof IdentityLinkView>;
export type IdentityLinkViewOutput = zod.output<typeof IdentityLinkView>;

export const IdentityLinksChanged = zod.object({});

export type IdentityLinksChanged = zod.input<typeof IdentityLinksChanged>;
export type IdentityLinksChangedOutput = zod.output<typeof IdentityLinksChanged>;

export const IdentityPasskeyRows = zod.object({
  passkeys: zod.array(IdentityPasskey),
});

export type IdentityPasskeyRows = zod.input<typeof IdentityPasskeyRows>;
export type IdentityPasskeyRowsOutput = zod.output<typeof IdentityPasskeyRows>;

export const IdentityPasskeysChanged = zod.object({
  account: zod.uuid(),
});

export type IdentityPasskeysChanged = zod.input<typeof IdentityPasskeysChanged>;
export type IdentityPasskeysChangedOutput = zod.output<typeof IdentityPasskeysChanged>;

export const IdentityPendingLinks = zod.object({
  links: zod.array(IdentityPendingLink),
});

export type IdentityPendingLinks = zod.input<typeof IdentityPendingLinks>;
export type IdentityPendingLinksOutput = zod.output<typeof IdentityPendingLinks>;

export const identityPinChangeCurrentRegExp = new RegExp("^[0-9]{4}$");
export const identityPinChangeNewRegExp = new RegExp("^[0-9]{4}$");

export const IdentityPinChange = zod.object({
  current: zod
    .string()
    .regex(identityPinChangeCurrentRegExp)
    .exactOptional()
    .describe("The current PIN, left out only by a session that must set a new PIN"),
  new: zod.string().regex(identityPinChangeNewRegExp),
});

export type IdentityPinChange = zod.input<typeof IdentityPinChange>;
export type IdentityPinChangeOutput = zod.output<typeof IdentityPinChange>;

export const identityReconfirmationPinRegExp = new RegExp("^[0-9]{4}$");

export const IdentityReconfirmation = zod.object({
  pin: zod.string().regex(identityReconfirmationPinRegExp),
});

export type IdentityReconfirmation = zod.input<typeof IdentityReconfirmation>;
export type IdentityReconfirmationOutput = zod.output<typeof IdentityReconfirmation>;

export const identityRegeneratedAPIKeyApiKeyRegExp = new RegExp("^ssk_[A-Za-z0-9_-]{43}$");

export const IdentityRegeneratedAPIKey = zod.object({
  apiKey: zod.string().regex(identityRegeneratedAPIKeyApiKeyRegExp),
  createdAt: zod.iso.datetime({ offset: true }),
});

export type IdentityRegeneratedAPIKey = zod.input<typeof IdentityRegeneratedAPIKey>;
export type IdentityRegeneratedAPIKeyOutput = zod.output<typeof IdentityRegeneratedAPIKey>;

export const identityRequestLimitContentTypeMax = 64;

export const IdentityRequestLimit = zod.object({
  contentType: zod.string().max(identityRequestLimitContentTypeMax),
  weekly: zod
    .int()
    .nullable()
    .describe("Requests a week approved automatically, 0 to 100; null for No limit"),
});

export type IdentityRequestLimit = zod.input<typeof IdentityRequestLimit>;
export type IdentityRequestLimitOutput = zod.output<typeof IdentityRequestLimit>;

export const identityRequestGrantLimitsMax = 100;

export const IdentityRequestGrant = zod.object({
  autoApprove: zod.boolean(),
  limits: zod
    .array(IdentityRequestLimit)
    .max(identityRequestGrantLimitsMax)
    .nullish()
    .describe("A Content Type left out uses the default limit"),
});

export type IdentityRequestGrant = zod.input<typeof IdentityRequestGrant>;
export type IdentityRequestGrantOutput = zod.output<typeof IdentityRequestGrant>;

export const IdentityResetLink = zod.object({
  account: zod.uuid(),
  email: zod.email(),
  expiresAt: zod.iso.datetime({ offset: true }),
  name: zod.string(),
  url: zod.url(),
});

export type IdentityResetLink = zod.input<typeof IdentityResetLink>;
export type IdentityResetLinkOutput = zod.output<typeof IdentityResetLink>;

export const IdentityResetLinkSent = zod.object({
  account: zod.uuid(),
  batch: zod.uuid(),
  sent: zod.boolean().describe("False when the email didn't go out: copy the link instead"),
});

export type IdentityResetLinkSent = zod.input<typeof IdentityResetLinkSent>;
export type IdentityResetLinkSentOutput = zod.output<typeof IdentityResetLinkSent>;

export const IdentityResetLinks = zod.object({
  batch: zod.uuid().describe("The batch identity.reset-link-sent names as each email settles"),
  lifetime: zod.int().describe("How long each link works, in seconds"),
  links: zod.array(IdentityResetLink).describe("Shown only in this response"),
  mail: zod
    .boolean()
    .describe("Mail is set up, so the links are emailed one at a time; false: copy them only"),
});

export type IdentityResetLinks = zod.input<typeof IdentityResetLinks>;
export type IdentityResetLinksOutput = zod.output<typeof IdentityResetLinks>;

export const IdentityServerGrant = zod.object({
  plexHome: zod
    .boolean()
    .exactOptional()
    .describe(
      "Plex only: true adds the Member to the Plex Home; false shares the server as a friend",
    ),
  server: zod.uuid().describe("A Media Server shown to Members"),
  shareAtSignIn: zod
    .boolean()
    .exactOptional()
    .describe("Plex only: share the library as soon as the Member signs in to Plex"),
});

export type IdentityServerGrant = zod.input<typeof IdentityServerGrant>;
export type IdentityServerGrantOutput = zod.output<typeof IdentityServerGrant>;

export const IdentitySession = zod.object({
  account: IdentityAccount,
  firstRun: zod
    .enum(["open", "finished"])
    .exactOptional()
    .describe("An Admin's first setup; absent for a Member"),
  keyPrompt: zod
    .enum(["ask", "never"])
    .describe("Whether the prompt to add a passkey may show after sign-in"),
  pinRequired: zod
    .boolean()
    .describe(
      "The session must set a new PIN before anything but reading the session and signing out",
    ),
});

export type IdentitySession = zod.input<typeof IdentitySession>;
export type IdentitySessionOutput = zod.output<typeof IdentitySession>;

export const IdentitySessionRows = zod.object({
  sessions: zod.array(IdentitySessionRow),
});

export type IdentitySessionRows = zod.input<typeof IdentitySessionRows>;
export type IdentitySessionRowsOutput = zod.output<typeof IdentitySessionRows>;

export const IdentitySessionsChanged = zod.object({
  account: zod.uuid(),
});

export type IdentitySessionsChanged = zod.input<typeof IdentitySessionsChanged>;
export type IdentitySessionsChangedOutput = zod.output<typeof IdentitySessionsChanged>;

export const IdentitySettings = zod.object({
  addressFailures: SettingCountField,
  addressWindow: SettingDurationField,
  emailLinkLifetime: SettingDurationField,
  ipv6Prefix: SettingCountField,
  pinOffAfter: SettingCountField,
  pinWait: SettingDurationField,
  pinWaitAfter: SettingCountField,
  reconfirmWindow: SettingDurationField,
  resetLinkLifetime: SettingDurationField,
  sessionLifetime: SettingDurationField,
  signupLinkLifetime: SettingDurationField,
});

export type IdentitySettings = zod.input<typeof IdentitySettings>;
export type IdentitySettingsOutput = zod.output<typeof IdentitySettings>;

export const IdentitySettingsPatch = zod.object({
  addressFailures: zod.int().nullish().describe("null resets it to its default"),
  addressWindow: zod.int().nullish().describe("Seconds; null resets it to its default"),
  emailLinkLifetime: zod.int().nullish().describe("Seconds; null resets it to its default"),
  ipv6Prefix: zod.int().nullish().describe("Bits; null resets it to its default"),
  pinOffAfter: zod.int().nullish().describe("null resets it to its default"),
  pinWait: zod.int().nullish().describe("Seconds; null resets it to its default"),
  pinWaitAfter: zod.int().nullish().describe("null resets it to its default"),
  reconfirmWindow: zod.int().nullish().describe("Seconds; null resets it to its default"),
  resetLinkLifetime: zod.int().nullish().describe("Seconds; null resets it to its default"),
  sessionLifetime: zod.int().nullish().describe("Seconds; null resets it to its default"),
  signupLinkLifetime: zod.int().nullish().describe("Seconds; null resets it to its default"),
});

export type IdentitySettingsPatch = zod.input<typeof IdentitySettingsPatch>;
export type IdentitySettingsPatchOutput = zod.output<typeof IdentitySettingsPatch>;

export const identitySignInBodyEmailMax = 254;

export const identitySignInBodyPinRegExp = new RegExp("^[0-9]{4}$");

export const IdentitySignInBody = zod.object({
  email: zod.email().max(identitySignInBodyEmailMax),
  pin: zod.string().regex(identitySignInBodyPinRegExp),
});

export type IdentitySignInBody = zod.input<typeof IdentitySignInBody>;
export type IdentitySignInBodyOutput = zod.output<typeof IdentitySignInBody>;

export const IdentitySignedIn = zod.object({
  account: IdentityAccount,
  firstRun: zod
    .enum(["open", "finished"])
    .exactOptional()
    .describe("An Admin's first setup; absent for a Member"),
  keyPrompt: zod
    .enum(["ask", "never"])
    .describe("Whether the prompt to add a passkey may show after sign-in"),
  passkeyPrompt: zod
    .boolean()
    .describe(
      "Show the prompt to add a passkey for this address, once in this session. False while first setup is open, because its passkey step asks instead.",
    ),
  pinRequired: zod
    .boolean()
    .describe(
      "The session must set a new PIN before anything but reading the session and signing out",
    ),
});

export type IdentitySignedIn = zod.input<typeof IdentitySignedIn>;
export type IdentitySignedInOutput = zod.output<typeof IdentitySignedIn>;

export const IdentitySignupLinkURL = zod.object({
  link: IdentityPendingLink,
  url: zod.url(),
});

export type IdentitySignupLinkURL = zod.input<typeof IdentitySignupLinkURL>;
export type IdentitySignupLinkURLOutput = zod.output<typeof IdentitySignupLinkURL>;

export const ImportFolderInputBody = zod.object({
  folder: zod
    .string()
    .min(1)
    .describe("Absolute on the Node, inside one of its library roots or download folders"),
  nodeId: zod.uuid(),
});

export type ImportFolderInputBody = zod.input<typeof ImportFolderInputBody>;
export type ImportFolderInputBodyOutput = zod.output<typeof ImportFolderInputBody>;

export const ImportIDsInputBody = zod.object({
  importIds: zod.array(zod.uuid()).min(1),
});

export type ImportIDsInputBody = zod.input<typeof ImportIDsInputBody>;
export type ImportIDsInputBodyOutput = zod.output<typeof ImportIDsInputBody>;

export const ImportsAction = zod.enum([
  "confirm",
  "retry",
  "decline",
  "force",
  "match",
  "notThisRelease",
  "changeEditions",
  "turnOnRenaming",
  "changeSetting",
]);

export type ImportsAction = zod.input<typeof ImportsAction>;
export type ImportsActionOutput = zod.output<typeof ImportsAction>;

export const ImportsAddedOutcome = zod.object({
  id: zod.uuid(),
  outcome: zod.enum(["added"]),
  workId: zod.uuid().describe("The Work its files joined"),
});

export type ImportsAddedOutcome = zod.input<typeof ImportsAddedOutcome>;
export type ImportsAddedOutcomeOutput = zod.output<typeof ImportsAddedOutcome>;

export const ImportsOutcomeProblem = zod.object({
  code: zod
    .string()
    .describe("The code a request for this Import alone would have been refused with"),
  detail: zod.string().exactOptional(),
  title: zod.string(),
});

export type ImportsOutcomeProblem = zod.input<typeof ImportsOutcomeProblem>;
export type ImportsOutcomeProblemOutput = zod.output<typeof ImportsOutcomeProblem>;

export const ImportsFailedOutcome = zod.object({
  id: zod.uuid(),
  outcome: zod.enum(["failed"]),
  problem: ImportsOutcomeProblem,
});

export type ImportsFailedOutcome = zod.input<typeof ImportsFailedOutcome>;
export type ImportsFailedOutcomeOutput = zod.output<typeof ImportsFailedOutcome>;

export const ImportsOutcome = zod.discriminatedUnion("outcome", [
  ImportsAddedOutcome,
  ImportsFailedOutcome,
]);

export type ImportsOutcome = zod.input<typeof ImportsOutcome>;
export type ImportsOutcomeOutput = zod.output<typeof ImportsOutcome>;

export const ImportsAddedList = zod.object({
  outcomes: zod.array(ImportsOutcome).describe("One per Import, in request order"),
});

export type ImportsAddedList = zod.input<typeof ImportsAddedList>;
export type ImportsAddedListOutput = zod.output<typeof ImportsAddedList>;

export const ImportsCellRef = zod.object({
  edition: zod
    .string()
    .describe("any under any cut, else the key of the cut this Item needs at this Target"),
  itemId: zod.uuid(),
  targetId: zod.uuid(),
});

export type ImportsCellRef = zod.input<typeof ImportsCellRef>;
export type ImportsCellRefOutput = zod.output<typeof ImportsCellRef>;

export const ImportsChanged = zod.object({
  rootIds: zod.array(zod.string()),
});

export type ImportsChanged = zod.input<typeof ImportsChanged>;
export type ImportsChangedOutput = zod.output<typeof ImportsChanged>;

export const importsChosenFilePositionMin = 0;

export const ImportsChosenFile = zod.object({
  itemIds: zod
    .array(zod.string())
    .min(1)
    .describe("The Items of the Work the file holds, in any order"),
  position: zod.int().min(importsChosenFilePositionMin).describe("A waiting file of the Import"),
});

export type ImportsChosenFile = zod.input<typeof ImportsChosenFile>;
export type ImportsChosenFileOutput = zod.output<typeof ImportsChosenFile>;

export const ImportsConfirmFile = zod.object({
  action: zod.enum(["confirm"]).describe("Import the file with its current reading"),
});

export type ImportsConfirmFile = zod.input<typeof ImportsConfirmFile>;
export type ImportsConfirmFileOutput = zod.output<typeof ImportsConfirmFile>;

export const ImportsDeclineFile = zod.object({
  action: zod.enum(["decline"]).describe("Don't import the file"),
});

export type ImportsDeclineFile = zod.input<typeof ImportsDeclineFile>;
export type ImportsDeclineFileOutput = zod.output<typeof ImportsDeclineFile>;

export const importsExtensionImpactFilesMin = 0;

export const importsExtensionImpactPendingMin = 0;

export const ImportsExtensionImpact = zod.object({
  files: zod
    .int()
    .min(importsExtensionImpactFilesMin)
    .describe("The library files that stop counting as video"),
  pending: zod
    .int()
    .min(importsExtensionImpactPendingMin)
    .describe("The files of unfinished Imports that stop counting as video"),
});

export type ImportsExtensionImpact = zod.input<typeof ImportsExtensionImpact>;
export type ImportsExtensionImpactOutput = zod.output<typeof ImportsExtensionImpact>;

export const ImportsRetryFile = zod.object({
  action: zod.enum(["retry"]).describe("Try the file again"),
});

export type ImportsRetryFile = zod.input<typeof ImportsRetryFile>;
export type ImportsRetryFileOutput = zod.output<typeof ImportsRetryFile>;

export const ImportsNotThisReleaseFile = zod.object({
  action: zod
    .enum(["notThisRelease"])
    .describe("Put the download's Release on the Blocklist and search again; a Grab's Import only"),
});

export type ImportsNotThisReleaseFile = zod.input<typeof ImportsNotThisReleaseFile>;
export type ImportsNotThisReleaseFileOutput = zod.output<typeof ImportsNotThisReleaseFile>;

export const ImportsForceFile = zod.object({
  action: zod
    .enum(["force"])
    .describe("Put the file into a Target even though it isn't an upgrade there"),
  cell: ImportsCellRef,
});

export type ImportsForceFile = zod.input<typeof ImportsForceFile>;
export type ImportsForceFileOutput = zod.output<typeof ImportsForceFile>;

export const ImportsMatchFile = zod.object({
  action: zod.enum(["match"]).describe("Change what the file is"),
  edition: zod
    .string()
    .nullable()
    .describe("The key of the cut it is; null for the one its name carries"),
  itemIds: zod
    .array(zod.uuid())
    .min(1)
    .describe("The Items of the Work the file holds, in any order"),
  releaseName: zod.string().min(1).describe("The name SlipStream reads its quality and cut from"),
  workId: zod.uuid(),
});

export type ImportsMatchFile = zod.input<typeof ImportsMatchFile>;
export type ImportsMatchFileOutput = zod.output<typeof ImportsMatchFile>;

export const ImportsFileAction = zod.discriminatedUnion("action", [
  ImportsConfirmFile,
  ImportsRetryFile,
  ImportsDeclineFile,
  ImportsNotThisReleaseFile,
  ImportsForceFile,
  ImportsMatchFile,
]);

export type ImportsFileAction = zod.input<typeof ImportsFileAction>;
export type ImportsFileActionOutput = zod.output<typeof ImportsFileAction>;

export const importsFileHoldAttemptsMin = 0;

export const ImportsFileHold = zod.object({
  attempts: zod.int().min(importsFileHoldAttemptsMin).describe("How many tries ran into this hold"),
  code: zod.enum(["no_space", "root_not_ready", "node_away", "probe_timeout", "probe_error"]),
  sentence: zod.string().describe("What it waits on and when SlipStream retries"),
});

export type ImportsFileHold = zod.input<typeof ImportsFileHold>;
export type ImportsFileHoldOutput = zod.output<typeof ImportsFileHold>;

export const ImportsForceOption = zod.object({
  cell: ImportsCellRef,
  deletes: zod
    .array(zod.string())
    .describe("The paths of the library files the force deletes, relative to their root"),
});

export type ImportsForceOption = zod.input<typeof ImportsForceOption>;
export type ImportsForceOptionOutput = zod.output<typeof ImportsForceOption>;

export const ImportsHintID = zod.object({
  provider: zod.enum(["tmdb", "imdb", "tvdb"]),
  value: zod.string(),
});

export type ImportsHintID = zod.input<typeof ImportsHintID>;
export type ImportsHintIDOutput = zod.output<typeof ImportsHintID>;

export const ImportsHint = zod.object({
  ids: zod.array(ImportsHintID).describe("The provider ids the name's tags carry"),
  title: zod.string().describe("The title the folder or file name carries, as written"),
  year: zod.int().nullable().describe("Null when the name carries none"),
});

export type ImportsHint = zod.input<typeof ImportsHint>;
export type ImportsHintOutput = zod.output<typeof ImportsHint>;

export const ImportsImportMade = zod.object({
  action: zod
    .enum(["make", "adjust"])
    .describe(
      "make: it made a Target's file from another's; adjust: it adjusted a downloaded file",
    ),
  conversionId: zod.uuid(),
  sourceFile: zod.string().describe("The name of the file the Conversion made it from"),
});

export type ImportsImportMade = zod.input<typeof ImportsImportMade>;
export type ImportsImportMadeOutput = zod.output<typeof ImportsImportMade>;

export const ImportsImportFailure = zod.object({
  code: zod.enum(["no_video_file", "unreadable"]),
  sentence: zod.string(),
});

export type ImportsImportFailure = zod.input<typeof ImportsImportFailure>;
export type ImportsImportFailureOutput = zod.output<typeof ImportsImportFailure>;

export const ImportsRootLabel = zod.object({
  id: zod.uuid(),
  label: zod
    .string()
    .describe("The root's display name, such as Movies library root on Media server"),
});

export type ImportsRootLabel = zod.input<typeof ImportsRootLabel>;
export type ImportsRootLabelOutput = zod.output<typeof ImportsRootLabel>;

export const ImportsReason = zod.object({
  code: zod
    .enum([
      "sample",
      "bonus",
      "hidden_folder",
      "too_small",
      "extension",
      "runtime_sample",
      "sibling_better",
      "kept_better",
      "meets_nothing",
      "not_an_upgrade",
      "edition_not_wanted",
      "other_items",
      "no_number",
      "parts",
      "name_taken",
      "name_too_long",
      "settings",
      "busy",
      "confirm",
      "several",
      "no_match",
      "no_year",
      "elsewhere",
      "unlisted",
      "no_such_item",
      "unreadable",
      "left",
      "no_rule",
      "not_brought_in",
      "import_failed",
      "root_changed",
      "by_admin",
      "removed",
      "canceled",
      "blocklisted",
      "work_deleted",
      "conversion_canceled",
    ])
    .describe("Why the file is left out, waits, isn't better or failed"),
  count: zod.int().exactOptional().describe("For several: the candidates that match"),
  line: zod.string().exactOptional().describe("For unreadable: the first line ffprobe printed"),
  names: zod
    .string()
    .exactOptional()
    .describe("For no_such_item: the Item the file name names, such as S03E14"),
  root: ImportsRootLabel.exactOptional().describe("For elsewhere: the root the Work lives in"),
  sentence: zod
    .string()
    .nullable()
    .describe(
      "The one sentence the row leads with; null for a root Import's reason, whose other fields give it",
    ),
  title: zod
    .string()
    .exactOptional()
    .describe(
      "For several, no_match, no_year, elsewhere and unlisted: the name's title or the Work's label",
    ),
  year: zod.int().exactOptional().describe("The year beside title, when it has one"),
});

export type ImportsReason = zod.input<typeof ImportsReason>;
export type ImportsReasonOutput = zod.output<typeof ImportsReason>;

export const ImportsTargetVerdict = zod.object({
  sentence: zod
    .string()
    .describe("How the Target judges the file, such as Would be the 2160p file for Heat (1995)."),
  targetId: zod.uuid(),
});

export type ImportsTargetVerdict = zod.input<typeof ImportsTargetVerdict>;
export type ImportsTargetVerdictOutput = zod.output<typeof ImportsTargetVerdict>;

export const importsImportFilePositionMin = 0;

export const importsImportFileSizeMin = 0;

export const importsImportFileStagedMin = 0;

export const ImportsImportFile = zod.object({
  actions: zod.array(ImportsAction).describe("The other actions its row offers"),
  cut: zod.string().describe("The key of the cut its name carries"),
  fileId: zod.uuid().nullable().describe("The library file it became; null until it is placed"),
  fills: zod
    .array(ImportsCellRef)
    .describe("The Items and Targets it is the file for, or will be once confirmed"),
  forces: zod
    .array(ImportsForceOption)
    .describe("Each Target it can be forced into, with the files that deletes"),
  hold: zod
    .union([ImportsFileHold, zod.null()])
    .describe(
      "What it waits on that SlipStream retries automatically; null while nothing holds it",
    ),
  itemIds: zod
    .array(zod.string())
    .describe("The Items of the Work it holds, in tree order; empty until a Work places it"),
  movable: zod
    .boolean()
    .describe("Move files can move it, because no torrent SlipStream tracks is seeding it"),
  outcome: zod.enum([
    "pending",
    "left_out",
    "not_better",
    "waiting",
    "sending",
    "placing",
    "placed",
    "declined",
    "failed",
  ]),
  path: zod.string().describe("For a root Import relative to the root, / separated"),
  placedBy: zod
    .union([
      zod.literal("link"),
      zod.literal("clone"),
      zod.literal("copy"),
      zod.literal("transfer"),
      zod.literal("move"),
      zod.literal("in_place"),
      zod.literal("converted"),
      zod.literal(null),
    ])
    .nullable()
    .describe("How it went into the library; null until it is placing"),
  position: zod
    .int()
    .min(importsImportFilePositionMin)
    .describe("The file's place in its Import, which names it in actions"),
  quality: zod
    .union([
      zod.literal("sdtv"),
      zod.literal("dvd"),
      zod.literal("webrip-480p"),
      zod.literal("hdtv-720p"),
      zod.literal("webrip-720p"),
      zod.literal("webdl-720p"),
      zod.literal("bluray-720p"),
      zod.literal("hdtv-1080p"),
      zod.literal("webrip-1080p"),
      zod.literal("webdl-1080p"),
      zod.literal("bluray-1080p"),
      zod.literal("remux-1080p"),
      zod.literal("hdtv-2160p"),
      zod.literal("webrip-2160p"),
      zod.literal("webdl-2160p"),
      zod.literal("bluray-2160p"),
      zod.literal("remux-2160p"),
      zod.literal("cam"),
      zod.literal(null),
    ])
    .nullable()
    .describe("The quality its name and media info read as; null when ffprobe can't read it"),
  reason: zod
    .union([ImportsReason, zod.null()])
    .describe("Why it is left out, waits, isn't better or failed; null otherwise"),
  recommended: zod
    .union([ImportsAction, zod.null()])
    .describe("The action its row offers first; null when it offers none"),
  size: zod.int().min(importsImportFileSizeMin),
  staged: zod
    .int()
    .min(importsImportFileStagedMin)
    .describe("Bytes its holding or staged copy uses while it waits"),
  verdicts: zod
    .array(ImportsTargetVerdict)
    .describe("Each Target's verdict on it, for its Details"),
});

export type ImportsImportFile = zod.input<typeof ImportsImportFile>;
export type ImportsImportFileOutput = zod.output<typeof ImportsImportFile>;

export const ImportsImportGrab = zod.object({
  id: zod.uuid(),
  release: zod.string().describe("The Release's title"),
  stage: zod.enum(["fetching", "downloading", "importing", "imported", "failed"]),
});

export type ImportsImportGrab = zod.input<typeof ImportsImportGrab>;
export type ImportsImportGrabOutput = zod.output<typeof ImportsImportGrab>;

export const ImportsSuggestion = zod.object({
  confident: zod
    .boolean()
    .describe("It meets the rules that let a library scan add a Work by itself"),
  key: zod.string().describe("The record's key at its Content Type's source"),
  label: zod.string(),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route for its poster, without a size; null when it has none"),
  workId: zod.uuid().nullable().describe("The Work, once it is in the library"),
  year: zod.int().nullable().describe("Null when the record has none"),
});

export type ImportsSuggestion = zod.input<typeof ImportsSuggestion>;
export type ImportsSuggestionOutput = zod.output<typeof ImportsSuggestion>;

export const importsImportEntryContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const ImportsImportEntry = zod.object({
  contentType: zod.string().regex(importsImportEntryContentTypeRegExp),
  conversion: zod
    .union([ImportsImportMade, zod.null()])
    .describe(
      "The Conversion that made its file; null outside a conversion Import, and once the Conversion is gone",
    ),
  createdAt: zod.iso.datetime({ offset: true }),
  edition: zod
    .string()
    .nullable()
    .describe("The key of the cut its files fill; null for any under any cut"),
  failure: zod
    .union([ImportsImportFailure, zod.null()])
    .describe("Why the whole Import failed; null unless it did"),
  files: zod.array(ImportsImportFile).describe("For a root Import in path order, else by position"),
  finishedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null until every file is placed or settled"),
  folder: zod
    .string()
    .describe(
      "For a root Import, its Work folder relative to the root, or the file's path when it sits loose at the root's top. The folder on its Node for a folder Import, and empty for a download, whose file paths are relative to its torrent",
    ),
  grab: zod
    .union([ImportsImportGrab, zod.null()])
    .describe("The Grab whose download this is; null for a folder or a root"),
  hint: ImportsHint.describe("What the folder or file name says"),
  id: zod.uuid(),
  ignoredAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null while it needs the Admin"),
  moveFiles: zod
    .boolean()
    .describe(
      "A folder Import moves its files into the library and deletes the folder once it is empty",
    ),
  nodeId: zod
    .uuid()
    .nullable()
    .describe("The Node the files are on, for a download or a folder; null for a root"),
  root: zod
    .union([ImportsRootLabel, zod.null()])
    .describe(
      "The library root the folder is in, or the one a Conversion made its file for; null outside a root or conversion Import",
    ),
  seeding: zod.boolean().describe("The download keeps seeding while a file waits"),
  source: zod
    .enum(["grab", "root", "folder", "conversion"])
    .describe(
      "root: a folder a library scan found in a root and couldn't place; conversion: the file a Conversion made",
    ),
  stage: zod.enum(["probing", "waiting", "placing", "done", "failed"]),
  suggestion: zod
    .union([ImportsSuggestion, zod.null()])
    .describe("The best candidate; null when none matched"),
  workId: zod
    .uuid()
    .nullable()
    .describe("The Work its files go into; null for a root Import, whose suggestion names one"),
});

export type ImportsImportEntry = zod.input<typeof ImportsImportEntry>;
export type ImportsImportEntryOutput = zod.output<typeof ImportsImportEntry>;

export const ImportsImportingSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "The video file extensions, the smallest video file, then the runtime under which a video is a sample",
    ),
});

export type ImportsImportingSettings = zod.input<typeof ImportsImportingSettings>;
export type ImportsImportingSettingsOutput = zod.output<typeof ImportsImportingSettings>;

export const ImportsImportsList = zod.object({
  imports: zod.array(ImportsImportEntry),
});

export type ImportsImportsList = zod.input<typeof ImportsImportsList>;
export type ImportsImportsListOutput = zod.output<typeof ImportsImportsList>;

export const ImportsIntoAction = zod.object({
  action: zod.enum(["into"]),
  files: zod.array(ImportsChosenFile).min(1),
  workId: zod.uuid().describe("A Work in the Import's root"),
});

export type ImportsIntoAction = zod.input<typeof ImportsIntoAction>;
export type ImportsIntoActionOutput = zod.output<typeof ImportsIntoAction>;

export const importsLeadAddedMin = 0;

export const importsLeadContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const importsLeadNeedsYouMin = 0;

export const ImportsLead = zod.object({
  added: zod
    .int()
    .min(importsLeadAddedMin)
    .describe("The Works the root's last library scan added"),
  contentType: zod.string().regex(importsLeadContentTypeRegExp),
  needsYou: zod
    .int()
    .min(importsLeadNeedsYouMin)
    .describe("The root's unfinished root Imports that aren't ignored"),
  root: ImportsRootLabel,
});

export type ImportsLead = zod.input<typeof ImportsLead>;
export type ImportsLeadOutput = zod.output<typeof ImportsLead>;

export const ImportsList = zod.object({
  imports: zod
    .array(ImportsImportEntry)
    .describe("The unfinished Imports, in root and folder order"),
  leads: zod
    .array(ImportsLead)
    .describe(
      "One per root a library scan compared, in root order; empty when source leaves out root",
    ),
  next: zod.uuid().nullable().describe("Pass it as after for the next page; null on the last page"),
});

export type ImportsList = zod.input<typeof ImportsList>;
export type ImportsListOutput = zod.output<typeof ImportsList>;

export const ImportsMatchAction = zod.object({
  action: zod.enum(["match"]),
  key: zod
    .string()
    .min(1)
    .describe(
      "A record's key at the Content Type's source, as searchCatalog lists it; it becomes the suggestion",
    ),
});

export type ImportsMatchAction = zod.input<typeof ImportsMatchAction>;
export type ImportsMatchActionOutput = zod.output<typeof ImportsMatchAction>;

export const ImportsRootAction = zod.discriminatedUnion("action", [
  ImportsMatchAction,
  ImportsIntoAction,
]);

export type ImportsRootAction = zod.input<typeof ImportsRootAction>;
export type ImportsRootActionOutput = zod.output<typeof ImportsRootAction>;

export const ImportsSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe("The stop share, then how many files each Node reads at once"),
});

export type ImportsSettings = zod.input<typeof ImportsSettings>;
export type ImportsSettingsOutput = zod.output<typeof ImportsSettings>;

export const indexersCaptchaAnswerAnswerMax = 64;

export const indexersCaptchaAnswerAttemptMax = 64;

export const IndexersCaptchaAnswer = zod.object({
  answer: zod.string().max(indexersCaptchaAnswerAnswerMax).describe("The code the captcha shows"),
  attempt: zod
    .string()
    .min(1)
    .max(indexersCaptchaAnswerAttemptMax)
    .describe("The attempt the captcha was loaded with"),
});

export type IndexersCaptchaAnswer = zod.input<typeof IndexersCaptchaAnswer>;
export type IndexersCaptchaAnswerOutput = zod.output<typeof IndexersCaptchaAnswer>;

export const IndexersCaptchaImage = zod.object({
  attempt: zod.string().describe("Send it back with the code the image shows"),
  expiresAt: zod.iso
    .datetime({ offset: true })
    .describe("When the attempt closes. Load a new captcha after it."),
  image: zod.string().describe("The captcha as a data URL"),
});

export type IndexersCaptchaImage = zod.input<typeof IndexersCaptchaImage>;
export type IndexersCaptchaImageOutput = zod.output<typeof IndexersCaptchaImage>;

export const indexersCatalogAddressAddressMax = 2048;

export const IndexersCatalogAddress = zod.object({
  address: zod
    .string()
    .max(indexersCatalogAddressAddressMax)
    .nullable()
    .describe(
      "The base address, to which SlipStream adds the schema version; null resets it to the default",
    ),
});

export type IndexersCatalogAddress = zod.input<typeof IndexersCatalogAddress>;
export type IndexersCatalogAddressOutput = zod.output<typeof IndexersCatalogAddress>;

export const IndexersCatalogChanged = zod.object({
  refreshedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null until a refresh has read the catalog"),
});

export type IndexersCatalogChanged = zod.input<typeof IndexersCatalogChanged>;
export type IndexersCatalogChangedOutput = zod.output<typeof IndexersCatalogChanged>;

export const IndexersCatalogEntry = zod.object({
  categories: zod.array(zod.int()).describe("The Newznab category ids it maps to"),
  description: zod.string().describe("The definition's own words"),
  id: zod.string(),
  language: zod.string().describe("A language tag such as en-US"),
  name: zod.string(),
  origin: zod.enum(["catalog", "custom", "native"]),
  privacy: zod.enum(["private", "semi-private", "public"]),
  reason: zod.string().nullable().describe("Why SlipStream can't run it; null when it can"),
  replacedByCustom: zod
    .boolean()
    .describe("A custom definition has this catalog entry's id and runs in its place"),
  version: zod.iso.datetime({ offset: true }).describe("When SlipStream downloaded this version"),
});

export type IndexersCatalogEntry = zod.input<typeof IndexersCatalogEntry>;
export type IndexersCatalogEntryOutput = zod.output<typeof IndexersCatalogEntry>;

export const indexersChallengeSolverTimeoutMin = 10;
export const indexersChallengeSolverTimeoutMax = 180;

export const IndexersChallengeSolver = zod.object({
  address: zod
    .string()
    .nullable()
    .describe(
      "The address of the service that clears browser challenges for the Node; null when it has none",
    ),
  timeout: zod
    .int()
    .min(indexersChallengeSolverTimeoutMin)
    .max(indexersChallengeSolverTimeoutMax)
    .describe("Seconds the solver may take to clear a page"),
});

export type IndexersChallengeSolver = zod.input<typeof IndexersChallengeSolver>;
export type IndexersChallengeSolverOutput = zod.output<typeof IndexersChallengeSolver>;

export const IndexersChanged = zod.object({
  indexerId: zod.uuid(),
});

export type IndexersChanged = zod.input<typeof IndexersChanged>;
export type IndexersChangedOutput = zod.output<typeof IndexersChanged>;

export const indexersCustomDefinitionYamlMax = 1048576;

export const IndexersCustomDefinition = zod.object({
  yaml: zod
    .string()
    .min(1)
    .max(indexersCustomDefinitionYamlMax)
    .describe("The definition's YAML file"),
});

export type IndexersCustomDefinition = zod.input<typeof IndexersCustomDefinition>;
export type IndexersCustomDefinitionOutput = zod.output<typeof IndexersCustomDefinition>;

export const IndexersOption = zod.object({
  label: zod.string(),
  value: zod.string(),
});

export type IndexersOption = zod.input<typeof IndexersOption>;
export type IndexersOptionOutput = zod.output<typeof IndexersOption>;

export const IndexersDefinitionField = zod.object({
  default: zod.string().nullable().describe("Null when the field has none"),
  help: zod
    .string()
    .nullable()
    .describe(
      "An info field's text, written by the definition's authors, or a built-in site's help",
    ),
  label: zod.string(),
  max: zod.int().nullable().describe("A number's greatest value; null for none"),
  min: zod.int().nullable().describe("A number's least value; null for none"),
  name: zod.string().describe("May hold hyphens or start with a digit"),
  options: zod.array(IndexersOption).describe("A select's or a multiselect's choices, by value"),
  required: zod
    .boolean()
    .describe(
      "An Indexer can't be saved with the value empty; an edit that sends a secret one empty keeps the saved value",
    ),
  sealed: zod.boolean().describe("A secret setting, whose saved value is never returned"),
  type: zod.enum([
    "text",
    "password",
    "checkbox",
    "select",
    "number",
    "multiselect",
    "info",
    "info_cookie",
    "info_flaresolverr",
    "info_useragent",
    "info_category_8000",
    "cardigannCaptcha",
  ]),
});

export type IndexersDefinitionField = zod.input<typeof IndexersDefinitionField>;
export type IndexersDefinitionFieldOutput = zod.output<typeof IndexersDefinitionField>;

export const indexersLimitCountMin = 0;
export const indexersLimitCountMax = 100000;

export const IndexersLimit = zod.object({
  count: zod.int().min(indexersLimitCountMin).max(indexersLimitCountMax).describe("0 is no limit"),
  per: zod.enum(["hour", "day"]).describe("The sliding window it counts in"),
});

export type IndexersLimit = zod.input<typeof IndexersLimit>;
export type IndexersLimitOutput = zod.output<typeof IndexersLimit>;

export const IndexersPortFacts = zod.object({
  grabs: IndexersLimit.describe("A new Indexer's grab limit unless the form sets one"),
  recent: zod.boolean().describe("The site lists its new uploads, so RSS sync can use it"),
  searches: IndexersLimit.describe("A new Indexer's search limit unless the form sets one"),
  spacingSeconds: zod.number().describe("The least time between two requests to the site"),
  synced: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "The date of the Prowlarr commit that SlipStream's support for this site is based on",
    ),
  userAgent: zod
    .boolean()
    .describe("The pasted cookie works only with the User-Agent of the browser it came from"),
});

export type IndexersPortFacts = zod.input<typeof IndexersPortFacts>;
export type IndexersPortFactsOutput = zod.output<typeof IndexersPortFacts>;

export const IndexersDefinitionForm = zod.object({
  captcha: zod.boolean().describe("Signing in asks for an image captcha"),
  code: zod.boolean().describe("Signing in may ask for a two-factor code"),
  cookie: zod
    .boolean()
    .describe(
      "Its Indexers sign in with a browser cookie and its User-Agent, pasted as the cookie member, in place of a cookie field",
    ),
  entry: IndexersCatalogEntry,
  fields: zod
    .array(IndexersDefinitionField)
    .describe("In the definition's order, the captcha last"),
  links: zod.array(zod.string()).describe("The site's addresses, the first being the default"),
  port: zod
    .union([IndexersPortFacts, zod.null()])
    .describe(
      "Extra form facts for a built-in site, such as its default limits and whether it lists new uploads; null for a catalog definition",
    ),
  session: zod.boolean().describe("Its Indexers sign in and keep a session on their Node"),
  solver: zod
    .boolean()
    .describe("The site sits behind a browser challenge that a Challenge solver can clear"),
});

export type IndexersDefinitionForm = zod.input<typeof IndexersDefinitionForm>;
export type IndexersDefinitionFormOutput = zod.output<typeof IndexersDefinitionForm>;

export const IndexersFailure = zod.object({
  at: zod.iso.datetime({ offset: true }),
  text: zod.string(),
});

export type IndexersFailure = zod.input<typeof IndexersFailure>;
export type IndexersFailureOutput = zod.output<typeof IndexersFailure>;

export const IndexersPin = zod.object({
  baseAddress: zod.string(),
  fetchedAt: zod.iso
    .datetime({ offset: true })
    .describe("When SlipStream downloaded the pinned version"),
  id: zod.string(),
  sealed: zod
    .array(zod.string())
    .describe("The names of the secret settings that have a value, in order"),
  values: zod
    .record(zod.string(), zod.string())
    .describe(
      "The settings that aren't secret, by name. Secret settings, such as passwords, are never returned",
    ),
  version: zod.string().describe("The pinned version's git blob sha"),
});

export type IndexersPin = zod.input<typeof IndexersPin>;
export type IndexersPinOutput = zod.output<typeof IndexersPin>;

export const indexersLimitUseCountMin = 0;

export const indexersLimitUseUsedMin = 0;

export const IndexersLimitUse = zod.object({
  count: zod.int().min(indexersLimitUseCountMin).describe("0 is no limit"),
  freeAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the oldest counted call leaves the window; null while under the limit"),
  per: zod.enum(["hour", "day"]),
  used: zod.int().min(indexersLimitUseUsedMin).describe("The calls counted in the window now"),
});

export type IndexersLimitUse = zod.input<typeof IndexersLimitUse>;
export type IndexersLimitUseOutput = zod.output<typeof IndexersLimitUse>;

export const IndexersPortPin = zod.object({
  baseAddress: zod.string(),
  id: zod.string(),
  name: zod.string().describe("The site's name"),
  sealed: zod
    .array(zod.string())
    .describe("The names of the secret settings that have a value, in order"),
  synced: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "The date of the Prowlarr commit that SlipStream's support for this site is based on; null once the site is no longer built in",
    ),
  values: zod
    .record(zod.string(), zod.string())
    .describe(
      "The settings that aren't secret, by name. Secret settings, such as passwords, are never returned",
    ),
});

export type IndexersPortPin = zod.input<typeof IndexersPortPin>;
export type IndexersPortPinOutput = zod.output<typeof IndexersPortPin>;

export const IndexersRssFeed = zod.object({
  gapKind: zod
    .union([
      zod.literal("no_paging"),
      zod.literal("page_cap"),
      zod.literal("late"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Why the last fetches didn't reach where the one before stopped; null when they did"),
  gapSince: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Set with gapKind: the first fetch that didn't reach it"),
  lastFetchAt: zod.iso.datetime({ offset: true }),
});

export type IndexersRssFeed = zod.input<typeof IndexersRssFeed>;
export type IndexersRssFeedOutput = zod.output<typeof IndexersRssFeed>;

export const IndexersSearchMode = zod.object({
  mode: zod.string().describe("The Torznab t= value"),
  params: zod.array(zod.string()).describe("In the Indexer's order"),
});

export type IndexersSearchMode = zod.input<typeof IndexersSearchMode>;
export type IndexersSearchModeOutput = zod.output<typeof IndexersSearchMode>;

export const IndexersSession = zod.object({
  earnedAt: zod.iso.datetime({ offset: true }),
  nodeId: zod.uuid(),
  pasted: zod.boolean().describe("Seeded from a browser cookie an Admin pasted"),
});

export type IndexersSession = zod.input<typeof IndexersSession>;
export type IndexersSessionOutput = zod.output<typeof IndexersSession>;

export const indexersStatusRungMin = 0;

export const IndexersStatus = zod.object({
  cause: zod
    .union([
      zod.literal("credentials_rejected"),
      zod.literal("captcha_needed"),
      zod.literal("challenge_unsolved"),
      zod.literal("cookie_expired"),
      zod.literal("definition_unloadable"),
      zod.literal("account_refused"),
      zod.literal("request_rejected"),
      zod.literal("code_needed"),
      zod.literal("port_retired"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Null unless stopped or home_only"),
  lastFailure: zod.union([IndexersFailure, zod.null()]),
  nodeId: zod.uuid().nullable().describe("The Node the stop was met on"),
  rung: zod
    .int()
    .min(indexersStatusRungMin)
    .describe("The backoff ladder's position, stepping down one on each success"),
  since: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it began failing, stopped or began waiting for home"),
  solverTried: zod
    .boolean()
    .describe("A challenge_unsolved that the Node's Challenge solver couldn't clear"),
  state: zod
    .enum(["ok", "limited", "failing", "stopped", "home_only"])
    .describe(
      "home_only: the Indexer stopped while searching from a failover Node, and searches only from its home Node until that Node is back",
    ),
  successAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the site last responded successfully"),
  text: zod.string().nullable().describe("The site's or feed's own words"),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When SlipStream sends a limited or failing Indexer its next request"),
});

export type IndexersStatus = zod.input<typeof IndexersStatus>;
export type IndexersStatusOutput = zod.output<typeof IndexersStatus>;

export const indexersOutcomeReleasesMin = 0;

export const IndexersOutcome = zod.object({
  cause: zod.string().nullable().describe("Set for stopped"),
  kind: zod.enum([
    "found",
    "no_releases",
    "limited",
    "failing",
    "stopped",
    "waiting",
    "late",
    "limit_reached",
    "no_categories",
    "removed",
  ]),
  lapsed: zod.boolean().describe("Waiting past the offline grace"),
  nodeId: zod
    .uuid()
    .nullable()
    .describe("Set for waiting: the Node waited for; for stopped: the Node the stop was met on"),
  releases: zod.int().min(indexersOutcomeReleasesMin),
  since: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "Set for waiting: since when the home Node is away; null when it doesn't have the Searching Role",
    ),
  text: zod.string().nullable().describe("Set for stopped: the site's own words"),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Set for limited, failing and limit_reached"),
});

export type IndexersOutcome = zod.input<typeof IndexersOutcome>;
export type IndexersOutcomeOutput = zod.output<typeof IndexersOutcome>;

export const indexersIndexerPriorityMax = 50;

export const indexersIndexerQueryTimeoutMin = 10;
export const indexersIndexerQueryTimeoutMax = 300;

export const indexersIndexerSearchesAtOnceMax = 10;

export const IndexersIndexer = zod.object({
  allowFailover: zod.boolean().describe("Read only for an Indexer that signs in"),
  allowNoSize: zod.boolean().describe("An RSS feed whose items may have no size"),
  automaticSearch: zod.boolean(),
  categories: zod
    .array(zod.int())
    .nullable()
    .describe("Newznab category ids; null for every category it advertises"),
  createdAt: zod.iso.datetime({ offset: true }),
  definition: zod
    .union([IndexersPin, zod.null()])
    .describe("A catalog Indexer's definition; null for every other kind"),
  feedHost: zod
    .string()
    .nullable()
    .describe("The host of a feed's address, which is never returned"),
  fix: zod
    .string()
    .nullable()
    .describe("What the Admin can do about its status, in words; null when nothing"),
  grabs: IndexersLimitUse,
  homeNodeId: zod.uuid().describe("The Node it searches from"),
  id: zod.uuid(),
  kind: zod.enum(["catalog", "torznab", "rss", "native"]),
  media: zod
    .array(zod.string())
    .nullable()
    .describe("The Content Types an RSS feed carries; null for every other kind"),
  name: zod.string(),
  notes: zod
    .array(zod.string())
    .describe(
      "What changed when SlipStream last moved it to a new definition version or from a built-in site to its catalog definition, for the Indexer page",
    ),
  on: zod.boolean(),
  port: zod
    .union([IndexersPortPin, zod.null()])
    .describe("The built-in site this Indexer uses; null for every other kind"),
  priority: zod.int().min(1).max(indexersIndexerPriorityMax).describe("Lower wins a tie"),
  queryTimeout: zod
    .int()
    .min(indexersIndexerQueryTimeoutMin)
    .max(indexersIndexerQueryTimeoutMax)
    .nullable()
    .describe("Seconds each request to it may take; null for the Node's default, 30"),
  recentPaging: zod
    .boolean()
    .describe(
      "Its feed lists older uploads by offset, so RSS sync can page back to the last one it read. Read by its last Test",
    ),
  revision: zod.int().min(1),
  rss: zod.boolean(),
  rssFetch: zod
    .union([IndexersRssFeed, zod.null()])
    .describe("Its last RSS fetch; null before its first"),
  searchModes: zod.array(IndexersSearchMode).describe("By mode"),
  searches: IndexersLimitUse,
  searchesAtOnce: zod
    .int()
    .min(1)
    .max(indexersIndexerSearchesAtOnceMax)
    .describe("How many background searches go to it at a time. A press of Search takes one more"),
  sentence: zod.string().describe("Its status in words"),
  session: zod
    .union([IndexersSession, zod.null()])
    .describe("Its newest session on any Node, null for none"),
  signsIn: zod
    .boolean()
    .describe(
      "It holds a login session, so it waits for its home rather than failing over unless allowFailover",
    ),
  status: IndexersStatus,
  trackerIds: zod.array(zod.string()).describe("The Trackers it reaches"),
  waits: zod
    .union([IndexersOutcome, zod.null()])
    .describe("Why its searches wait now, null when they don't"),
});

export type IndexersIndexer = zod.input<typeof IndexersIndexer>;
export type IndexersIndexerOutput = zod.output<typeof IndexersIndexer>;

export const IndexersIndexerCatalog = zod.object({
  address: zod
    .string()
    .describe("The catalog's base address, to which SlipStream adds the schema version"),
  addressIsDefault: zod.boolean(),
  entries: zod
    .array(IndexersCatalogEntry)
    .describe("The catalog's definitions by name, then the custom definitions by id"),
  nextRefreshAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Indexer catalog refresh runs next; null while it runs or waits"),
  notice: zod.string().nullable().describe("Why the catalog lists no site yet; null once it does"),
  refreshedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null until a refresh has downloaded the catalog"),
});

export type IndexersIndexerCatalog = zod.input<typeof IndexersIndexerCatalog>;
export type IndexersIndexerCatalogOutput = zod.output<typeof IndexersIndexerCatalog>;

export const indexersPastedCookieCookieMax = 8192;

export const indexersPastedCookieUserAgentMax = 512;

export const IndexersPastedCookie = zod.object({
  cookie: zod
    .string()
    .min(1)
    .max(indexersPastedCookieCookieMax)
    .describe(
      "The Cookie header's value from a signed-in browser: name=value pairs separated by semicolons",
    ),
  userAgent: zod
    .string()
    .max(indexersPastedCookieUserAgentMax)
    .exactOptional()
    .describe("The User-Agent of that browser, sent with the cookie"),
});

export type IndexersPastedCookie = zod.input<typeof IndexersPastedCookie>;
export type IndexersPastedCookieOutput = zod.output<typeof IndexersPastedCookie>;

export const indexersIndexerEditAddressMax = 2048;

export const indexersIndexerEditAddressRegExp = new RegExp(
  "^https?://[^/?#]+(/[^?#]*)?(\\?[^#]*)?$",
);
export const indexersIndexerEditApiKeyMax = 256;

export const indexersIndexerEditBaseAddressMax = 2048;

export const indexersIndexerEditCodeMax = 16;

export const indexersIndexerEditNameMax = 100;

export const indexersIndexerEditPriorityMax = 50;

export const indexersIndexerEditQueryTimeoutMin = 10;
export const indexersIndexerEditQueryTimeoutMax = 300;

export const indexersIndexerEditSearchesAtOnceMax = 10;

export const IndexersIndexerEdit = zod.object({
  address: zod
    .string()
    .max(indexersIndexerEditAddressMax)
    .regex(indexersIndexerEditAddressRegExp)
    .exactOptional()
    .describe("Write-only"),
  allowFailover: zod.boolean().nullish().describe("Null resets it to off"),
  allowNoSize: zod.boolean().exactOptional().describe("An RSS feed's"),
  apiKey: zod.string().max(indexersIndexerEditApiKeyMax).exactOptional().describe("Write-only"),
  automaticSearch: zod.boolean().nullish().describe("Null resets it to on"),
  baseAddress: zod
    .string()
    .max(indexersIndexerEditBaseAddressMax)
    .exactOptional()
    .describe(
      "A catalog Indexer's: one of its definition's addresses. A built-in site's: one the site lists or a typed http or https one",
    ),
  captcha: IndexersCaptchaAnswer.exactOptional().describe(
    "The answer to a captcha loaded for this Indexer, for the Test the change runs",
  ),
  categories: zod.array(zod.int()).nullish().describe("Null for every category it advertises"),
  code: zod
    .string()
    .max(indexersIndexerEditCodeMax)
    .exactOptional()
    .describe("The current two-factor code, for the Test the change runs"),
  cookie: IndexersPastedCookie.exactOptional().describe("A new browser cookie. Write-only"),
  grabs: zod
    .union([IndexersLimit, zod.null()])
    .exactOptional()
    .describe("Null turns the limit off"),
  homeNodeId: zod.uuid().exactOptional().describe("A Node with the Searching Role"),
  media: zod.array(zod.string()).exactOptional().describe("An RSS feed's Content Types"),
  name: zod.string().min(1).max(indexersIndexerEditNameMax).exactOptional(),
  on: zod.boolean().nullish().describe("Null resets it to on"),
  priority: zod
    .int()
    .min(1)
    .max(indexersIndexerEditPriorityMax)
    .nullish()
    .describe("Null resets it to 25"),
  queryTimeout: zod
    .int()
    .min(indexersIndexerEditQueryTimeoutMin)
    .max(indexersIndexerEditQueryTimeoutMax)
    .nullish()
    .describe("Seconds; null resets it to the Node's default, 30"),
  rss: zod.boolean().nullish().describe("Null resets it to on"),
  searches: zod
    .union([IndexersLimit, zod.null()])
    .exactOptional()
    .describe("Null turns the limit off"),
  searchesAtOnce: zod
    .int()
    .min(1)
    .max(indexersIndexerEditSearchesAtOnceMax)
    .nullish()
    .describe("Null resets it to 2"),
  values: zod
    .record(zod.string(), zod.string())
    .exactOptional()
    .describe(
      "A catalog or built-in site Indexer's settings to change, by name; a secret one sent empty keeps its saved value",
    ),
});

export type IndexersIndexerEdit = zod.input<typeof IndexersIndexerEdit>;
export type IndexersIndexerEditOutput = zod.output<typeof IndexersIndexerEdit>;

export const IndexersIndexerList = zod.object({
  indexers: zod.array(IndexersIndexer).describe("By name"),
});

export type IndexersIndexerList = zod.input<typeof IndexersIndexerList>;
export type IndexersIndexerListOutput = zod.output<typeof IndexersIndexerList>;

export const indexersNewIndexerAddressMax = 2048;

export const indexersNewIndexerAddressRegExp = new RegExp(
  "^https?://[^/?#]+(/[^?#]*)?(\\?[^#]*)?$",
);
export const indexersNewIndexerApiKeyMax = 256;

export const indexersNewIndexerBaseAddressMax = 2048;

export const indexersNewIndexerCodeMax = 16;

export const indexersNewIndexerDefinitionMax = 200;

export const indexersNewIndexerNameMax = 100;

export const indexersNewIndexerPortMax = 200;

export const indexersNewIndexerPriorityDefault = 25;
export const indexersNewIndexerPriorityMax = 50;

export const indexersNewIndexerQueryTimeoutMin = 10;
export const indexersNewIndexerQueryTimeoutMax = 300;

export const indexersNewIndexerSearchesAtOnceDefault = 2;
export const indexersNewIndexerSearchesAtOnceMax = 10;

export const indexersNewIndexerTrackerNameMax = 100;

export const IndexersNewIndexer = zod.object({
  address: zod
    .string()
    .max(indexersNewIndexerAddressMax)
    .regex(indexersNewIndexerAddressRegExp)
    .exactOptional()
    .describe(
      "A Torznab feed's base, to which SlipStream adds /api, or an RSS feed's whole address; required for both. Write-only",
    ),
  allowFailover: zod.boolean().exactOptional(),
  allowNoSize: zod.boolean().exactOptional().describe("Use an RSS feed whose items have no size"),
  apiKey: zod
    .string()
    .max(indexersNewIndexerApiKeyMax)
    .exactOptional()
    .describe("A Torznab feed's. Write-only"),
  automaticSearch: zod.boolean().exactOptional().describe("Defaults to on when omitted"),
  baseAddress: zod
    .string()
    .max(indexersNewIndexerBaseAddressMax)
    .exactOptional()
    .describe(
      "One of the definition's addresses, absent for its first; or a built-in site's address, one the site lists or a typed http or https one",
    ),
  captcha: IndexersCaptchaAnswer.exactOptional().describe(
    "The answer to a captcha loaded for this draft",
  ),
  categories: zod
    .array(zod.int())
    .nullish()
    .describe("Newznab category ids; absent for every category it advertises"),
  code: zod
    .string()
    .max(indexersNewIndexerCodeMax)
    .exactOptional()
    .describe("The current two-factor code, for a site whose sign-in asks for one"),
  cookie: IndexersPastedCookie.exactOptional().describe(
    "A browser cookie for an RSS feed that needs one, or for a catalog or built-in site Indexer whose site signs in with one. Write-only",
  ),
  definition: zod
    .string()
    .max(indexersNewIndexerDefinitionMax)
    .exactOptional()
    .describe("A catalog Indexer's definition id; required for one"),
  grabs: IndexersLimit.exactOptional(),
  homeNodeId: zod
    .uuid()
    .exactOptional()
    .describe("A Node with the Searching Role; absent for the default home"),
  kind: zod.enum(["catalog", "torznab", "rss", "native"]),
  media: zod
    .array(zod.string())
    .nullish()
    .describe(
      "The Content Types an RSS feed carries, in place of categories; required for an RSS feed",
    ),
  name: zod.string().min(1).max(indexersNewIndexerNameMax),
  on: zod.boolean().exactOptional().describe("Defaults to on when omitted"),
  port: zod
    .string()
    .max(indexersNewIndexerPortMax)
    .exactOptional()
    .describe("The built-in site's id; required for an Indexer of a built-in site"),
  priority: zod
    .int()
    .min(1)
    .max(indexersNewIndexerPriorityMax)
    .default(indexersNewIndexerPriorityDefault),
  queryTimeout: zod
    .int()
    .min(indexersNewIndexerQueryTimeoutMin)
    .max(indexersNewIndexerQueryTimeoutMax)
    .exactOptional()
    .describe("Seconds each request to it may take; absent for the Node's default, 30"),
  rss: zod.boolean().exactOptional().describe("Defaults to on when omitted"),
  searches: IndexersLimit.exactOptional(),
  searchesAtOnce: zod
    .int()
    .min(1)
    .max(indexersNewIndexerSearchesAtOnceMax)
    .default(indexersNewIndexerSearchesAtOnceDefault)
    .describe("How many background searches go to it at a time"),
  trackerName: zod
    .string()
    .max(indexersNewIndexerTrackerNameMax)
    .exactOptional()
    .describe(
      "The Tracker an RSS feed's torrents belong to when its items don't name their source; required for an RSS feed, omitted for a Torznab feed",
    ),
  values: zod
    .record(zod.string(), zod.string())
    .exactOptional()
    .describe(
      "A catalog or built-in site Indexer's settings by name, a checkbox's as true or false and a multiselect's as comma-separated option values; a setting left out takes its default. Sealed ones are write-only",
    ),
});

export type IndexersNewIndexer = zod.input<typeof IndexersNewIndexer>;
export type IndexersNewIndexerOutput = zod.output<typeof IndexersNewIndexer>;

export const indexersQueryReleasesMin = 0;

export const IndexersQuery = zod.object({
  completedAt: zod.iso.datetime({ offset: true }).nullable().describe("Null while it runs"),
  id: zod.uuid(),
  outcome: zod
    .union([
      zod.literal("ok"),
      zod.literal("limited"),
      zod.literal("failing"),
      zod.literal("stopped"),
      zod.literal("lost"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Null while it runs; lost when its Node never responded"),
  releases: zod.int().min(indexersQueryReleasesMin),
  reservedAt: zod.iso.datetime({ offset: true }),
  startedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its Node sent its first request; null before, or when it sent none"),
  use: zod.enum(["search", "recent", "fetch", "test"]),
});

export type IndexersQuery = zod.input<typeof IndexersQuery>;
export type IndexersQueryOutput = zod.output<typeof IndexersQuery>;

export const IndexersQueryList = zod.object({
  nextOffset: zod.int().nullable().describe("The offset of the next page; null on the last"),
  queries: zod.array(IndexersQuery).describe("Newest first"),
});

export type IndexersQueryList = zod.input<typeof IndexersQueryList>;
export type IndexersQueryListOutput = zod.output<typeof IndexersQueryList>;

export const IndexersRSSChanged = zod.object({
  indexerId: zod.uuid(),
});

export type IndexersRSSChanged = zod.input<typeof IndexersRSSChanged>;
export type IndexersRSSChangedOutput = zod.output<typeof IndexersRSSChanged>;

export const indexersReportItemsMin = 0;

export const IndexersReport = zod.object({
  items: zod.int().min(indexersReportItemsMin).describe("The newest items it listed"),
  searchModes: zod.array(IndexersSearchMode).describe("By mode"),
  sources: zod
    .array(zod.string())
    .describe(
      "The different sources a Torznab feed's items named: more than one is an aggregate feed",
    ),
});

export type IndexersReport = zod.input<typeof IndexersReport>;
export type IndexersReportOutput = zod.output<typeof IndexersReport>;

export const IndexersSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe("How long every request to an Indexer may fail before Health warns"),
});

export type IndexersSettings = zod.input<typeof IndexersSettings>;
export type IndexersSettingsOutput = zod.output<typeof IndexersSettings>;

export const IndexersSettingsChange = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type IndexersSettingsChange = zod.input<typeof IndexersSettingsChange>;
export type IndexersSettingsChangeOutput = zod.output<typeof IndexersSettingsChange>;

export const IndexersSettingsChanged = zod.object({});

export type IndexersSettingsChanged = zod.input<typeof IndexersSettingsChanged>;
export type IndexersSettingsChangedOutput = zod.output<typeof IndexersSettingsChanged>;

export const indexersSolverChangeAddressMax = 2048;

export const IndexersSolverChange = zod.object({
  address: zod
    .string()
    .max(indexersSolverChangeAddressMax)
    .describe(
      "An http or https address of a service that speaks FlareSolverr's API; empty removes the solver",
    ),
  timeout: zod.int().exactOptional().describe("Seconds from 10 to 180; null or left out is 60"),
});

export type IndexersSolverChange = zod.input<typeof IndexersSolverChange>;
export type IndexersSolverChangeOutput = zod.output<typeof IndexersSolverChange>;

export const IndexersStatusChanged = zod.object({
  indexerId: zod.uuid(),
});

export type IndexersStatusChanged = zod.input<typeof IndexersStatusChanged>;
export type IndexersStatusChangedOutput = zod.output<typeof IndexersStatusChanged>;

export const indexersTestBodyCodeMax = 16;

export const IndexersTestBody = zod.object({
  captcha: IndexersCaptchaAnswer.exactOptional().describe(
    "The answer to a captcha loaded for this Indexer",
  ),
  code: zod
    .string()
    .max(indexersTestBodyCodeMax)
    .exactOptional()
    .describe("The current two-factor code, for a site whose sign-in asks for one"),
});

export type IndexersTestBody = zod.input<typeof IndexersTestBody>;
export type IndexersTestBodyOutput = zod.output<typeof IndexersTestBody>;

export const IndexersTrackerChanged = zod.object({
  trackerId: zod.uuid(),
});

export type IndexersTrackerChanged = zod.input<typeof IndexersTrackerChanged>;
export type IndexersTrackerChangedOutput = zod.output<typeof IndexersTrackerChanged>;

export const installInputBodyVersionMax = 64;

export const InstallInputBody = zod.object({
  version: zod
    .string()
    .min(1)
    .max(installInputBodyVersionMax)
    .describe("The version the preview showed, such as 2.5.1"),
});

export type InstallInputBody = zod.input<typeof InstallInputBody>;
export type InstallInputBodyOutput = zod.output<typeof InstallInputBody>;

export const IntakeCount = zod.object({
  kind: zod
    .string()
    .describe(
      "setting, mail, client, connection, account, request, member, member-connection, email, indexer, or work:<Content Type> for Works",
    ),
  n: zod.int(),
  outcome: zod.enum(["bring", "stay", "have"]),
});

export type IntakeCount = zod.input<typeof IntakeCount>;
export type IntakeCountOutput = zod.output<typeof IntakeCount>;

export const IntakeFolder = zod.object({
  contentType: zod.string(),
  found: zod.int().describe("How many of its Works' folders are in the root"),
  id: zod.int(),
  path: zod.string().describe("As SlipStream v1 stored it"),
  root: zod.uuid().nullable().describe("The library root its Works go to; null leaves them behind"),
  works: zod.int(),
});

export type IntakeFolder = zod.input<typeof IntakeFolder>;
export type IntakeFolderOutput = zod.output<typeof IntakeFolder>;

export const IntakeFolderChoice = zod.object({
  id: zod.int(),
  root: zod
    .uuid()
    .nullable()
    .describe("A library root of the folder's kind; null leaves its Works behind"),
});

export type IntakeFolderChoice = zod.input<typeof IntakeFolderChoice>;
export type IntakeFolderChoiceOutput = zod.output<typeof IntakeFolderChoice>;

export const IntakeFoundNode = zod.object({
  account: zod
    .string()
    .describe("The account SlipStream runs as on the Node, whose default place was searched"),
  name: zod.string(),
  node: zod.uuid(),
  paths: zod
    .array(zod.string())
    .describe("SlipStream v1 databases at v1's default place, in the Node's path style"),
});

export type IntakeFoundNode = zod.input<typeof IntakeFoundNode>;
export type IntakeFoundNodeOutput = zod.output<typeof IntakeFoundNode>;

export const IntakeFoundOutputBody = zod.object({
  nodes: zod.array(IntakeFoundNode).describe("Each Ready Node that answered"),
});

export type IntakeFoundOutputBody = zod.input<typeof IntakeFoundOutputBody>;
export type IntakeFoundOutputBodyOutput = zod.output<typeof IntakeFoundOutputBody>;

export const IntakeKindProgress = zod.object({
  done: zod.int(),
  kind: zod.string(),
  total: zod.int(),
});

export type IntakeKindProgress = zod.input<typeof IntakeKindProgress>;
export type IntakeKindProgressOutput = zod.output<typeof IntakeKindProgress>;

export const intakeLeaveChoiceKindMax = 64;

export const intakeLeaveChoiceSourceIdMax = 512;

export const IntakeLeaveChoice = zod.object({
  kind: zod.string().max(intakeLeaveChoiceKindMax),
  leave: zod.boolean().describe("Leave the row behind; false brings it in"),
  sourceId: zod.string().max(intakeLeaveChoiceSourceIdMax),
});

export type IntakeLeaveChoice = zod.input<typeof IntakeLeaveChoice>;
export type IntakeLeaveChoiceOutput = zod.output<typeof IntakeLeaveChoice>;

export const IntakePerson = zod.object({
  admin: zod.boolean(),
  disabled: zod.boolean(),
  email: zod.string().describe("Empty for none"),
  id: zod.int(),
  username: zod.string(),
  you: zod.boolean().describe("This is the Admin who chose the file"),
});

export type IntakePerson = zod.input<typeof IntakePerson>;
export type IntakePersonOutput = zod.output<typeof IntakePerson>;

export const intakePersonChoiceEmailMax = 320;

export const IntakePersonChoice = zod.object({
  email: zod.string().max(intakePersonChoiceEmailMax).exactOptional().describe("Empty for none"),
  id: zod.int(),
  you: zod.boolean().exactOptional().describe("This admin row is you"),
});

export type IntakePersonChoice = zod.input<typeof IntakePersonChoice>;
export type IntakePersonChoiceOutput = zod.output<typeof IntakePersonChoice>;

export const IntakePlex = zod.object({
  id: zod.string(),
  name: zod.string(),
});

export type IntakePlex = zod.input<typeof IntakePlex>;
export type IntakePlexOutput = zod.output<typeof IntakePlex>;

export const IntakeProfile = zod.object({
  contentType: zod.string(),
  id: zod.int(),
  name: zod.string(),
  profile: zod
    .uuid()
    .nullable()
    .describe("The Profile its Works want; null while its kind has no default Profile"),
  works: zod.int(),
});

export type IntakeProfile = zod.input<typeof IntakeProfile>;
export type IntakeProfileOutput = zod.output<typeof IntakeProfile>;

export const IntakeProfileChoice = zod.object({
  id: zod.int(),
  profile: zod.uuid(),
});

export type IntakeProfileChoice = zod.input<typeof IntakeProfileChoice>;
export type IntakeProfileChoiceOutput = zod.output<typeof IntakeProfileChoice>;

export const IntakeReason = zod.object({
  code: zod.string(),
  text: zod.string(),
});

export type IntakeReason = zod.input<typeof IntakeReason>;
export type IntakeReasonOutput = zod.output<typeof IntakeReason>;

export const IntakeRefusal = zod.object({
  code: zod.enum([
    "not_v1",
    "v1_too_old",
    "v1_too_new",
    "v1_developer",
    "wal_without_shm",
    "unreadable",
  ]),
  text: zod.string().describe("What to do"),
});

export type IntakeRefusal = zod.input<typeof IntakeRefusal>;
export type IntakeRefusalOutput = zod.output<typeof IntakeRefusal>;

export const IntakeResetLink = zod.object({
  account: zod.uuid(),
  email: zod.email(),
  expiresAt: zod.iso.datetime({ offset: true }),
  name: zod.string(),
  url: zod.url(),
});

export type IntakeResetLink = zod.input<typeof IntakeResetLink>;
export type IntakeResetLinkOutput = zod.output<typeof IntakeResetLink>;

export const IntakeResetLinksOutputBody = zod.object({
  batch: zod.uuid().describe("The batch identity.reset-link-sent names as each email settles"),
  lifetime: zod.int().describe("How long each link works, in seconds"),
  links: zod.array(IntakeResetLink).describe("Shown only in this response"),
  mail: zod
    .boolean()
    .describe("Mail is set up, so the links are emailed one at a time; false: copy them only"),
});

export type IntakeResetLinksOutputBody = zod.input<typeof IntakeResetLinksOutputBody>;
export type IntakeResetLinksOutputBodyOutput = zod.output<typeof IntakeResetLinksOutputBody>;

export const IntakeRootMatching = zod.object({
  compared: zod.boolean().describe("The root's first comparison after the run finished"),
  contentType: zod.string(),
  label: zod.string().describe("The root in words, such as Movies library root on den"),
  matched: zod.int().describe("Of them, those with files"),
  path: zod.string(),
  root: zod.uuid(),
  waiting: zod
    .string()
    .exactOptional()
    .describe("The Node the comparison waits for while it isn't Ready"),
  works: zod.int().describe("Works brought in to the root"),
});

export type IntakeRootMatching = zod.input<typeof IntakeRootMatching>;
export type IntakeRootMatchingOutput = zod.output<typeof IntakeRootMatching>;

export const IntakeRow = zod.object({
  folder: zod
    .string()
    .exactOptional()
    .describe("A Work's folder in its library root, once found there"),
  kind: zod.string(),
  label: zod.string(),
  outcome: zod.enum(["bring", "stay", "have"]),
  reason: IntakeReason.exactOptional().describe(
    "Why it stays behind, or how it comes over changed",
  ),
  sourceId: zod.string().describe("The row's id in the source"),
});

export type IntakeRow = zod.input<typeof IntakeRow>;
export type IntakeRowOutput = zod.output<typeof IntakeRow>;

export const IntakeRowsOutputBody = zod.object({
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  rows: zod.array(IntakeRow),
});

export type IntakeRowsOutputBody = zod.input<typeof IntakeRowsOutputBody>;
export type IntakeRowsOutputBodyOutput = zod.output<typeof IntakeRowsOutputBody>;

export const IntakeRun = zod.object({
  counts: zod.array(IntakeCount),
  folders: zod.array(IntakeFolder).describe("SlipStream v1's library folders; empty until ready"),
  id: zod.uuid(),
  kinds: zod
    .array(IntakeKindProgress)
    .describe("Rows brought in so far per kind, once bringing in started"),
  node: zod.uuid(),
  notResponding: zod
    .string()
    .exactOptional()
    .describe(
      "The metadata source that didn't answer the last read while fetching, such as TMDB; SlipStream retries automatically",
    ),
  path: zod.string(),
  people: zod.array(IntakePerson).describe("SlipStream v1's users; empty until ready"),
  plex: IntakePlex.exactOptional().describe(
    "SlipStream v1's Plex server, which Connect Plex chooses",
  ),
  profiles: zod
    .array(IntakeProfile)
    .describe("SlipStream v1's quality profiles; empty until ready"),
  progress: EngineProgress.exactOptional().describe("Records read so far; only while fetching"),
  refusal: IntakeRefusal.exactOptional().describe("Why the file isn't read; only while refused"),
  roots: zod
    .array(IntakeRootMatching)
    .describe("How matching files goes on each library root, once brought in"),
  sent: zod.int().describe("People brought in whose Reset link email went out"),
  snapshotAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When the snapshot was taken; absent while reading"),
  source: zod.enum(["slipstream-v1"]),
  state: zod.enum(["reading", "refused", "fetching", "ready", "bringing-in", "brought-in"]),
  unsent: zod.int().describe("People brought in a Reset link reaches who weren't sent one"),
});

export type IntakeRun = zod.input<typeof IntakeRun>;
export type IntakeRunOutput = zod.output<typeof IntakeRun>;

export const JobsChanged = zod.object({});

export type JobsChanged = zod.input<typeof JobsChanged>;
export type JobsChangedOutput = zod.output<typeof JobsChanged>;

export const joinInputBodyDisplayNameMax = 100;

export const joinInputBodyPinRegExp = new RegExp("^[0-9]{4}$");

export const JoinInputBody = zod.object({
  displayName: zod.string().min(1).max(joinInputBodyDisplayNameMax),
  pin: zod.string().regex(joinInputBodyPinRegExp),
});

export type JoinInputBody = zod.input<typeof JoinInputBody>;
export type JoinInputBodyOutput = zod.output<typeof JoinInputBody>;

export const MediaserversKind = zod.enum(["plex", "jellyfin", "emby"]);

export type MediaserversKind = zod.input<typeof MediaserversKind>;
export type MediaserversKindOutput = zod.output<typeof MediaserversKind>;

export const MediaserversKindView = zod.object({
  browser: zod.boolean().describe("The kind takes a browser address, which Open in uses"),
  floor: zod.string().describe("The oldest version SlipStream supports, such as 12.2"),
  kind: MediaserversKind,
  label: zod.string().describe("The product's name, such as Jellyfin"),
  signIn: zod
    .enum(["plex_pin", "api_key_or_admin"])
    .describe(
      "plex_pin signs in with a Plex account; api_key_or_admin takes an API key or an administrator's name and password",
    ),
});

export type MediaserversKindView = zod.input<typeof MediaserversKindView>;
export type MediaserversKindViewOutput = zod.output<typeof MediaserversKindView>;

export const KindsOutputBody = zod.object({
  kinds: zod.array(MediaserversKindView).describe("In the order the Add sheet offers them"),
});

export type KindsOutputBody = zod.input<typeof KindsOutputBody>;
export type KindsOutputBodyOutput = zod.output<typeof KindsOutputBody>;

export const LibraryScanSettingsInputBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type LibraryScanSettingsInputBody = zod.input<typeof LibraryScanSettingsInputBody>;
export type LibraryScanSettingsInputBodyOutput = zod.output<typeof LibraryScanSettingsInputBody>;

export const linkUserInputBodyUserIdMax = 256;

export const LinkUserInputBody = zod.object({
  userId: zod
    .string()
    .min(1)
    .max(linkUserInputBodyUserIdMax)
    .describe("A user id from listMediaServerUsers"),
});

export type LinkUserInputBody = zod.input<typeof LinkUserInputBody>;
export type LinkUserInputBodyOutput = zod.output<typeof LinkUserInputBody>;

export const LiveAccessChanged = zod.object({});

export type LiveAccessChanged = zod.input<typeof LiveAccessChanged>;
export type LiveAccessChangedOutput = zod.output<typeof LiveAccessChanged>;

export const LiveResync = zod.object({});

export type LiveResync = zod.input<typeof LiveResync>;
export type LiveResyncOutput = zod.output<typeof LiveResync>;

export const LiveSessionEnded = zod.object({
  reason: zod.enum(["signed-out", "expired", "revoked"]),
});

export type LiveSessionEnded = zod.input<typeof LiveSessionEnded>;
export type LiveSessionEndedOutput = zod.output<typeof LiveSessionEnded>;

export const MailSettings = zod.object({
  fromAddress: zod.string(),
  fromName: zod.string(),
  host: zod.string().describe("Empty until email is set up"),
  passwordSet: zod.boolean().describe("Whether a password is saved; it is never shown"),
  port: zod.int().min(1),
  security: zod.enum(["none", "starttls", "tls"]),
  username: zod.string().describe("Empty when the server takes no sign-in"),
});

export type MailSettings = zod.input<typeof MailSettings>;
export type MailSettingsOutput = zod.output<typeof MailSettings>;

export const mailSettingsPatchFromAddressMax = 254;

export const mailSettingsPatchFromNameMax = 100;

export const mailSettingsPatchHostMax = 253;

export const mailSettingsPatchPasswordMax = 1024;

export const mailSettingsPatchUsernameMax = 254;

export const MailSettingsPatch = zod.object({
  fromAddress: zod.string().max(mailSettingsPatchFromAddressMax).exactOptional(),
  fromName: zod.string().max(mailSettingsPatchFromNameMax).exactOptional(),
  host: zod.string().max(mailSettingsPatchHostMax).exactOptional(),
  password: zod
    .string()
    .max(mailSettingsPatchPasswordMax)
    .exactOptional()
    .describe("Write-only; empty clears it"),
  port: zod.int().min(1).exactOptional(),
  security: zod.enum(["none", "starttls", "tls"]).exactOptional(),
  username: zod.string().max(mailSettingsPatchUsernameMax).exactOptional(),
});

export type MailSettingsPatch = zod.input<typeof MailSettingsPatch>;
export type MailSettingsPatchOutput = zod.output<typeof MailSettingsPatch>;

export const makeAccountInputBodyPasswordMax = 1024;

export const makeAccountInputBodyUsernameMax = 100;

export const MakeAccountInputBody = zod.object({
  password: zod
    .string()
    .min(1)
    .max(makeAccountInputBodyPasswordMax)
    .describe(
      "Write-only. The Member's password for the server's app, set on the server and never stored",
    ),
  username: zod
    .string()
    .min(1)
    .max(makeAccountInputBodyUsernameMax)
    .describe("The name the Member signs in to the server's app with"),
});

export type MakeAccountInputBody = zod.input<typeof MakeAccountInputBody>;
export type MakeAccountInputBodyOutput = zod.output<typeof MakeAccountInputBody>;

export const makeFolderInputBodyNameMax = 255;

export const makeFolderInputBodyParentMax = 4096;

export const MakeFolderInputBody = zod.object({
  name: zod.string().min(1).max(makeFolderInputBodyNameMax).describe("The new folder's name"),
  parent: zod
    .string()
    .min(1)
    .max(makeFolderInputBodyParentMax)
    .describe("An existing folder on the Node"),
});

export type MakeFolderInputBody = zod.input<typeof MakeFolderInputBody>;
export type MakeFolderInputBodyOutput = zod.output<typeof MakeFolderInputBody>;

export const makeRequestInputBodyContentTypeMax = 64;

export const makeRequestInputBodyItemsMax = 10000;

export const makeRequestInputBodyKeyMax = 200;

export const makeRequestInputBodyLevelsMax = 1000;

export const makeRequestInputBodyNoteMax = 200;

export const MakeRequestInputBody = zod.object({
  contentType: zod.string().max(makeRequestInputBodyContentTypeMax),
  future: zod.boolean().exactOptional().describe("Also request the Items a refresh adds"),
  items: zod
    .array(zod.string())
    .max(makeRequestInputBodyItemsMax)
    .nullish()
    .describe(
      "Item keys to request on their own. With no levels and no Items the Request is the whole Work, for a Content Type whose Works have one Item",
    ),
  key: zod.string().max(makeRequestInputBodyKeyMax),
  levels: zod
    .array(zod.string())
    .max(makeRequestInputBodyLevelsMax)
    .nullish()
    .describe("Level keys to request whole"),
  note: zod
    .string()
    .max(makeRequestInputBodyNoteMax)
    .exactOptional()
    .describe("A note for the Admins"),
});

export type MakeRequestInputBody = zod.input<typeof MakeRequestInputBody>;
export type MakeRequestInputBodyOutput = zod.output<typeof MakeRequestInputBody>;

export const MediaserversLibrary = zod.object({
  folder: zod
    .string()
    .describe("The library folder the mapping's folder sits inside, as the server names it"),
  key: zod.string().describe("Plex's section key, or the Jellyfin or Emby library ItemId"),
  name: zod.string(),
});

export type MediaserversLibrary = zod.input<typeof MediaserversLibrary>;
export type MediaserversLibraryOutput = zod.output<typeof MediaserversLibrary>;

export const MediaserversMappingView = zod.object({
  confirmed: zod
    .boolean()
    .describe("false while a guess or after the root was re-homed, and changes under it wait"),
  guess: zod
    .boolean()
    .describe("SlipStream pre-filled the folder from shared trailing folder names"),
  library: MediaserversLibrary.exactOptional().describe(
    "The library the folder sits inside; absent when shown is false",
  ),
  rootId: zod.uuid(),
  rootName: zod
    .string()
    .describe("The root's display name, such as Movies library root on Media server"),
  rootNode: MediaserversNodeRef.describe("The Storage Node whose disk holds the root"),
  scanned: zod
    .boolean()
    .describe("The server has content under the folder, or a full scan of its library ended"),
  serverFolder: zod
    .string()
    .exactOptional()
    .describe("The path the server uses for the root's folder; absent when shown is false"),
  shown: zod
    .boolean()
    .describe(
      "false for a root that isn't in one of this server's libraries, which gets no changes",
    ),
  words: zod
    .string()
    .exactOptional()
    .describe(
      "What to do about the mapping, such as Living room Plex won't get changes for files in Movies (D:).",
    ),
});

export type MediaserversMappingView = zod.input<typeof MediaserversMappingView>;
export type MediaserversMappingViewOutput = zod.output<typeof MediaserversMappingView>;

export const MappingsOutputBody = zod.object({
  mappings: zod.array(MediaserversMappingView),
});

export type MappingsOutputBody = zod.input<typeof MappingsOutputBody>;
export type MappingsOutputBodyOutput = zod.output<typeof MappingsOutputBody>;

export const MediaserversAccessChanged = zod.object({});

export type MediaserversAccessChanged = zod.input<typeof MediaserversAccessChanged>;
export type MediaserversAccessChangedOutput = zod.output<typeof MediaserversAccessChanged>;

export const MediaserversAccessServer = zod.object({
  access: zod
    .enum(["plex_tv", "users"])
    .describe(
      "How Members get access: plex_tv through a Plex share, users with a user the Member makes or the Admin links",
    ),
  id: zod.uuid(),
  kind: MediaserversKind,
  name: zod.string(),
});

export type MediaserversAccessServer = zod.input<typeof MediaserversAccessServer>;
export type MediaserversAccessServerOutput = zod.output<typeof MediaserversAccessServer>;

export const MediaserversAccessMember = zod.object({
  accountId: zod
    .uuid()
    .exactOptional()
    .describe("Absent once the Account is deleted and the row waits for its removal"),
  disabled: zod.boolean().describe("Whether the Account is turned off"),
  email: zod.email().exactOptional().describe("Absent once the Account is deleted"),
  name: zod.string(),
});

export type MediaserversAccessMember = zod.input<typeof MediaserversAccessMember>;
export type MediaserversAccessMemberOutput = zod.output<typeof MediaserversAccessMember>;

export const MediaserversPlexPart = zod.object({
  byHand: zod.boolean().describe("The Admin shared the server in Plex and marked it as added"),
  email: zod
    .email()
    .exactOptional()
    .describe("The Member's Plex email; absent until the Member signs in to Plex"),
  plexHome: zod
    .boolean()
    .describe(
      "True when the Member is offered or added to the Plex Home; false for a share as a friend",
    ),
  username: zod
    .string()
    .exactOptional()
    .describe("The Member's Plex username; absent until the Member signs in to Plex"),
});

export type MediaserversPlexPart = zod.input<typeof MediaserversPlexPart>;
export type MediaserversPlexPartOutput = zod.output<typeof MediaserversPlexPart>;

export const MediaserversAccessProblem = zod.object({
  code: zod.enum([
    "plex_refused",
    "plex_libraries_short",
    "username_taken",
    "server_refused",
    "media_server_unreached",
    "failed",
  ]),
  detail: zod.string().exactOptional().describe("What went wrong, as a sentence for an Admin"),
});

export type MediaserversAccessProblem = zod.input<typeof MediaserversAccessProblem>;
export type MediaserversAccessProblemOutput = zod.output<typeof MediaserversAccessProblem>;

export const MediaserversUserPart = zod.object({
  username: zod.string(),
});

export type MediaserversUserPart = zod.input<typeof MediaserversUserPart>;
export type MediaserversUserPartOutput = zod.output<typeof MediaserversUserPart>;

export const MediaserversAccessView = zod.object({
  actions: zod
    .array(
      zod.enum([
        "shareFriend",
        "shareHome",
        "markAdded",
        "check",
        "link",
        "offer",
        "retryRemove",
        "remove",
      ]),
    )
    .describe("What this Admin may start on the row, in the order the screen shows them"),
  changedAt: zod.iso.datetime({ offset: true }),
  id: zod.uuid(),
  libraries: zod
    .array(zod.string())
    .describe("The server's libraries for Members by name, for sharing by hand"),
  member: MediaserversAccessMember,
  needsYou: zod
    .boolean()
    .describe(
      "Whether the row waits on an Admin: a share to make or accept, or a removal to try again",
    ),
  plex: MediaserversPlexPart.exactOptional().describe("Plex rows only"),
  problem: MediaserversAccessProblem.exactOptional().describe(
    "The last call that failed on the row; absent once a move succeeds",
  ),
  server: MediaserversAccessServer,
  state: zod.enum(["offered", "waiting", "shared", "making", "active", "removing", "removed"]),
  user: MediaserversUserPart.exactOptional().describe(
    "Jellyfin and Emby rows with a user on the server",
  ),
});

export type MediaserversAccessView = zod.input<typeof MediaserversAccessView>;
export type MediaserversAccessViewOutput = zod.output<typeof MediaserversAccessView>;

export const MediaserversAccessList = zod.object({
  offerable: zod
    .array(MediaserversAccessServer)
    .nullish()
    .describe("With account: the servers shown to Members that the Member has no access to yet"),
  plexHomeUsed: zod
    .boolean()
    .describe(
      "Whether a Member is in the Plex Home through SlipStream: a shared or active row added to Plex Home",
    ),
  plexPass: zod
    .boolean()
    .describe("Whether SlipStream's Plex account has Plex Pass, which Add to Plex Home needs"),
  rows: zod.array(MediaserversAccessView).describe("The rows under Needs you first, then the rest"),
});

export type MediaserversAccessList = zod.input<typeof MediaserversAccessList>;
export type MediaserversAccessListOutput = zod.output<typeof MediaserversAccessList>;

export const MediaserversAccountView = zod.object({
  expiresAt: zod.iso.datetime({ offset: true }).describe("When the sign-in expires unless renewed"),
  name: zod.string().describe("The Plex account's name"),
  plexPass: zod.boolean(),
  refused: zod.boolean().describe("plex.tv refused the last renewal. Sign in with Plex again."),
  renewedAt: zod.iso.datetime({ offset: true }).exactOptional(),
  signedInAt: zod.iso.datetime({ offset: true }),
});

export type MediaserversAccountView = zod.input<typeof MediaserversAccountView>;
export type MediaserversAccountViewOutput = zod.output<typeof MediaserversAccountView>;

export const MediaserversActed = zod.object({
  mail: MailOutcome.exactOptional().describe(
    "What became of the email telling the Member they can watch, when the operation sent one",
  ),
  row: MediaserversAccessView.exactOptional().describe(
    "The row after the operation; absent when it deleted the row",
  ),
});

export type MediaserversActed = zod.input<typeof MediaserversActed>;
export type MediaserversActedOutput = zod.output<typeof MediaserversActed>;

export const MediaserversChangeProblem = zod.object({
  detail: zod.string().exactOptional().describe("The server's own message or the transport error"),
  reason: zod.enum(["unreachable", "refused", "other_server", "unsupported", "failed"]),
});

export type MediaserversChangeProblem = zod.input<typeof MediaserversChangeProblem>;
export type MediaserversChangeProblemOutput = zod.output<typeof MediaserversChangeProblem>;

export const mediaserversChangeViewAttemptsMin = 0;

export const MediaserversChangeView = zod.object({
  attempts: zod.int().min(mediaserversChangeViewAttemptsMin),
  createdAt: zod.iso.datetime({ offset: true }),
  fromPath: zod.string().exactOptional().describe("Where a moved or renamed file was"),
  id: zod.uuid(),
  kind: zod.enum([
    "added",
    "replaced",
    "removed",
    "moved",
    "sidecar_added",
    "sidecar_replaced",
    "sidecar_removed",
    "library",
  ]),
  lost: zod
    .array(zod.enum(["watch_state", "play_count", "last_played", "rating", "collections"]))
    .describe("What a move or rename couldn't carry to the new item"),
  path: zod.string().describe("The file's path in its root; empty for a whole library"),
  problem: MediaserversChangeProblem.exactOptional().describe(
    "Why the last attempt failed; absent once a step succeeds",
  ),
  result: zod.enum(["accepted", "covered", "converted"]).exactOptional().describe("Set once sent"),
  sentAt: zod.iso.datetime({ offset: true }).exactOptional(),
  state: zod.enum(["prepared", "due", "sending", "sent"]),
  step: zod.enum([
    "none",
    "snapshotted",
    "scanned",
    "source_scanned",
    "confirmed",
    "idle",
    "reported",
    "settled",
    "old_removed",
    "new_added",
    "new_found",
    "restored",
  ]),
  words: zod
    .string()
    .describe("The change as a person reads it, with its result or its last failure"),
});

export type MediaserversChangeView = zod.input<typeof MediaserversChangeView>;
export type MediaserversChangeViewOutput = zod.output<typeof MediaserversChangeView>;

export const MediaserversChanged = zod.object({
  serverIds: zod.array(zod.uuid()),
});

export type MediaserversChanged = zod.input<typeof MediaserversChanged>;
export type MediaserversChangedOutput = zod.output<typeof MediaserversChanged>;

export const mediaserversChangesFailingMin = 0;

export const mediaserversChangesWaitingMin = 0;

export const MediaserversChanges = zod.object({
  changes: zod.array(MediaserversChangeView).describe("Newest first"),
  failing: zod
    .int()
    .min(mediaserversChangesFailingMin)
    .describe("The server's unsent changes whose last attempt failed, across every page"),
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  waiting: zod
    .int()
    .min(mediaserversChangesWaitingMin)
    .describe("The server's unsent changes that aren't failing, across every page"),
});

export type MediaserversChanges = zod.input<typeof MediaserversChanges>;
export type MediaserversChangesOutput = zod.output<typeof MediaserversChanges>;

export const mediaserversDraftBodyAddressMax = 2048;

export const mediaserversDraftBodyApiKeyMax = 1024;

export const mediaserversDraftBodyBrowserAddressMax = 2048;

export const mediaserversDraftBodyDeviceIdMax = 256;

export const mediaserversDraftBodyFallbackAddressMax = 2048;

export const mediaserversDraftBodyNameMax = 100;

export const mediaserversDraftBodyPlexServerMax = 256;

export const MediaserversDraftBody = zod.object({
  address: zod
    .string()
    .max(mediaserversDraftBodyAddressMax)
    .exactOptional()
    .describe(
      "The address the Connect from Node uses, such as http://localhost:8096; absent for Plex, whose address SlipStream picks from the server's connections",
    ),
  apiKey: zod
    .string()
    .max(mediaserversDraftBodyApiKeyMax)
    .exactOptional()
    .describe("Jellyfin and Emby. Write-only"),
  browserAddress: zod
    .string()
    .max(mediaserversDraftBodyBrowserAddressMax)
    .exactOptional()
    .describe(
      "Jellyfin and Emby: the address the Open in button opens; absent when there is no Open in button",
    ),
  deviceId: zod
    .string()
    .max(mediaserversDraftBodyDeviceIdMax)
    .exactOptional()
    .describe("Jellyfin and Emby: the deviceId an administrator sign-in returned"),
  fallbackAddress: zod
    .string()
    .max(mediaserversDraftBodyFallbackAddressMax)
    .exactOptional()
    .describe(
      "The address the Controller uses while the Connect from Node is offline; absent when it uses address",
    ),
  kind: zod.string().min(1).describe("One of the kinds listMediaServerKinds lists"),
  name: zod.string().min(1).max(mediaserversDraftBodyNameMax).describe("Such as Living room Plex"),
  plexServer: zod
    .string()
    .max(mediaserversDraftBodyPlexServerMax)
    .exactOptional()
    .describe("Plex: a machineIdentifier from listPlexServers"),
  reachingNodeId: zod.uuid().describe("The Controller, or a Node with the Media Server link Role"),
  runsOnNodeId: zod
    .uuid()
    .exactOptional()
    .describe("The Node the server runs on; absent when it runs on none"),
});

export type MediaserversDraftBody = zod.input<typeof MediaserversDraftBody>;
export type MediaserversDraftBodyOutput = zod.output<typeof MediaserversDraftBody>;

export const MediaserversFound = zod.object({
  workIds: zod.array(zod.uuid()),
});

export type MediaserversFound = zod.input<typeof MediaserversFound>;
export type MediaserversFoundOutput = zod.output<typeof MediaserversFound>;

export const MediaserversHowToWatch = zod.object({
  address: zod
    .url()
    .exactOptional()
    .describe("The server's Address for Members; absent on Plex, and when the Admin set none"),
  app: zod.string().describe("The app to get: Plex, Jellyfin or Emby"),
  signInAs: zod.string().describe("The Plex username, or the username on the server"),
});

export type MediaserversHowToWatch = zod.input<typeof MediaserversHowToWatch>;
export type MediaserversHowToWatchOutput = zod.output<typeof MediaserversHowToWatch>;

export const MediaserversLibraryView = zod.object({
  folders: zod.array(zod.string()).describe("Each library folder as the server names it"),
  key: zod.string(),
  name: zod.string(),
});

export type MediaserversLibraryView = zod.input<typeof MediaserversLibraryView>;
export type MediaserversLibraryViewOutput = zod.output<typeof MediaserversLibraryView>;

export const MediaserversLibraries = zod.object({
  libraries: zod.array(MediaserversLibraryView),
  mappings: zod
    .array(MediaserversMappingView)
    .describe("Every library root, pre-filled where it has no saved mapping"),
});

export type MediaserversLibraries = zod.input<typeof MediaserversLibraries>;
export type MediaserversLibrariesOutput = zod.output<typeof MediaserversLibraries>;

export const mediaserversLibraryChoiceKeyMax = 256;

export const mediaserversLibraryChoiceNameMax = 256;

export const MediaserversLibraryChoice = zod.object({
  key: zod
    .string()
    .min(1)
    .max(mediaserversLibraryChoiceKeyMax)
    .describe("Plex's section key, or the Jellyfin or Emby library ItemId"),
  name: zod.string().min(1).max(mediaserversLibraryChoiceNameMax),
});

export type MediaserversLibraryChoice = zod.input<typeof MediaserversLibraryChoice>;
export type MediaserversLibraryChoiceOutput = zod.output<typeof MediaserversLibraryChoice>;

export const mediaserversMappingInputServerFolderMax = 4096;

export const MediaserversMappingInput = zod.object({
  rootId: zod.uuid(),
  serverFolder: zod
    .string()
    .max(mediaserversMappingInputServerFolderMax)
    .exactOptional()
    .describe(
      "Required when shown: the root's folder as the server sees it, such as /data/movies or D:\\Movies",
    ),
  shown: zod.boolean(),
});

export type MediaserversMappingInput = zod.input<typeof MediaserversMappingInput>;
export type MediaserversMappingInputOutput = zod.output<typeof MediaserversMappingInput>;

export const mediaserversMappingsBodyMappingsMax = 1000;

export const MediaserversMappingsBody = zod.object({
  mappings: zod.array(MediaserversMappingInput).max(mediaserversMappingsBodyMappingsMax),
});

export type MediaserversMappingsBody = zod.input<typeof MediaserversMappingsBody>;
export type MediaserversMappingsBodyOutput = zod.output<typeof MediaserversMappingsBody>;

export const MediaserversMemberPin = zod.object({
  authUrl: zod
    .url()
    .describe("Open it in a new tab, or in this one on a phone, where the Member signs in to Plex"),
  expiresAt: zod.iso.datetime({ offset: true }),
  pinId: zod.int(),
});

export type MediaserversMemberPin = zod.input<typeof MediaserversMemberPin>;
export type MediaserversMemberPinOutput = zod.output<typeof MediaserversMemberPin>;

export const MediaserversMemberPinState = zod.object({
  refusal: zod
    .enum(["plex_account_taken", "plex_account_owner", "plex_account_other"])
    .exactOptional()
    .describe("Set when state is refused"),
  state: zod.enum(["waiting", "expired", "signed_in", "refused"]),
});

export type MediaserversMemberPinState = zod.input<typeof MediaserversMemberPinState>;
export type MediaserversMemberPinStateOutput = zod.output<typeof MediaserversMemberPinState>;

export const MediaserversMyPlex = zod.object({
  username: zod.string(),
});

export type MediaserversMyPlex = zod.input<typeof MediaserversMyPlex>;
export type MediaserversMyPlexOutput = zod.output<typeof MediaserversMyPlex>;

export const MediaserversMyServer = zod.object({
  access: zod.enum(["plex_tv", "users"]),
  label: zod.string().describe("The kind's product name, such as Jellyfin"),
  name: zod.string(),
});

export type MediaserversMyServer = zod.input<typeof MediaserversMyServer>;
export type MediaserversMyServerOutput = zod.output<typeof MediaserversMyServer>;

export const MediaserversMyAccessRow = zod.object({
  actions: zod
    .array(zod.enum(["check", "anotherPlex", "makeAccount"]))
    .describe("What the Member may start on the row"),
  adminName: zod.string().describe("The Admin to ask about this server"),
  howToWatch: MediaserversHowToWatch.exactOptional().describe("Absent while pending"),
  id: zod.uuid(),
  pending: zod.boolean().describe("Whether the Member still has something to do or wait for"),
  server: MediaserversMyServer,
  state: zod.enum(["offered", "waiting", "shared", "making", "active"]),
});

export type MediaserversMyAccessRow = zod.input<typeof MediaserversMyAccessRow>;
export type MediaserversMyAccessRowOutput = zod.output<typeof MediaserversMyAccessRow>;

export const MediaserversMyAccess = zod.object({
  mailSetUp: zod
    .boolean()
    .describe("Whether SlipStream can send email, so the Member hears when a share is made"),
  plex: MediaserversMyPlex.exactOptional().describe(
    "The Plex account the Member signed in to Plex as; absent before a sign-in",
  ),
  plexPassLine: zod
    .boolean()
    .describe(
      "Whether How to watch carries Plex's Plex Pass rule: the Member has a Plex row and SlipStream's Plex account has no Plex Pass",
    ),
  rows: zod.array(MediaserversMyAccessRow).describe("In the Admin's server order"),
});

export type MediaserversMyAccess = zod.input<typeof MediaserversMyAccess>;
export type MediaserversMyAccessOutput = zod.output<typeof MediaserversMyAccess>;

export const MediaserversMyAccessChanged = zod.object({});

export type MediaserversMyAccessChanged = zod.input<typeof MediaserversMyAccessChanged>;
export type MediaserversMyAccessChangedOutput = zod.output<typeof MediaserversMyAccessChanged>;

export const mediaserversPatchBodyAddressMax = 2048;

export const mediaserversPatchBodyApiKeyMax = 1024;

export const mediaserversPatchBodyMemberLibrariesMax = 1000;

export const mediaserversPatchBodyNameMax = 100;

export const MediaserversPatchBody = zod.object({
  address: zod.string().min(1).max(mediaserversPatchBodyAddressMax).exactOptional(),
  apiKey: zod
    .string()
    .min(1)
    .max(mediaserversPatchBodyApiKeyMax)
    .exactOptional()
    .describe(
      "Jellyfin and Emby. Write-only. A key from signInToMediaServer keeps the server's saved deviceId, since the key isn't tied to a device",
    ),
  browserAddress: zod.string().nullish().describe("null to hide the Open in button"),
  fallbackAddress: zod.string().nullish().describe("null to use address"),
  memberAddress: zod
    .string()
    .nullish()
    .describe("Jellyfin and Emby: the address How to watch gives Members; null to give none"),
  memberLibraries: zod
    .array(MediaserversLibraryChoice)
    .max(mediaserversPatchBodyMemberLibrariesMax)
    .exactOptional()
    .describe(
      "The Libraries for Members, from listMediaServerLibraries; never empty while membersSee is on",
    ),
  membersSee: zod
    .boolean()
    .exactOptional()
    .describe(
      "Show to Members. Turning it on the first time picks the libraries behind the shown Path mappings, unless memberLibraries names others",
    ),
  name: zod.string().min(1).max(mediaserversPatchBodyNameMax).exactOptional(),
  pausesConversions: zod
    .boolean()
    .exactOptional()
    .describe("Pause Conversions on the Node it runs on while it transcodes video"),
  reachingNodeId: zod.uuid().exactOptional(),
  runsOnNodeId: zod.string().nullish().describe("A Node id; null when the server runs on no Node"),
});

export type MediaserversPatchBody = zod.input<typeof MediaserversPatchBody>;
export type MediaserversPatchBodyOutput = zod.output<typeof MediaserversPatchBody>;

export const mediaserversPinBodyForwardMax = 2048;

export const MediaserversPinBody = zod.object({
  forward: zod
    .url()
    .max(mediaserversPinBodyForwardMax)
    .describe("Where plex.tv sends the browser back to once the Admin signs in"),
});

export type MediaserversPinBody = zod.input<typeof MediaserversPinBody>;
export type MediaserversPinBodyOutput = zod.output<typeof MediaserversPinBody>;

export const MediaserversReceivedView = zod.object({
  audioCodec: zod.string().nullable().describe("null when unreported"),
  bitrate: zod.int().nullable().describe("Bits a second; null when unreported"),
  channels: zod.int().nullable().describe("null when unreported"),
  container: zod.string().nullable().describe("null when unreported"),
  height: zod.int().nullable().describe("null when unreported"),
  videoCodec: zod.string().nullable().describe("null when unreported"),
});

export type MediaserversReceivedView = zod.input<typeof MediaserversReceivedView>;
export type MediaserversReceivedViewOutput = zod.output<typeof MediaserversReceivedView>;

export const MediaserversPlayWorkView = zod.object({
  label: zod.string(),
  title: zod.string(),
  workId: zod.uuid(),
});

export type MediaserversPlayWorkView = zod.input<typeof MediaserversPlayWorkView>;
export type MediaserversPlayWorkViewOutput = zod.output<typeof MediaserversPlayWorkView>;

export const MediaserversPlayView = zod.object({
  audio: zod.enum(["direct", "transcode", "none"]),
  decision: zod.enum(["direct_play", "direct_stream", "transcode"]),
  endedAt: zod.iso.datetime({ offset: true }).nullable().describe("null while the play is open"),
  hardware: zod.boolean(),
  id: zod.uuid(),
  lastSeenAt: zod.iso.datetime({ offset: true }),
  path: zod.string().describe("The file as the server names it"),
  platform: zod.string(),
  player: zod.string(),
  playerKey: zod.string(),
  product: zod.string(),
  reasons: zod.array(zod.string()),
  received: MediaserversReceivedView,
  startedAt: zod.iso.datetime({ offset: true }),
  subtitles: zod.enum(["none", "direct", "burned"]),
  user: zod.string(),
  video: zod.enum(["direct", "transcode", "none"]),
  work: MediaserversPlayWorkView.exactOptional().describe("Absent while the play has no snapshot"),
});

export type MediaserversPlayView = zod.input<typeof MediaserversPlayView>;
export type MediaserversPlayViewOutput = zod.output<typeof MediaserversPlayView>;

export const MediaserversPlays = zod.object({
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  plays: zod.array(MediaserversPlayView).describe("Newest first"),
});

export type MediaserversPlays = zod.input<typeof MediaserversPlays>;
export type MediaserversPlaysOutput = zod.output<typeof MediaserversPlays>;

export const MediaserversPlaysChanged = zod.object({
  serverIds: zod.array(zod.uuid()),
});

export type MediaserversPlaysChanged = zod.input<typeof MediaserversPlaysChanged>;
export type MediaserversPlaysChangedOutput = zod.output<typeof MediaserversPlaysChanged>;

export const MediaserversReached = zod.object({
  nodeId: zod.uuid(),
  ok: zod.boolean(),
});

export type MediaserversReached = zod.input<typeof MediaserversReached>;
export type MediaserversReachedOutput = zod.output<typeof MediaserversReached>;

export const MediaserversPlexConnection = zod.object({
  https: zod.boolean(),
  local: zod.boolean(),
  reachedFrom: zod
    .array(MediaserversReached)
    .describe("The Controller and each Node with the Media Server link Role"),
  uri: zod.url(),
});

export type MediaserversPlexConnection = zod.input<typeof MediaserversPlexConnection>;
export type MediaserversPlexConnectionOutput = zod.output<typeof MediaserversPlexConnection>;

export const MediaserversPlexPin = zod.object({
  authUrl: zod.url().describe("Open it in a new tab, where the Admin signs in to Plex"),
  expiresAt: zod.iso.datetime({ offset: true }),
  pinId: zod.int(),
});

export type MediaserversPlexPin = zod.input<typeof MediaserversPlexPin>;
export type MediaserversPlexPinOutput = zod.output<typeof MediaserversPlexPin>;

export const MediaserversPlexPinState = zod.object({
  state: zod
    .enum(["waiting", "expired", "signed_in", "other_account"])
    .describe(
      "other_account is a sign-in as a Plex account other than the one SlipStream is signed in to, which replacePlexAccount confirms",
    ),
});

export type MediaserversPlexPinState = zod.input<typeof MediaserversPlexPinState>;
export type MediaserversPlexPinStateOutput = zod.output<typeof MediaserversPlexPinState>;

export const MediaserversPlexServerView = zod.object({
  connections: zod.array(MediaserversPlexConnection).describe("Every connection but relays"),
  machineIdentifier: zod.string(),
  name: zod.string(),
  suggestedReaching: MediaserversNodeRef,
  suggestedRunsOn: MediaserversNodeRef.exactOptional().describe(
    "The Node whose address a local connection has",
  ),
  version: zod.string(),
});

export type MediaserversPlexServerView = zod.input<typeof MediaserversPlexServerView>;
export type MediaserversPlexServerViewOutput = zod.output<typeof MediaserversPlexServerView>;

export const MediaserversRecovered = zod.object({
  kind: MediaserversKind,
  reason: zod.enum(["not_responding", "sends_failing", "sign_in_refused", "other_server"]),
  serverId: zod.uuid(),
});

export type MediaserversRecovered = zod.input<typeof MediaserversRecovered>;
export type MediaserversRecoveredOutput = zod.output<typeof MediaserversRecovered>;

export const MediaserversRouteTest = zod.object({
  ok: zod.boolean(),
  words: zod.string().describe("What the test found, such as Den connected to Living room Plex."),
});

export type MediaserversRouteTest = zod.input<typeof MediaserversRouteTest>;
export type MediaserversRouteTestOutput = zod.output<typeof MediaserversRouteTest>;

export const MediaserversServerUser = zod.object({
  id: zod.string().describe("The server's user id"),
  name: zod.string(),
});

export type MediaserversServerUser = zod.input<typeof MediaserversServerUser>;
export type MediaserversServerUserOutput = zod.output<typeof MediaserversServerUser>;

export const MediaserversState = zod.object({
  level: zod.enum(["ok", "warn", "fail"]),
  words: zod
    .string()
    .describe(
      "The line a person reads, such as Living room Plex hasn't responded to Den since 14:02.",
    ),
});

export type MediaserversState = zod.input<typeof MediaserversState>;
export type MediaserversStateOutput = zod.output<typeof MediaserversState>;

export const MediaserversUnhealthy = zod.object({
  reason: zod.enum(["not_responding", "sends_failing", "sign_in_refused", "other_server"]),
  since: zod.iso.datetime({ offset: true }),
});

export type MediaserversUnhealthy = zod.input<typeof MediaserversUnhealthy>;
export type MediaserversUnhealthyOutput = zod.output<typeof MediaserversUnhealthy>;

export const mediaserversServerViewMappingsNeededMin = 0;

export const mediaserversServerViewMemberCountMin = 0;

export const MediaserversServerView = zod.object({
  address: zod
    .string()
    .describe("The address the Connect from Node uses, such as http://localhost:8096"),
  browserAddress: zod
    .string()
    .exactOptional()
    .describe(
      "The address the Open in button opens, for Jellyfin and Emby; absent when there is no Open in button",
    ),
  checkedAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When both routes were last tested"),
  contact: zod
    .enum(["unknown", "responding", "not_responding", "sign_in_refused", "other_server"])
    .describe(
      "As the Connect from Node last reported it; unknown until it reports and while it is offline",
    ),
  contactSince: zod.iso.datetime({ offset: true }).exactOptional(),
  fallback: zod
    .enum(["available", "none", "untested"])
    .describe(
      "Whether the Controller can connect to the server itself, which it does while the Connect from Node is offline",
    ),
  fallbackAddress: zod
    .string()
    .exactOptional()
    .describe(
      "The address the Controller uses while the Connect from Node is offline; absent when it uses address",
    ),
  id: zod.uuid(),
  identity: zod.string().describe("Plex's machineIdentifier, or the Jellyfin or Emby server Id"),
  kind: MediaserversKind,
  lastContactAt: zod.iso.datetime({ offset: true }).exactOptional(),
  lastSendAt: zod.iso.datetime({ offset: true }).exactOptional(),
  mappingsNeeded: zod
    .int()
    .min(mediaserversServerViewMappingsNeededMin)
    .describe("Roots with shown true and no confirmed Path mapping"),
  memberAddress: zod
    .string()
    .exactOptional()
    .describe(
      "Jellyfin and Emby: the address How to watch gives Members; absent when the Admin set none",
    ),
  memberCount: zod
    .int()
    .min(mediaserversServerViewMemberCountMin)
    .describe("How many Members can watch on the server"),
  memberLibraries: zod
    .array(MediaserversLibraryChoice)
    .describe("The Libraries for Members: what a Member's access covers"),
  membersSee: zod
    .boolean()
    .describe("Show to Members: whether Members may be offered access to the server"),
  name: zod.string(),
  pausesConversions: zod
    .boolean()
    .describe("Whether Conversions on the Node it runs on pause while it transcodes video"),
  plexPass: zod
    .boolean()
    .exactOptional()
    .describe("Plex only: whether the signed-in account has Plex Pass"),
  reachingNode: MediaserversNodeRef.describe("The Node that sends changes and watches sessions"),
  runsOnNode: MediaserversNodeRef.exactOptional().describe(
    "The Node the server runs on; absent when it runs on no Node",
  ),
  sends: zod.enum(["ok", "failing"]),
  state: MediaserversState,
  unhealthy: MediaserversUnhealthy.exactOptional().describe("Set while the server is unhealthy"),
  version: zod.string().describe("As the server last reported it"),
});

export type MediaserversServerView = zod.input<typeof MediaserversServerView>;
export type MediaserversServerViewOutput = zod.output<typeof MediaserversServerView>;

export const MediaserversSessionView = zod.object({
  audio: zod.enum(["direct", "transcode", "none"]),
  decision: zod.enum(["direct_play", "direct_stream", "transcode"]),
  hardware: zod.boolean().describe("The server reports hardware transcoding"),
  path: zod.string().describe("The file as the server names it"),
  playId: zod.uuid(),
  player: zod.string(),
  product: zod.string(),
  reasons: zod
    .array(zod.string())
    .describe("Transcode reasons as the server gave them; Plex gives none"),
  startedAt: zod.iso.datetime({ offset: true }),
  subtitles: zod.enum(["none", "direct", "burned"]),
  user: zod.string(),
  video: zod.enum(["direct", "transcode", "none"]),
  work: MediaserversPlayWorkView.exactOptional().describe(
    "The library file that plays; absent when no mapping leads to one",
  ),
});

export type MediaserversSessionView = zod.input<typeof MediaserversSessionView>;
export type MediaserversSessionViewOutput = zod.output<typeof MediaserversSessionView>;

export const MediaserversSessions = zod.object({
  reachable: zod
    .boolean()
    .describe("false while the Connect from Node is offline, when sessions is empty"),
  sessions: zod.array(MediaserversSessionView),
});

export type MediaserversSessions = zod.input<typeof MediaserversSessions>;
export type MediaserversSessionsOutput = zod.output<typeof MediaserversSessions>;

export const MediaserversSessionsChanged = zod.object({
  serverIds: zod.array(zod.uuid()),
});

export type MediaserversSessionsChanged = zod.input<typeof MediaserversSessionsChanged>;
export type MediaserversSessionsChangedOutput = zod.output<typeof MediaserversSessionsChanged>;

export const MediaserversSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "Wait before sending, Check sessions every, Mark unhealthy after, Keep play history for, and the Plex sign-in's renewal schedule and margin",
    ),
});

export type MediaserversSettings = zod.input<typeof MediaserversSettings>;
export type MediaserversSettingsOutput = zod.output<typeof MediaserversSettings>;

export const mediaserversSignInBodyAddressMax = 2048;

export const mediaserversSignInBodyPasswordMax = 1024;

export const mediaserversSignInBodyUserMax = 256;

export const MediaserversSignInBody = zod.object({
  address: zod.string().min(1).max(mediaserversSignInBodyAddressMax),
  kind: zod.string().min(1),
  nodeId: zod
    .uuid()
    .describe(
      "The Connect from Node the draft names. The Controller signs in when it reaches the server, else this Node does",
    ),
  password: zod
    .string()
    .max(mediaserversSignInBodyPasswordMax)
    .describe("Write-only. Used for this one sign-in and never stored"),
  user: zod
    .string()
    .min(1)
    .max(mediaserversSignInBodyUserMax)
    .describe("An administrator of the server"),
});

export type MediaserversSignInBody = zod.input<typeof MediaserversSignInBody>;
export type MediaserversSignInBodyOutput = zod.output<typeof MediaserversSignInBody>;

export const MediaserversSignedIn = zod.object({
  apiKey: zod
    .string()
    .describe("The key named SlipStream the sign-in created; send it as the Draft's apiKey"),
  deviceId: zod.string().describe("The DeviceId the sign-in used; send it as the Draft's deviceId"),
});

export type MediaserversSignedIn = zod.input<typeof MediaserversSignedIn>;
export type MediaserversSignedInOutput = zod.output<typeof MediaserversSignedIn>;

export const MediaserversTested = zod.object({
  controller: MediaserversRouteTest.describe("From the Controller at the fallback address"),
  fallback: zod.enum(["available", "none", "untested"]),
  reaching: MediaserversRouteTest.describe("From the Connect from Node at address"),
});

export type MediaserversTested = zod.input<typeof MediaserversTested>;
export type MediaserversTestedOutput = zod.output<typeof MediaserversTested>;

export const MediaserversWentUnhealthy = zod.object({
  kind: MediaserversKind,
  reason: zod.enum(["not_responding", "sends_failing", "sign_in_refused", "other_server"]),
  serverId: zod.uuid(),
});

export type MediaserversWentUnhealthy = zod.input<typeof MediaserversWentUnhealthy>;
export type MediaserversWentUnhealthyOutput = zod.output<typeof MediaserversWentUnhealthy>;

export const requestsLimitInputContentTypeMax = 64;

export const RequestsLimitInput = zod.object({
  contentType: zod.string().max(requestsLimitInputContentTypeMax),
  weekly: zod
    .int()
    .nullable()
    .describe("Requests a week approved automatically, 0 to 100; null for No limit"),
});

export type RequestsLimitInput = zod.input<typeof RequestsLimitInput>;
export type RequestsLimitInputOutput = zod.output<typeof RequestsLimitInput>;

export const memberRequestsInputBodyLimitsMax = 100;

export const MemberRequestsInputBody = zod.object({
  autoApprove: zod.boolean(),
  limits: zod
    .array(RequestsLimitInput)
    .max(memberRequestsInputBodyLimitsMax)
    .nullish()
    .describe("A Content Type left out uses the default"),
});

export type MemberRequestsInputBody = zod.input<typeof MemberRequestsInputBody>;
export type MemberRequestsInputBodyOutput = zod.output<typeof MemberRequestsInputBody>;

export const MergeTrackerInputBody = zod.object({
  into: zod.uuid().describe("The Tracker it merges into, which is kept"),
});

export type MergeTrackerInputBody = zod.input<typeof MergeTrackerInputBody>;
export type MergeTrackerInputBodyOutput = zod.output<typeof MergeTrackerInputBody>;

export const MetadataAttribution = zod.object({
  logo: zod
    .union([zod.literal("tmdb"), zod.literal(null)])
    .nullable()
    .describe(
      "The logo the web app bundles to show beside it; null when it bundles none, so the text shows alone",
    ),
  text: zod.string().describe("The sentence to show, word for word"),
});

export type MetadataAttribution = zod.input<typeof MetadataAttribution>;
export type MetadataAttributionOutput = zod.output<typeof MetadataAttribution>;

export const MetadataChanged = zod.object({
  provider: zod.string().describe("The provider whose status changed"),
});

export type MetadataChanged = zod.input<typeof MetadataChanged>;
export type MetadataChangedOutput = zod.output<typeof MetadataChanged>;

export const MetadataLastError = zod.object({
  at: zod.iso.datetime({ offset: true }),
  words: zod.string().describe("The last error in plain words, starting with the provider's name"),
});

export type MetadataLastError = zod.input<typeof MetadataLastError>;
export type MetadataLastErrorOutput = zod.output<typeof MetadataLastError>;

export const MetadataReach = zod.object({
  at: zod.iso.datetime({ offset: true }),
  nodeId: zod.uuid(),
  reached: zod.boolean().describe("Whether the Node reached the provider on its latest call"),
});

export type MetadataReach = zod.input<typeof MetadataReach>;
export type MetadataReachOutput = zod.output<typeof MetadataReach>;

export const MetadataDetails = zod.object({
  lastError: zod.union([MetadataLastError, zod.null()]),
  lastSuccess: zod.iso.datetime({ offset: true }).nullable(),
  nodes: zod
    .array(MetadataReach)
    .describe(
      "Each Node that called the provider since the Controller started or the key changed, by id",
    ),
});

export type MetadataDetails = zod.input<typeof MetadataDetails>;
export type MetadataDetailsOutput = zod.output<typeof MetadataDetails>;

export const metadataNewKeyKeyMax = 256;

export const metadataNewKeyPinMax = 256;

export const MetadataNewKey = zod.object({
  key: zod.string().min(1).max(metadataNewKeyKeyMax),
  pin: zod
    .string()
    .max(metadataNewKeyPinMax)
    .exactOptional()
    .describe(
      "A subscriber PIN to send beside the key, for a provider that takes one; left out, none",
    ),
});

export type MetadataNewKey = zod.input<typeof MetadataNewKey>;
export type MetadataNewKeyOutput = zod.output<typeof MetadataNewKey>;

export const MetadataProvider = zod.object({
  attribution: zod
    .union([MetadataAttribution, zod.null()])
    .describe(
      "What the provider's terms require SlipStream to show; null when they require nothing",
    ),
  details: MetadataDetails,
  id: zod.string().describe("The provider, such as tmdb"),
  key: zod
    .enum(["none", "bundled", "yours"])
    .describe(
      "Which key SlipStream sends: none (this build has none), the bundled key or the Admin's own key",
    ),
  keyPage: zod.url().describe("Where an Admin gets a key, opened in the browser"),
  keySetAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the Admin set the key in use; null unless it is theirs"),
  label: zod.string(),
  pinSet: zod.boolean().describe("The Admin's key in use carries a PIN"),
  state: zod
    .enum(["unused", "working", "key_refused", "rate_limited", "out_of_allowance", "unreachable"])
    .describe("The provider's state from its latest call or test; unused until the first one"),
  summary: zod
    .string()
    .describe(
      "How the provider stands and what to do, in plain words: the sentence a page leads with, the rest under Details",
    ),
  takesPin: zod.boolean().describe("Set key offers a subscriber PIN beside the key"),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When a provider that is rate limiting SlipStream, or whose daily request limit is used up, accepts requests again",
    ),
});

export type MetadataProvider = zod.input<typeof MetadataProvider>;
export type MetadataProviderOutput = zod.output<typeof MetadataProvider>;

export const MetadataProviderList = zod.object({
  providers: zod.array(MetadataProvider).describe("In display order"),
});

export type MetadataProviderList = zod.input<typeof MetadataProviderList>;
export type MetadataProviderListOutput = zod.output<typeof MetadataProviderList>;

export const MetadataRefreshAllRun = zod.object({
  lastRunAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the latest Refresh all of the type ran; null until one has"),
  running: zod
    .boolean()
    .describe("Whether a run that refreshes every Work of the type is in progress"),
});

export type MetadataRefreshAllRun = zod.input<typeof MetadataRefreshAllRun>;
export type MetadataRefreshAllRunOutput = zod.output<typeof MetadataRefreshAllRun>;

export const MetadataRefreshStarted = zod.object({
  runId: zod
    .int()
    .nullable()
    .describe(
      "The Metadata refresh run that refreshes every Work of the type; null while a run is already in progress, and the next run refreshes them",
    ),
});

export type MetadataRefreshStarted = zod.input<typeof MetadataRefreshStarted>;
export type MetadataRefreshStartedOutput = zod.output<typeof MetadataRefreshStarted>;

export const MetadataSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe("Language and region first, then the cache, OMDb's ratings and the artwork store"),
});

export type MetadataSettings = zod.input<typeof MetadataSettings>;
export type MetadataSettingsOutput = zod.output<typeof MetadataSettings>;

export const MetadataSettingsChange = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe(
      "Each setting's new value by key, all or none; null resets one to its default. A new language or region makes every Work due at the next Metadata refresh.",
    ),
});

export type MetadataSettingsChange = zod.input<typeof MetadataSettingsChange>;
export type MetadataSettingsChangeOutput = zod.output<typeof MetadataSettingsChange>;

export const MoveFilesInputBody = zod.object({
  importIds: zod.array(zod.uuid()).min(1),
  on: zod.boolean(),
});

export type MoveFilesInputBody = zod.input<typeof MoveFilesInputBody>;
export type MoveFilesInputBodyOutput = zod.output<typeof MoveFilesInputBody>;

export const MoveInputBody = zod.object({
  after: zod
    .string()
    .nullable()
    .describe("The Conversion it goes right after, in its lane; null for the head of Moved up"),
});

export type MoveInputBody = zod.input<typeof MoveInputBody>;
export type MoveInputBodyOutput = zod.output<typeof MoveInputBody>;

export const movesBatchRowTotalMin = 0;

export const MovesBatchRow = zod.object({
  canCancel: zod.boolean().describe("A unit hasn't switched yet"),
  canMoveBack: zod
    .boolean()
    .describe("The batch finished, and a unit it moved hasn't moved again since"),
  canRetry: zod.boolean().describe("A unit failed"),
  canceledAt: zod.iso.datetime({ offset: true }).exactOptional(),
  counts: zod.record(zod.string(), zod.int()).describe("Units per phase"),
  createdAt: zod.iso.datetime({ offset: true }),
  finishedAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When its last unit ended; absent while one runs"),
  id: zod.uuid(),
  origin: zod.enum(["work", "bulk", "root", "drain", "client", "torrent"]),
  total: zod.int().min(movesBatchRowTotalMin),
  words: zod.string().describe("The batch in a sentence, such as 12 of 43 movies switched"),
});

export type MovesBatchRow = zod.input<typeof MovesBatchRow>;
export type MovesBatchRowOutput = zod.output<typeof MovesBatchRow>;

export const MovesBatchList = zod.object({
  batches: zod.array(MovesBatchRow).describe("Open ones first, then newest first"),
  next: zod.string().exactOptional().describe("The after of the next page; absent on the last"),
});

export type MovesBatchList = zod.input<typeof MovesBatchList>;
export type MovesBatchListOutput = zod.output<typeof MovesBatchList>;

export const MovesFailure = zod.object({
  code: zod.enum([
    "source_gone",
    "source_failed",
    "damaged",
    "source_written_off",
    "destination_gone",
    "destination_check_failed",
    "switch_refused",
    "destination_unreachable",
  ]),
  words: zod.string(),
});

export type MovesFailure = zod.input<typeof MovesFailure>;
export type MovesFailureOutput = zod.output<typeof MovesFailure>;

export const MovesPlace = zod.object({
  client: zod
    .string()
    .exactOptional()
    .describe("A torrent's Download Client, such as qBittorrent or the built-in client"),
  nodeId: zod.uuid(),
  nodeName: zod.string(),
  root: zod
    .string()
    .describe("The library root in words, such as Movies library root on den; empty for a torrent"),
  rootId: zod.uuid(),
});

export type MovesPlace = zod.input<typeof MovesPlace>;
export type MovesPlaceOutput = zod.output<typeof MovesPlace>;

export const movesMoveUnitBytesMin = 0;

export const MovesMoveUnit = zod.object({
  batchId: zod.uuid(),
  bytes: zod.int().min(movesMoveUnitBytesMin),
  contentType: zod.string(),
  failure: zod.union([MovesFailure, zod.null()]).describe("Why it failed; null unless it failed"),
  from: MovesPlace,
  id: zod.uuid(),
  kind: zod.enum(["work", "torrent"]),
  name: zod.string(),
  notes: zod.array(zod.string()).describe("What it recorded for the Admin, as sentences"),
  phase: zod.enum([
    "queued",
    "transfer",
    "place",
    "switch",
    "cleanup",
    "done",
    "failed",
    "canceled",
  ]),
  switchNow: zod.boolean().describe("Whether Switch now can end its wait"),
  to: MovesPlace,
  torrentId: zod.uuid().exactOptional().describe("A torrent unit's"),
  undone: zod.boolean().describe("A failed or canceled Move removed what it placed"),
  waiting: zod
    .enum([
      "pair_busy",
      "low_priority",
      "node_offline",
      "no_route",
      "space",
      "renames",
      "downloading",
      "importing",
      "open_files",
      "playing",
      "media_servers",
      "guard",
      "linked_torrent",
      "reconciling",
    ])
    .exactOptional()
    .describe("What it waits for; absent while it waits for nothing"),
  waitingSince: zod.iso.datetime({ offset: true }).exactOptional(),
  words: zod.string().describe("What it does now, such as Copying to den"),
  workId: zod.uuid().describe("A Work unit's; the zero id for a torrent"),
});

export type MovesMoveUnit = zod.input<typeof MovesMoveUnit>;
export type MovesMoveUnitOutput = zod.output<typeof MovesMoveUnit>;

export const MovesBatchPage = zod.object({
  batch: MovesBatchRow,
  next: zod.int().exactOptional().describe("The after of the next page; absent on the last"),
  units: zod.array(MovesMoveUnit).describe("In the batch's order"),
});

export type MovesBatchPage = zod.input<typeof MovesBatchPage>;
export type MovesBatchPageOutput = zod.output<typeof MovesBatchPage>;

export const movesCanceledMovesCanceledMin = 0;

export const movesCanceledMovesSwitchedMin = 0;

export const MovesCanceledMoves = zod.object({
  canceled: zod
    .int()
    .min(movesCanceledMovesCanceledMin)
    .describe("Units canceled before their switch"),
  switched: zod
    .int()
    .min(movesCanceledMovesSwitchedMin)
    .describe("Units that had already switched, which stay"),
  words: zod
    .string()
    .describe("The toast, such as Canceled 31 Moves. 12 movies already switched stay on den."),
});

export type MovesCanceledMoves = zod.input<typeof MovesCanceledMoves>;
export type MovesCanceledMovesOutput = zod.output<typeof MovesCanceledMoves>;

export const MovesChanged = zod.object({
  batchIds: zod.array(zod.uuid()),
  unitIds: zod.array(zod.uuid()),
  workIds: zod.array(zod.uuid()),
});

export type MovesChanged = zod.input<typeof MovesChanged>;
export type MovesChangedOutput = zod.output<typeof MovesChanged>;

export const MovesSide = zod.object({
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("An external Download Client; absent for the Node's built-in client"),
  nodeId: zod.uuid(),
});

export type MovesSide = zod.input<typeof MovesSide>;
export type MovesSideOutput = zod.output<typeof MovesSide>;

export const MovesClientTo = zod.object({
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("The external Download Client; absent for the Node's built-in client"),
  nodeId: zod.uuid().describe("The Node of the Download Client whose every torrent moves"),
  to: MovesSide.describe("The Download Client they move to"),
});

export type MovesClientTo = zod.input<typeof MovesClientTo>;
export type MovesClientToOutput = zod.output<typeof MovesClientTo>;

export const MovesDropped = zod.object({
  name: zod.string(),
  torrentId: zod.uuid().exactOptional(),
  words: zod.string().describe("Why it stays"),
  workId: zod.uuid().describe("A Work unit's; the zero id for a torrent"),
});

export type MovesDropped = zod.input<typeof MovesDropped>;
export type MovesDroppedOutput = zod.output<typeof MovesDropped>;

export const MovesMoveOptions = zod.object({
  deleteEmptiedRoots: zod
    .boolean()
    .exactOptional()
    .describe("Delete each root the Move empties, once every unit ends"),
  includeLinkedTorrents: zod
    .boolean()
    .exactOptional()
    .describe("Also move the seeding torrent a Work's files are linked to"),
  repointRouting: zod
    .boolean()
    .exactOptional()
    .describe("Have each Tracker's new Grabs go to the client its torrents move to"),
});

export type MovesMoveOptions = zod.input<typeof MovesMoveOptions>;
export type MovesMoveOptionsOutput = zod.output<typeof MovesMoveOptions>;

export const MovesRootTo = zod.object({
  rootId: zod.uuid().describe("The library root whose every Work moves"),
  to: zod.uuid().describe("The library root they move to"),
});

export type MovesRootTo = zod.input<typeof MovesRootTo>;
export type MovesRootToOutput = zod.output<typeof MovesRootTo>;

export const MovesTorrentTo = zod.object({
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("The external Download Client it moves to; absent for the Node's built-in client"),
  nodeId: zod.uuid().describe("The Node of the Download Client it moves to"),
  torrentId: zod.uuid(),
});

export type MovesTorrentTo = zod.input<typeof MovesTorrentTo>;
export type MovesTorrentToOutput = zod.output<typeof MovesTorrentTo>;

export const MovesWorkTo = zod.object({
  rootId: zod.uuid().describe("The library root it moves to"),
  workId: zod.uuid(),
});

export type MovesWorkTo = zod.input<typeof MovesWorkTo>;
export type MovesWorkToOutput = zod.output<typeof MovesWorkTo>;

export const movesMoveAskClientsMax = 100;

export const movesMoveAskRootsMax = 100;

export const movesMoveAskTorrentsMax = 10000;

export const movesMoveAskWorksMax = 10000;

export const MovesMoveAsk = zod.object({
  clients: zod.array(MovesClientTo).max(movesMoveAskClientsMax).nullish(),
  options: MovesMoveOptions.exactOptional(),
  origin: zod
    .enum(["work", "bulk", "root", "drain", "client", "torrent"])
    .describe(
      "Where the Admin starts it: a Work's page, the Library's bulk bar, a root's row, a Node's drain, a Download Client, or the Torrent table",
    ),
  roots: zod.array(MovesRootTo).max(movesMoveAskRootsMax).nullish(),
  torrents: zod.array(MovesTorrentTo).max(movesMoveAskTorrentsMax).nullish(),
  works: zod
    .array(MovesWorkTo)
    .max(movesMoveAskWorksMax)
    .describe("At least one Work, root, torrent or client"),
});

export type MovesMoveAsk = zod.input<typeof MovesMoveAsk>;
export type MovesMoveAskOutput = zod.output<typeof MovesMoveAsk>;

export const MovesReason = zod.object({
  check: zod.enum([
    "space",
    "names",
    "folder",
    "destination",
    "media_servers",
    "waits",
    "moving",
    "probe",
    "torrent",
    "hit_and_run",
    "route",
  ]),
  code: zod.string().describe("Stable per reason, such as space_error or mapping_missing"),
  color: zod.enum(["amber", "red"]),
  words: zod.string(),
});

export type MovesReason = zod.input<typeof MovesReason>;
export type MovesReasonOutput = zod.output<typeof MovesReason>;

export const movesPreviewUnitBytesMin = 0;

export const MovesPreviewUnit = zod.object({
  bytes: zod
    .int()
    .min(movesPreviewUnitBytesMin)
    .describe("Bytes that copy; a hard link or a clone copies none"),
  from: MovesPlace,
  key: zod
    .string()
    .describe("Stable per unit inside the preview, such as work:<id> or torrent:<id>"),
  kind: zod.enum(["work", "torrent"]),
  name: zod.string(),
  reasons: zod.array(MovesReason).describe("Each check worse than green"),
  to: MovesPlace,
  torrentId: zod.uuid().exactOptional().describe("A torrent unit's"),
  verdict: zod
    .enum(["green", "amber", "red"])
    .describe("green moves, amber moves with a note, red stays"),
  workId: zod.uuid().describe("A Work unit's; the zero id for a torrent"),
});

export type MovesPreviewUnit = zod.input<typeof MovesPreviewUnit>;
export type MovesPreviewUnitOutput = zod.output<typeof MovesPreviewUnit>;

export const movesMovePreviewHomedMin = 0;

export const movesMovePreviewMovableMin = 0;

export const movesMovePreviewTotalMin = 0;

export const MovesMovePreview = zod.object({
  button: zod.string().describe("The Start button's label, such as Move 41 of 43"),
  expiresAt: zod.iso.datetime({ offset: true }),
  homed: zod
    .int()
    .min(movesMovePreviewHomedMin)
    .describe("Works without files the Start homes in their new root"),
  movable: zod
    .int()
    .min(movesMovePreviewMovableMin)
    .describe("The units that aren't red, which a Start confirms"),
  recommendation: zod
    .string()
    .describe(
      "The preview in a sentence, such as Move 41 of 43 movies to den. 2 can't move: The Office and Heat.",
    ),
  token: zod.string().describe("Names the preview for its Start"),
  total: zod.int().min(movesMovePreviewTotalMin),
  units: zod.array(MovesPreviewUnit),
});

export type MovesMovePreview = zod.input<typeof MovesMovePreview>;
export type MovesMovePreviewOutput = zod.output<typeof MovesMovePreview>;

export const MovesMoveSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "When a waiting switch shows in Needs you, then how long the old files wait for Plex",
    ),
});

export type MovesMoveSettings = zod.input<typeof MovesMoveSettings>;
export type MovesMoveSettingsOutput = zod.output<typeof MovesMoveSettings>;

export const MovesMoveSettingsValues = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type MovesMoveSettingsValues = zod.input<typeof MovesMoveSettingsValues>;
export type MovesMoveSettingsValuesOutput = zod.output<typeof MovesMoveSettingsValues>;

export const MovesStartAsk = zod.object({
  token: zod.string().min(1),
});

export type MovesStartAsk = zod.input<typeof MovesStartAsk>;
export type MovesStartAskOutput = zod.output<typeof MovesStartAsk>;

export const movesStartedMovesStartedMin = 0;

export const MovesStartedMoves = zod.object({
  batchId: zod.uuid(),
  dropped: zod
    .array(MovesDropped)
    .describe("The preview's units that can't move now; empty for a Start sent again"),
  started: zod.int().min(movesStartedMovesStartedMin).describe("The units the batch moves"),
});

export type MovesStartedMoves = zod.input<typeof MovesStartedMoves>;
export type MovesStartedMovesOutput = zod.output<typeof MovesStartedMoves>;

export const movingOutputBodyFilesMin = 0;

export const MovingOutputBody = zod.object({
  files: zod.int().min(movingOutputBodyFilesMin),
});

export type MovingOutputBody = zod.input<typeof MovingOutputBody>;
export type MovingOutputBodyOutput = zod.output<typeof MovingOutputBody>;

export const nameInputBodyNameMax = 253;

export const NameInputBody = zod.object({
  name: zod
    .string()
    .max(nameInputBodyNameMax)
    .describe("A domain name, such as slipstream.example.com"),
});

export type NameInputBody = zod.input<typeof NameInputBody>;
export type NameInputBodyOutput = zod.output<typeof NameInputBody>;

export const namingChangedContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const NamingChanged = zod.object({
  contentType: zod.string().regex(namingChangedContentTypeRegExp),
});

export type NamingChanged = zod.input<typeof NamingChanged>;
export type NamingChangedOutput = zod.output<typeof NamingChanged>;

export const NamingSamplePath = zod.object({
  label: zod.string().describe("The sample, and for a file template the file it names"),
  path: zod.string().describe('The path in the root, with "/" between folders'),
});

export type NamingSamplePath = zod.input<typeof NamingSamplePath>;
export type NamingSamplePathOutput = zod.output<typeof NamingSamplePath>;

export const NamingFieldPreview = zod.object({
  key: zod.string(),
  problems: zod
    .array(zod.string())
    .describe("The setting's problems, each a sentence; empty when it has none"),
  samples: zod
    .array(NamingSamplePath)
    .describe(
      "The full paths a folder or file template names for the type's samples, with renaming on; empty for any other setting and for a template that doesn't parse",
    ),
});

export type NamingFieldPreview = zod.input<typeof NamingFieldPreview>;
export type NamingFieldPreviewOutput = zod.output<typeof NamingFieldPreview>;

export const NamingToken = zod.object({
  about: zod.string().describe("What the token prints, as a sentence"),
  aliases: zod.array(zod.string()).describe("Other names that match the same token"),
  example: zod.string().describe("A value the token prints"),
  group: zod
    .enum(["work", "level", "item", "target", "release", "media"])
    .describe("The token builder's heading"),
  kind: zod.enum(["title", "year", "number", "date", "text", "id", "list"]),
  modifier: zod
    .union([
      zod.literal("pad"),
      zod.literal("cut"),
      zod.literal("languages"),
      zod.literal("formats"),
      zod.literal("format"),
      zod.literal(null),
    ])
    .nullable()
    .describe("What it takes after a colon; null when it takes nothing"),
  name: zod.string(),
  scope: zod.enum(["work", "level", "item", "file"]).describe("The tier the value comes from"),
  tags: zod
    .array(zod.string())
    .describe("The words of the tags that may wrap it, as in {imdb-{ImdbId}}"),
});

export type NamingToken = zod.input<typeof NamingToken>;
export type NamingTokenOutput = zod.output<typeof NamingToken>;

export const NamingFieldTokens = zod.object({
  key: zod.string().describe("The template setting's key"),
  tokens: zod
    .array(NamingToken)
    .describe("Every token the template may name, the Content Type's own first"),
});

export type NamingFieldTokens = zod.input<typeof NamingFieldTokens>;
export type NamingFieldTokensOutput = zod.output<typeof NamingFieldTokens>;

export const NamingProblem = zod.object({
  key: zod.string().describe("The setting key, such as <type>.naming.file.standard"),
  sentence: zod.string().describe("What is wrong, then what passes"),
});

export type NamingProblem = zod.input<typeof NamingProblem>;
export type NamingProblemOutput = zod.output<typeof NamingProblem>;

export const namingTypeNamingContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const NamingTypeNaming = zod.object({
  contentType: zod.string().regex(namingTypeNamingContentTypeRegExp),
  problems: zod
    .array(NamingProblem)
    .describe(
      "The problems in the stored settings once renaming is on; empty when every file of a Work shows as one item on Plex, Jellyfin and Emby",
    ),
  settings: zod
    .array(SettingField)
    .describe(
      "The rename switch, the folder templates outermost first, the file templates, the colon mode and its text, and the multi-episode style when the type's file templates number its Items",
    ),
});

export type NamingTypeNaming = zod.input<typeof NamingTypeNaming>;
export type NamingTypeNamingOutput = zod.output<typeof NamingTypeNaming>;

export const NamingNamingList = zod.object({
  contentTypes: zod.array(NamingTypeNaming).describe("In id order"),
});

export type NamingNamingList = zod.input<typeof NamingNamingList>;
export type NamingNamingListOutput = zod.output<typeof NamingNamingList>;

export const NamingUnplaced = zod.object({
  code: zod
    .enum(["no_number", "no_such_item", "no_rule"])
    .describe("Why the Content Type can't tell which Item the name holds"),
  names: zod
    .string()
    .exactOptional()
    .describe("For no_such_item: the Item the name names, such as S03E14"),
});

export type NamingUnplaced = zod.input<typeof NamingUnplaced>;
export type NamingUnplacedOutput = zod.output<typeof NamingUnplaced>;

export const NamingTestedName = zod.object({
  detail: zod
    .string()
    .exactOptional()
    .describe("Why it would go nowhere, then what to do, for any other reason"),
  name: zod.string(),
  path: zod
    .string()
    .describe(
      "Where a file of that name would go if a library scan found it now, relative to the root; empty when it would go nowhere",
    ),
  unplaced: NamingUnplaced.exactOptional().describe(
    "Why it would go nowhere, when no Item of the Work holds the name",
  ),
});

export type NamingTestedName = zod.input<typeof NamingTestedName>;
export type NamingTestedNameOutput = zod.output<typeof NamingTestedName>;

export const NamingWorkFile = zod.object({
  detail: zod.string().exactOptional().describe("Why its name doesn't fit, then what to do"),
  from: zod.string().describe("Where the file is now, relative to its root"),
  to: zod.string().describe("Where the draft puts it; empty when its name doesn't fit"),
});

export type NamingWorkFile = zod.input<typeof NamingWorkFile>;
export type NamingWorkFileOutput = zod.output<typeof NamingWorkFile>;

export const NamingPreview = zod.object({
  fields: zod.array(NamingFieldPreview).describe("Every setting, in the settings' order"),
  tested: zod
    .array(NamingTestedName)
    .describe("Each of names, in order; empty while a setting has a problem"),
  work: zod
    .array(NamingWorkFile)
    .describe(
      "Each live file of workId's Work, in the order it was added; empty without workId and while a setting has a problem",
    ),
});

export type NamingPreview = zod.input<typeof NamingPreview>;
export type NamingPreviewOutput = zod.output<typeof NamingPreview>;

export const NamingTestName = zod.object({
  name: zod.string().min(1).describe("A file name, or a path inside the Work's folder"),
  workId: zod
    .uuid()
    .describe("The Work the name matches, as POST /releases/parse with kind file reads it"),
});

export type NamingTestName = zod.input<typeof NamingTestName>;
export type NamingTestNameOutput = zod.output<typeof NamingTestName>;

export const namingPreviewInputBodyNamesMax = 100;

export const NamingPreviewInputBody = zod.object({
  draft: zod
    .record(zod.string(), zod.unknown())
    .describe(
      "Values over the stored settings by key, as a save would send them; null reads a setting's default",
    ),
  names: zod
    .array(NamingTestName)
    .max(namingPreviewInputBodyNamesMax)
    .nullish()
    .describe("File names to name under the draft, each in the Work it matches"),
  workId: zod
    .uuid()
    .exactOptional()
    .describe(
      "A Work whose files to name under the draft. A Work of another Content Type is named under its own stored settings.",
    ),
});

export type NamingPreviewInputBody = zod.input<typeof NamingPreviewInputBody>;
export type NamingPreviewInputBodyOutput = zod.output<typeof NamingPreviewInputBody>;

export const NamingTokenList = zod.object({
  fields: zod.array(NamingFieldTokens).describe("Each template setting, in the settings' order"),
});

export type NamingTokenList = zod.input<typeof NamingTokenList>;
export type NamingTokenListOutput = zod.output<typeof NamingTokenList>;

export const newPINInputBodyPinRegExp = new RegExp("^[0-9]{4}$");

export const NewPINInputBody = zod.object({
  pin: zod.string().regex(newPINInputBodyPinRegExp),
});

export type NewPINInputBody = zod.input<typeof NewPINInputBody>;
export type NewPINInputBodyOutput = zod.output<typeof NewPINInputBody>;

export const newSignupLinkInputBodyEmailMax = 254;

export const newSignupLinkInputBodyMediaServersMax = 100;

export const NewSignupLinkInputBody = zod.object({
  email: zod.email().max(newSignupLinkInputBodyEmailMax),
  mediaServers: zod
    .array(IdentityServerGrant)
    .max(newSignupLinkInputBodyMediaServersMax)
    .nullish()
    .describe("The Media Servers to offer the new Member, each shown to Members"),
  requests: IdentityRequestGrant.exactOptional().describe(
    "The Member's request settings; absent uses the defaults",
  ),
});

export type NewSignupLinkInputBody = zod.input<typeof NewSignupLinkInputBody>;
export type NewSignupLinkInputBodyOutput = zod.output<typeof NewSignupLinkInputBody>;

export const NodesAssignment = zod.object({
  nodeId: zod.uuid(),
  roles: zod.array(
    zod.enum([
      "searching",
      "downloading",
      "storage",
      "converting",
      "subtitles",
      "metadata",
      "media-server-link",
      "notifying",
      "relaying",
      "serving",
    ]),
  ),
});

export type NodesAssignment = zod.input<typeof NodesAssignment>;
export type NodesAssignmentOutput = zod.output<typeof NodesAssignment>;

export const NodesProbe = zod.object({
  at: zod.iso.datetime({ offset: true }),
  fit: zod.enum(["fits", "weak", "fails"]),
  probe: zod.enum(["engine-starts", "data-writable", "listener-up", "ffmpeg-runs", "public-port"]),
  reason: zod
    .enum([
      "engine_not_listening",
      "downloads_not_writable",
      "downloads_on_network_share",
      "data_not_writable",
      "http_not_listening",
      "ffmpeg_fails",
      "no_gpu",
      "ffmpeg_testing",
      "port_taken",
      "user_service",
      "docker_bridge",
    ])
    .exactOptional()
    .describe("Why it is weak or fails; absent when it fits"),
  words: zod.string().exactOptional().describe("What it found, as a sentence; absent when it fits"),
});

export type NodesProbe = zod.input<typeof NodesProbe>;
export type NodesProbeOutput = zod.output<typeof NodesProbe>;

export const nodesHeldEndlessUnitsMin = 0;

export const NodesHeld = zod.object({
  bytes: zod.int().describe("0 when sizes don't apply"),
  endlessUnits: zod
    .int()
    .min(nodesHeldEndlessUnitsMin)
    .describe(
      "How many units the Node can't finish on its own, which stay until they are removed, moved or given up",
    ),
  noun: zod.string().describe("The noun that fits units: torrent, torrents"),
  units: zod.int(),
});

export type NodesHeld = zod.input<typeof NodesHeld>;
export type NodesHeldOutput = zod.output<typeof NodesHeld>;

export const NodesRoleView = zod.object({
  held: NodesHeld.exactOptional().describe(
    "The work the Node has for the Role that can't move to another Node; absent when none",
  ),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  state: zod.enum(["holding", "away", "lapsed", "draining", "writing-off", "covering", "keeping"]),
});

export type NodesRoleView = zod.input<typeof NodesRoleView>;
export type NodesRoleViewOutput = zod.output<typeof NodesRoleView>;

export const NodesRemoval = zod.object({
  address: zod
    .string()
    .exactOptional()
    .describe("The address the app is served at through this Node"),
  redirects: zod
    .array(zod.string())
    .describe("The names of the Workers still to connect to the new Controller through this Node"),
});

export type NodesRemoval = zod.input<typeof NodesRemoval>;
export type NodesRemovalOutput = zod.output<typeof NodesRemoval>;

export const NodesBoardNode = zod.object({
  assigned: zod
    .array(
      zod.enum([
        "searching",
        "downloading",
        "storage",
        "converting",
        "subtitles",
        "metadata",
        "media-server-link",
        "notifying",
        "relaying",
        "serving",
      ]),
    )
    .describe("The Roles ticked on the Node, as a set sends them"),
  away: zod.boolean().describe("Not connected, so its checks can't run"),
  controller: zod.boolean(),
  hasLiveWorker: zod
    .boolean()
    .describe("A Worker is connected, so another Node can become the Controller"),
  id: zod.uuid(),
  name: zod.string(),
  probes: zod.array(NodesProbe).describe("The last verdict of each probe the Node ran"),
  roles: zod
    .array(NodesRoleView)
    .describe("Every Role the Node has, in the order of the Roles table"),
  suggested: zod
    .array(
      zod.enum([
        "searching",
        "downloading",
        "storage",
        "converting",
        "subtitles",
        "metadata",
        "media-server-link",
        "notifying",
        "relaying",
        "serving",
      ]),
    )
    .describe(
      "What a new Node's Roles step ticks first: each Acquire Role that has no probe or whose probe fits on the Node",
    ),
  warnings: NodesRemoval.describe("What removing the Node stops"),
});

export type NodesBoardNode = zod.input<typeof NodesBoardNode>;
export type NodesBoardNodeOutput = zod.output<typeof NodesBoardNode>;

export const NodesBuild = zod.object({
  arch: zod.string(),
  installKind: zod.string(),
  os: zod.string(),
  version: zod.string(),
});

export type NodesBuild = zod.input<typeof NodesBuild>;
export type NodesBuildOutput = zod.output<typeof NodesBuild>;

export const NodesChanged = zod.object({
  nodeId: zod.uuid(),
});

export type NodesChanged = zod.input<typeof NodesChanged>;
export type NodesChangedOutput = zod.output<typeof NodesChanged>;

export const NodesNamed = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type NodesNamed = zod.input<typeof NodesNamed>;
export type NodesNamedOutput = zod.output<typeof NodesNamed>;

export const NodesCheck = zod.object({
  node: NodesNamed,
  reason: zod.enum([
    "role_taken",
    "probe_fails",
    "probe_weak",
    "offline_unchecked",
    "reach_failed",
    "reach_warned",
    "reached",
    "nothing_to_test",
    "node_is_controller",
    "node_holds_work",
    "nothing_held",
    "keeps_role",
    "keeps_config",
    "redirects",
    "address_here",
  ]),
  role: zod
    .enum([
      "searching",
      "downloading",
      "storage",
      "converting",
      "subtitles",
      "metadata",
      "media-server-link",
      "notifying",
      "relaying",
      "serving",
    ])
    .exactOptional()
    .describe("Absent for a check on the whole Node"),
  target: zod
    .string()
    .exactOptional()
    .describe("The host and port a reach test ran against; absent for any other check"),
  verdict: zod.enum(["allow", "warn", "block"]),
  words: zod.string(),
});

export type NodesCheck = zod.input<typeof NodesCheck>;
export type NodesCheckOutput = zod.output<typeof NodesCheck>;

export const NodesDialing = zod.object({
  address: zod.string(),
  addresses: zod
    .array(zod.string())
    .describe("Where the Controller connects to the Node, in order"),
  since: zod.iso.datetime({ offset: true }),
  unreachable: zod
    .boolean()
    .describe("The Node hasn't paired within timings.nodes.dial_report of the paste"),
});

export type NodesDialing = zod.input<typeof NodesDialing>;
export type NodesDialingOutput = zod.output<typeof NodesDialing>;

export const NodesCodeState = zod.object({
  dialing: NodesDialing.exactOptional().describe(
    "The Node address the Controller connects to for an open code; absent without one",
  ),
  nodeId: zod
    .uuid()
    .exactOptional()
    .describe("The Node that paired with the code; absent unless used"),
  state: zod.enum(["open", "used", "expired"]),
});

export type NodesCodeState = zod.input<typeof NodesCodeState>;
export type NodesCodeStateOutput = zod.output<typeof NodesCodeState>;

export const NodesDialView = zod.object({
  by: zod
    .enum(["node", "controller"])
    .exactOptional()
    .describe("The side that opened the live connection; absent with none"),
  controllerDials: zod
    .array(zod.string())
    .describe(
      "The addresses the Controller connects to the Node at; empty when the Node connects to the Controller",
    ),
});

export type NodesDialView = zod.input<typeof NodesDialView>;
export type NodesDialViewOutput = zod.output<typeof NodesDialView>;

export const NodesTorrentView = zod.object({
  done: zod.int().describe("Bytes downloaded, live while an Admin listens"),
  peers: zod.int().describe("0 while its Node isn't sampled"),
  title: zod.string().describe("Its newest Grab's release, or its name once no Grab is left"),
  torrentId: zod.uuid(),
  wanted: zod.int().describe("Bytes the torrent's selected files hold"),
});

export type NodesTorrentView = zod.input<typeof NodesTorrentView>;
export type NodesTorrentViewOutput = zod.output<typeof NodesTorrentView>;

export const NodesDownloadingResource = zod.object({
  torrents: zod.array(NodesTorrentView).describe("Each Torrent the client keeps, in added order"),
});

export type NodesDownloadingResource = zod.input<typeof NodesDownloadingResource>;
export type NodesDownloadingResourceOutput = zod.output<typeof NodesDownloadingResource>;

export const NodesDrains = zod.object({
  held: NodesHeld,
  kind: zod.enum(["drains"]),
  node: NodesNamed,
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesDrains = zod.input<typeof NodesDrains>;
export type NodesDrainsOutput = zod.output<typeof NodesDrains>;

export const NodesGains = zod.object({
  kind: zod.enum(["gains"]),
  node: NodesNamed,
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesGains = zod.input<typeof NodesGains>;
export type NodesGainsOutput = zod.output<typeof NodesGains>;

export const NodesLetsGo = zod.object({
  kind: zod.enum(["lets-go"]),
  node: NodesNamed,
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesLetsGo = zod.input<typeof NodesLetsGo>;
export type NodesLetsGoOutput = zod.output<typeof NodesLetsGo>;

export const NodesHandedBack = zod.object({
  from: zod.array(NodesNamed).describe("Every Node that held the Role before"),
  kind: zod.enum(["handed-back"]),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  to: NodesNamed,
  words: zod.string(),
});

export type NodesHandedBack = zod.input<typeof NodesHandedBack>;
export type NodesHandedBackOutput = zod.output<typeof NodesHandedBack>;

export const NodesPinned = zod.object({
  kind: zod.enum(["pinned"]),
  node: NodesNamed,
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesPinned = zod.input<typeof NodesPinned>;
export type NodesPinnedOutput = zod.output<typeof NodesPinned>;

export const NodesMoves = zod.object({
  from: NodesNamed,
  held: NodesHeld,
  kind: zod.enum(["moves"]),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  to: NodesNamed,
  words: zod.string(),
});

export type NodesMoves = zod.input<typeof NodesMoves>;
export type NodesMovesOutput = zod.output<typeof NodesMoves>;

export const NodesRequeues = zod.object({
  from: NodesNamed,
  held: NodesHeld,
  kind: zod.enum(["requeues"]),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesRequeues = zod.input<typeof NodesRequeues>;
export type NodesRequeuesOutput = zod.output<typeof NodesRequeues>;

export const NodesWritesOff = zod.object({
  held: NodesHeld,
  kind: zod.enum(["writes-off"]),
  node: NodesNamed,
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  words: zod.string(),
});

export type NodesWritesOff = zod.input<typeof NodesWritesOff>;
export type NodesWritesOffOutput = zod.output<typeof NodesWritesOff>;

export const NodesLeaves = zod.object({
  kind: zod.enum(["leaves"]),
  node: NodesNamed,
  words: zod.string(),
});

export type NodesLeaves = zod.input<typeof NodesLeaves>;
export type NodesLeavesOutput = zod.output<typeof NodesLeaves>;

export const NodesEffect = zod.discriminatedUnion("kind", [
  NodesGains,
  NodesLetsGo,
  NodesDrains,
  NodesHandedBack,
  NodesPinned,
  NodesMoves,
  NodesRequeues,
  NodesWritesOff,
  NodesLeaves,
]);

export type NodesEffect = zod.input<typeof NodesEffect>;
export type NodesEffectOutput = zod.output<typeof NodesEffect>;

export const NodesFacts = zod.object({
  appliedVersion: zod.string(),
  assigned: zod.array(zod.string()),
  httpAddress: zod
    .string()
    .describe("The address the Node's web server bound; empty until it binds"),
  restarting: zod.array(zod.string()),
  running: zod.array(zod.string()),
});

export type NodesFacts = zod.input<typeof NodesFacts>;
export type NodesFactsOutput = zod.output<typeof NodesFacts>;

export const NodesFenced = zod.object({
  superseded: zod.boolean(),
});

export type NodesFenced = zod.input<typeof NodesFenced>;
export type NodesFencedOutput = zod.output<typeof NodesFenced>;

export const NodesGesture = zod.object({
  from: zod.uuid().exactOptional().describe("The Node the Role moves from; absent for an add"),
  note: zod
    .string()
    .exactOptional()
    .describe(
      "What happens to a Role this drag returns to the Controller, or that the Controller keeps",
    ),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
  to: zod.uuid(),
  verdict: zod.enum(["allow", "warn", "block"]),
  word: zod.string(),
});

export type NodesGesture = zod.input<typeof NodesGesture>;
export type NodesGestureOutput = zod.output<typeof NodesGesture>;

export const NodesJoinCode = zod.object({
  code: zod.string(),
  expiresAt: zod.iso.datetime({ offset: true }),
  id: zod.uuid(),
});

export type NodesJoinCode = zod.input<typeof NodesJoinCode>;
export type NodesJoinCodeOutput = zod.output<typeof NodesJoinCode>;

export const NodesLink = zod.object({
  build: NodesBuild.exactOptional().describe("Absent while the link is down"),
  since: zod.iso.datetime({ offset: true }),
  state: zod.enum(["local", "up", "down", "mismatched"]),
});

export type NodesLink = zod.input<typeof NodesLink>;
export type NodesLinkOutput = zod.output<typeof NodesLink>;

export const NodesLinkTraffic = zod.object({
  a: zod.uuid().describe("The Controller"),
  abBps: zod
    .int()
    .describe(
      "Bytes a second from a to b over the link and their Transfer lanes, TLS records included",
    ),
  b: zod.uuid().describe("The Worker"),
  baBps: zod
    .int()
    .describe(
      "Bytes a second from b to a over the link and their Transfer lanes, TLS records included",
    ),
  rttMs: zod.int().describe("The link's round trip; 0 until its first ping is answered"),
});

export type NodesLinkTraffic = zod.input<typeof NodesLinkTraffic>;
export type NodesLinkTrafficOutput = zod.output<typeof NodesLinkTraffic>;

export const nodesNodeIntentVersionRegExp = new RegExp("^[0-9a-f]{32}$");

export const NodesNode = zod.object({
  addresses: zod.array(zod.string()),
  dial: NodesDialView,
  facts: NodesFacts.exactOptional().describe("Absent while the Node has no session"),
  id: zod.uuid(),
  intentVersion: zod.string().regex(nodesNodeIntentVersionRegExp),
  key: zod.string().describe("The key's fingerprint"),
  link: NodesLink,
  name: zod.string(),
  pairedAt: zod.iso.datetime({ offset: true }),
  probes: zod
    .array(NodesProbe)
    .describe("The last verdict of each probe the Node ran, kept while it is away"),
  roles: zod
    .array(NodesRoleView)
    .describe("Every Role the Node has, in the order of the Roles table"),
  self: zod.boolean(),
  standing: zod
    .enum(["in-step", "reconnecting", "offline", "lapsed", "mismatched"])
    .describe(
      "The Node's connection to the Controller since link.since: in-step (connected), reconnecting (a short drop), offline, lapsed (offline longer than the offline grace) or mismatched (another version)",
    ),
});

export type NodesNode = zod.input<typeof NodesNode>;
export type NodesNodeOutput = zod.output<typeof NodesNode>;

export const nodesNodeDialAddressesMax = 0;

export const NodesNodeDial = zod.object({
  addresses: zod
    .array(zod.string())
    .max(nodesNodeDialAddressesMax)
    .exactOptional()
    .describe("Send [] to stop connecting to the Node, which then connects to the Controller"),
  nodeAddress: zod
    .string()
    .exactOptional()
    .describe("Connect to the Node at this Node address from now on"),
});

export type NodesNodeDial = zod.input<typeof NodesNodeDial>;
export type NodesNodeDialOutput = zod.output<typeof NodesNodeDial>;

export const NodesNodeList = zod.object({
  nodes: zod.array(NodesNode),
});

export type NodesNodeList = zod.input<typeof NodesNodeList>;
export type NodesNodeListOutput = zod.output<typeof NodesNodeList>;

export const NodesTorrentTraffic = zod.object({
  done: zod.int(),
  peers: zod.int(),
  torrentId: zod.uuid(),
  wanted: zod.int(),
});

export type NodesTorrentTraffic = zod.input<typeof NodesTorrentTraffic>;
export type NodesTorrentTrafficOutput = zod.output<typeof NodesTorrentTraffic>;

export const NodesNodeTraffic = zod.object({
  downBps: zod.int().describe("Payload bytes a second its torrents download"),
  id: zod.uuid(),
  torrents: zod
    .array(NodesTorrentTraffic)
    .describe("Each Torrent its client sampled moving since an Admin began listening, in id order"),
  upBps: zod.int().describe("Payload bytes a second its torrents upload"),
});

export type NodesNodeTraffic = zod.input<typeof NodesNodeTraffic>;
export type NodesNodeTrafficOutput = zod.output<typeof NodesNodeTraffic>;

export const NodesOpenCode = zod.object({
  createdAt: zod.iso.datetime({ offset: true }),
  expiresAt: zod.iso.datetime({ offset: true }),
  id: zod.uuid(),
});

export type NodesOpenCode = zod.input<typeof NodesOpenCode>;
export type NodesOpenCodeOutput = zod.output<typeof NodesOpenCode>;

export const NodesOpenCodes = zod.object({
  codes: zod
    .array(NodesOpenCode)
    .describe("Every Join Code that may still pair a Node, oldest first"),
});

export type NodesOpenCodes = zod.input<typeof NodesOpenCodes>;
export type NodesOpenCodesOutput = zod.output<typeof NodesOpenCodes>;

export const NodesOutcome = zod.object({
  basis: zod.string().describe("The revision of the Roles it was planned against"),
  checks: zod.array(NodesCheck),
  effects: zod.array(NodesEffect),
  forfeit: zod
    .array(NodesAssignment)
    .describe("Every Node's Roles whose work is given up once applied"),
  next: zod.array(NodesAssignment).describe("Every Node's Roles once applied"),
});

export type NodesOutcome = zod.input<typeof NodesOutcome>;
export type NodesOutcomeOutput = zod.output<typeof NodesOutcome>;

export const NodesPlanChange = zod.object({
  basis: zod
    .string()
    .describe(
      "The revision of the Roles the change was planned against; a newer revision fails the call with roles_stale",
    ),
  set: zod
    .array(NodesAssignment)
    .describe("The Roles of each Node the change names. A Node it doesn't name keeps its own."),
  test: zod
    .boolean()
    .exactOptional()
    .describe(
      "Run the reach test of each added Role whose target is set, from its Node; setRoles always runs them",
    ),
});

export type NodesPlanChange = zod.input<typeof NodesPlanChange>;
export type NodesPlanChangeOutput = zod.output<typeof NodesPlanChange>;

export const NodesRelaying = zod.object({
  inBps: zod.int().describe("Bytes per second from players, now"),
  open: zod.int().describe("Connections open through it now"),
  outBps: zod.int().describe("Bytes per second to players, now"),
});

export type NodesRelaying = zod.input<typeof NodesRelaying>;
export type NodesRelayingOutput = zod.output<typeof NodesRelaying>;

export const NodesRenameBody = zod.object({
  name: zod
    .string()
    .describe("1 to 63 characters, with no space at either end, that no other Node has"),
});

export type NodesRenameBody = zod.input<typeof NodesRenameBody>;
export type NodesRenameBodyOutput = zod.output<typeof NodesRenameBody>;

export const nodesStorageRootContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const NodesStorageRoot = zod.object({
  contentType: zod.string().regex(nodesStorageRootContentTypeRegExp),
  id: zod.uuid(),
  path: zod.string().describe("The folder as its Node cleaned it"),
  state: zod
    .enum([
      "ready",
      "missing",
      "unmounted",
      "foreign",
      "unwritable",
      "unresponsive",
      "checking",
      "offline",
      "written_off",
    ])
    .describe("As listRoots names it"),
  volumeId: zod
    .string()
    .exactOptional()
    .describe("The volume its Node last found it ready on; absent before it did"),
});

export type NodesStorageRoot = zod.input<typeof NodesStorageRoot>;
export type NodesStorageRootOutput = zod.output<typeof NodesStorageRoot>;

export const NodesStorageVolume = zod.object({
  free: zod.int().describe("The bytes SlipStream may write"),
  id: zod.string().describe("The filesystem id, or the volume serial on Windows"),
  kind: zod.enum(["local", "removable", "network"]),
  mount: zod.string(),
  name: zod.string().describe("The volume as its Node names it, such as D: (Media) or /mnt/media"),
  sampledAt: zod.iso.datetime({ offset: true }).describe("When its Node read these figures"),
  total: zod.int(),
});

export type NodesStorageVolume = zod.input<typeof NodesStorageVolume>;
export type NodesStorageVolumeOutput = zod.output<typeof NodesStorageVolume>;

export const NodesStorageResource = zod.object({
  roots: zod
    .array(NodesStorageRoot)
    .describe("The library roots on the Node, by Content Type, oldest first in each"),
  volumes: zod.array(NodesStorageVolume).describe("The volumes its roots sit on"),
});

export type NodesStorageResource = zod.input<typeof NodesStorageResource>;
export type NodesStorageResourceOutput = zod.output<typeof NodesStorageResource>;

export const NodesResources = zod.object({
  downloading: NodesDownloadingResource.exactOptional().describe(
    "Its torrent client; absent unless the Node has the Downloading Role and is connected",
  ),
  storage: NodesStorageResource.exactOptional().describe(
    "Its library roots and the volumes they sit on; absent unless the Node has the Storage Role. While it is away, as it last reported them",
  ),
});

export type NodesResources = zod.input<typeof NodesResources>;
export type NodesResourcesOutput = zod.output<typeof NodesResources>;

export const NodesRoleEntry = zod.object({
  label: zod.string(),
  pinned: zod.boolean().describe("The Controller holds it whatever the Admin ticks"),
  probe: zod
    .enum(["engine-starts", "data-writable", "listener-up", "ffmpeg-runs", "public-port"])
    .exactOptional()
    .describe("The probe a Node runs before it is given the Role; absent for none"),
  role: zod.enum([
    "searching",
    "downloading",
    "storage",
    "converting",
    "subtitles",
    "metadata",
    "media-server-link",
    "notifying",
    "relaying",
    "serving",
  ]),
});

export type NodesRoleEntry = zod.input<typeof NodesRoleEntry>;
export type NodesRoleEntryOutput = zod.output<typeof NodesRoleEntry>;

export const NodesRoleGroup = zod.object({
  group: zod.enum(["acquire", "store", "process", "connect", "reach"]),
  label: zod.string(),
  roles: zod.array(NodesRoleEntry),
});

export type NodesRoleGroup = zod.input<typeof NodesRoleGroup>;
export type NodesRoleGroupOutput = zod.output<typeof NodesRoleGroup>;

export const NodesRoleBoard = zod.object({
  basis: zod.string(),
  gestures: zod
    .array(NodesGesture)
    .describe("The plan's verdict on every move and add a drag can make"),
  groups: zod
    .array(NodesRoleGroup)
    .describe("Every Role Group and its Roles, in the table's order"),
  nodes: zod.array(NodesBoardNode).describe("Every Node, in id order"),
});

export type NodesRoleBoard = zod.input<typeof NodesRoleBoard>;
export type NodesRoleBoardOutput = zod.output<typeof NodesRoleBoard>;

export const NodesRolesChange = zod.object({
  basis: zod
    .string()
    .describe(
      "The revision of the Roles the change was planned against; a newer revision fails the call with roles_stale",
    ),
  set: zod
    .array(NodesAssignment)
    .describe("The Roles of each Node the change names. A Node it doesn't name keeps its own."),
});

export type NodesRolesChange = zod.input<typeof NodesRolesChange>;
export type NodesRolesChangeOutput = zod.output<typeof NodesRolesChange>;

export const NodesSettings = zod.object({
  joinCodeLifetime: SettingDurationField,
  offlineGrace: SettingDurationField,
  timeZone: SettingZoneField,
});

export type NodesSettings = zod.input<typeof NodesSettings>;
export type NodesSettingsOutput = zod.output<typeof NodesSettings>;

export const NodesSettingsChanged = zod.object({
  nodeId: zod.uuid(),
});

export type NodesSettingsChanged = zod.input<typeof NodesSettingsChanged>;
export type NodesSettingsChangedOutput = zod.output<typeof NodesSettingsChanged>;

export const nodesSettingsPatchTimeZoneMax = 64;

export const NodesSettingsPatch = zod.object({
  joinCodeLifetime: zod.int().nullish().describe("Seconds; null resets it to its default"),
  offlineGrace: zod.int().nullish().describe("Seconds; null resets it to its default"),
  timeZone: zod
    .string()
    .max(nodesSettingsPatchTimeZoneMax)
    .nullish()
    .describe(
      "The time zone's name, such as Europe/London; empty uses the Controller's clock and null resets it to its default",
    ),
});

export type NodesSettingsPatch = zod.input<typeof NodesSettingsPatch>;
export type NodesSettingsPatchOutput = zod.output<typeof NodesSettingsPatch>;

export const NodesTopologyLink = zod.object({
  a: zod.uuid().describe("The Controller"),
  b: zod.uuid().describe("The Worker"),
  dialer: zod
    .uuid()
    .exactOptional()
    .describe("The Node that opened the live connection; absent while it is down"),
  rttMs: zod
    .int()
    .exactOptional()
    .describe("The live session's round trip; absent until its first ping is answered"),
  state: zod.enum(["up", "down", "mismatched"]),
  via: zod
    .uuid()
    .exactOptional()
    .describe(
      "The Relay Node the live connection runs through; absent while it runs direct or is down",
    ),
});

export type NodesTopologyLink = zod.input<typeof NodesTopologyLink>;
export type NodesTopologyLinkOutput = zod.output<typeof NodesTopologyLink>;

export const NodesTopologyNode = zod.object({
  controller: zod.boolean(),
  id: zod.uuid(),
  lastSeenAt: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("Its last Sync frame; absent while it is online"),
  name: zod.string(),
  probes: zod
    .array(NodesProbe)
    .describe("The last verdict of each probe the Node ran, kept while it is away"),
  relaying: NodesRelaying.exactOptional().describe(
    "What it forwards now; absent unless it has the Relaying Role and is connected",
  ),
  resources: NodesResources,
  roles: zod
    .array(NodesRoleView)
    .describe("Every Role the Node has, in the order of the Roles table"),
  self: zod.boolean().describe("The Node that responded, which is the Controller"),
  since: zod.iso
    .datetime({ offset: true })
    .describe("When it connected; while away, when it last reported"),
  state: zod.enum(["online", "reconnecting", "offline", "lapsed", "mismatched"]),
  television: zod
    .boolean()
    .describe(
      "Whether any Media Server the Node reaches responds; false unless it has the Media Server link Role",
    ),
});

export type NodesTopologyNode = zod.input<typeof NodesTopologyNode>;
export type NodesTopologyNodeOutput = zod.output<typeof NodesTopologyNode>;

export const NodesTopology = zod.object({
  at: zod.iso.datetime({ offset: true }),
  links: zod
    .array(NodesTopologyLink)
    .describe("The link between the Controller and each Worker, in the Workers' id order"),
  nodes: zod.array(NodesTopologyNode).describe("Every Node, in id order"),
  sentence: zod
    .string()
    .describe(
      "One sentence naming the Nodes that are offline, reconnecting, finishing their work or covered for, or saying every Node is online",
    ),
});

export type NodesTopology = zod.input<typeof NodesTopology>;
export type NodesTopologyOutput = zod.output<typeof NodesTopology>;

export const NodesTraffic = zod.object({
  at: zod.iso.datetime({ offset: true }),
  links: zod
    .array(NodesLinkTraffic)
    .describe("Every live link, between the Controller and a Worker"),
  nodes: zod
    .array(NodesNodeTraffic)
    .describe("Every Node whose torrent client is sampled, in id order"),
});

export type NodesTraffic = zod.input<typeof NodesTraffic>;
export type NodesTrafficOutput = zod.output<typeof NodesTraffic>;

export const NodesWriteOffBody = zod.object({
  roles: zod
    .array(
      zod.enum([
        "searching",
        "downloading",
        "storage",
        "converting",
        "subtitles",
        "metadata",
        "media-server-link",
        "notifying",
        "relaying",
        "serving",
      ]),
    )
    .min(1)
    .describe(
      "The Roles whose work on the Node to give up. A Role still ticked on the Node is unticked.",
    ),
});

export type NodesWriteOffBody = zod.input<typeof NodesWriteOffBody>;
export type NodesWriteOffBodyOutput = zod.output<typeof NodesWriteOffBody>;

export const NotificationsBell = zod.object({
  events: zod.array(zod.string()),
  warnings: zod.boolean().describe("Whether it shows Health warnings as well as errors"),
});

export type NotificationsBell = zod.input<typeof NotificationsBell>;
export type NotificationsBellOutput = zod.output<typeof NotificationsBell>;

export const NotificationsChanged = zod.object({
  connections: zod.boolean(),
  feed: zod.boolean(),
});

export type NotificationsChanged = zod.input<typeof NotificationsChanged>;
export type NotificationsChangedOutput = zod.output<typeof NotificationsChanged>;

export const notificationsDraftBodyNameMax = 100;

export const NotificationsDraftBody = zod.object({
  events: zod
    .array(zod.string())
    .nullish()
    .describe("The events it gets; left out, the recommended ones"),
  name: zod.string().max(notificationsDraftBodyNameMax),
  node: zod
    .uuid()
    .exactOptional()
    .describe("The Node a Custom Script runs on; left out for every other provider"),
  on: zod.boolean().exactOptional(),
  posters: zod.boolean().exactOptional(),
  provider: zod.string().describe("One of the ids listNotificationProviders lists"),
  secrets: zod
    .record(zod.string(), zod.string())
    .exactOptional()
    .describe("The secret settings by key. Write-only"),
  values: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe("The provider's settings that aren't secret, by key"),
  warnings: zod
    .boolean()
    .exactOptional()
    .describe("Whether it gets Health warnings as well as errors"),
});

export type NotificationsDraftBody = zod.input<typeof NotificationsDraftBody>;
export type NotificationsDraftBodyOutput = zod.output<typeof NotificationsDraftBody>;

export const NotificationsEditBody = zod.object({
  events: zod.array(zod.string()).nullish(),
  name: zod.string().nullish(),
  node: zod.string().nullish().describe("A Custom Script's Node id"),
  on: zod.boolean().nullish(),
  posters: zod.boolean().nullish(),
  secrets: zod
    .record(zod.string(), zod.string().nullable())
    .exactOptional()
    .describe(
      "A secret to replace. Left out or empty keeps it; null removes an optional one. Write-only",
    ),
  values: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe("Settings to change, by key; the others keep their values"),
  warnings: zod.boolean().nullish(),
});

export type NotificationsEditBody = zod.input<typeof NotificationsEditBody>;
export type NotificationsEditBodyOutput = zod.output<typeof NotificationsEditBody>;

export const NotificationsFeedRow = zod.object({
  at: zod.iso.datetime({ offset: true }),
  event: zod.string(),
  line: zod.string().describe("The message's first line; empty for none"),
  link: zod.string().nullable().describe("Where the row leads; null while no Address is set"),
  seq: zod.int(),
  title: zod.string(),
  unread: zod.boolean().nullable().describe("Null for a request made with the API key"),
});

export type NotificationsFeedRow = zod.input<typeof NotificationsFeedRow>;
export type NotificationsFeedRowOutput = zod.output<typeof NotificationsFeedRow>;

export const NotificationsFeed = zod.object({
  before: zod.int().nullable().describe("The cursor for the next page; null at the end"),
  rows: zod.array(NotificationsFeedRow).describe("Newest first"),
  unread: zod
    .int()
    .nullable()
    .describe("How many rows are unread, at most 100; null for a request made with the API key"),
});

export type NotificationsFeed = zod.input<typeof NotificationsFeed>;
export type NotificationsFeedOutput = zod.output<typeof NotificationsFeed>;

export const NotificationsOption = zod.object({
  label: zod.string(),
  value: zod.string(),
});

export type NotificationsOption = zod.input<typeof NotificationsOption>;
export type NotificationsOptionOutput = zod.output<typeof NotificationsOption>;

export const NotificationsField = zod.object({
  default: zod.unknown().exactOptional(),
  details: zod.boolean().describe("Shown under Details in the sheet"),
  help: zod.string(),
  key: zod.string(),
  kind: zod.enum([
    "text",
    "url",
    "number",
    "select",
    "switch",
    "list",
    "headers",
    "node",
    "duration",
  ]),
  label: zod.string(),
  max: zod.int().exactOptional().describe("A number's highest value, or a duration's, in seconds"),
  min: zod.int().exactOptional().describe("A number's lowest value, or a duration's, in seconds"),
  optional: zod.boolean(),
  options: zod.array(NotificationsOption).nullish().describe("A select's choices"),
  secret: zod.boolean().describe("Its value is never returned"),
});

export type NotificationsField = zod.input<typeof NotificationsField>;
export type NotificationsFieldOutput = zod.output<typeof NotificationsField>;

export const NotificationsMemberSwitch = zod.object({
  kind: zod.string(),
  label: zod.string(),
  on: zod.boolean().describe("On for a new Email and a new connection"),
});

export type NotificationsMemberSwitch = zod.input<typeof NotificationsMemberSwitch>;
export type NotificationsMemberSwitchOutput = zod.output<typeof NotificationsMemberSwitch>;

export const NotificationsMyConnection = zod.object({
  events: zod.array(zod.string()).describe("The switches it has on"),
  id: zod.uuid(),
  name: zod.string(),
  on: zod.boolean(),
  provider: zod.string(),
  sealed: zod
    .array(zod.string())
    .describe("The secret fields that have a value. Secrets are never returned"),
  shown: zod
    .record(zod.string(), zod.string())
    .describe("A part of a secret value that is safe to show, such as a webhook URL's host"),
  status: NotificationsStatus,
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("The provider's settings that aren't secret"),
});

export type NotificationsMyConnection = zod.input<typeof NotificationsMyConnection>;
export type NotificationsMyConnectionOutput = zod.output<typeof NotificationsMyConnection>;

export const NotificationsMyEmail = zod.object({
  events: zod.array(zod.string()).describe("The switches it has on"),
  status: NotificationsStatus,
});

export type NotificationsMyEmail = zod.input<typeof NotificationsMyEmail>;
export type NotificationsMyEmailOutput = zod.output<typeof NotificationsMyEmail>;

export const NotificationsMine = zod.object({
  connections: zod.array(NotificationsMyConnection).describe("By name"),
  email: NotificationsMyEmail,
  mailSetUp: zod.boolean(),
  switches: zod.array(NotificationsMemberSwitch).describe("In the order Your Account shows them"),
});

export type NotificationsMine = zod.input<typeof NotificationsMine>;
export type NotificationsMineOutput = zod.output<typeof NotificationsMine>;

export const NotificationsMyChanged = zod.object({
  connections: zod.boolean(),
  feed: zod.boolean(),
});

export type NotificationsMyChanged = zod.input<typeof NotificationsMyChanged>;
export type NotificationsMyChangedOutput = zod.output<typeof NotificationsMyChanged>;

export const notificationsMyDraftBodyNameMax = 100;

export const NotificationsMyDraftBody = zod.object({
  events: zod
    .array(zod.string())
    .nullish()
    .describe("Switches; left out, every switch that starts on"),
  name: zod.string().max(notificationsMyDraftBodyNameMax),
  on: zod.boolean().exactOptional(),
  provider: zod.string().describe("One of the ids listMyNotificationProviders lists"),
  secrets: zod
    .record(zod.string(), zod.string())
    .exactOptional()
    .describe("The secret settings by key. Write-only"),
  values: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe("The provider's settings that aren't secret, by key"),
});

export type NotificationsMyDraftBody = zod.input<typeof NotificationsMyDraftBody>;
export type NotificationsMyDraftBodyOutput = zod.output<typeof NotificationsMyDraftBody>;

export const NotificationsMyEditBody = zod.object({
  events: zod.array(zod.string()).nullish().describe("Switches"),
  name: zod.string().nullish(),
  on: zod.boolean().nullish(),
  secrets: zod
    .record(zod.string(), zod.string().nullable())
    .exactOptional()
    .describe(
      "A secret to replace. Left out or empty keeps it; null removes an optional one. Write-only",
    ),
  values: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe("Settings to change, by key; the others keep their values"),
});

export type NotificationsMyEditBody = zod.input<typeof NotificationsMyEditBody>;
export type NotificationsMyEditBodyOutput = zod.output<typeof NotificationsMyEditBody>;

export const NotificationsMyEmailBody = zod.object({
  events: zod.array(zod.string()).describe("The switches to turn on"),
});

export type NotificationsMyEmailBody = zod.input<typeof NotificationsMyEmailBody>;
export type NotificationsMyEmailBodyOutput = zod.output<typeof NotificationsMyEmailBody>;

export const NotificationsMyRow = zod.object({
  at: zod.iso.datetime({ offset: true }),
  event: zod.string(),
  line: zod.string().describe("The message's first line; empty for none"),
  link: zod
    .string()
    .nullable()
    .describe("The portal path the row opens; null when its Work is gone"),
  seq: zod.int(),
  title: zod.string(),
  unread: zod.boolean(),
});

export type NotificationsMyRow = zod.input<typeof NotificationsMyRow>;
export type NotificationsMyRowOutput = zod.output<typeof NotificationsMyRow>;

export const NotificationsMyFeed = zod.object({
  before: zod.int().nullable().describe("The cursor for the next page; null at the end"),
  keptFor: zod.int().describe("How long History keeps entries, in seconds"),
  rows: zod.array(NotificationsMyRow).describe("Newest first"),
  unread: zod.int().describe("How many rows are unread, at most 100"),
});

export type NotificationsMyFeed = zod.input<typeof NotificationsMyFeed>;
export type NotificationsMyFeedOutput = zod.output<typeof NotificationsMyFeed>;

export const NotificationsProvider = zod.object({
  fields: zod.array(NotificationsField).describe("In the order the sheet shows them"),
  id: zod.string(),
  image: zod
    .enum(["none", "bytes", "publicUrl", "bodyUrl"])
    .describe("How the provider takes a poster"),
  label: zod.string(),
});

export type NotificationsProvider = zod.input<typeof NotificationsProvider>;
export type NotificationsProviderOutput = zod.output<typeof NotificationsProvider>;

export const NotificationsSeen = zod.object({});

export type NotificationsSeen = zod.input<typeof NotificationsSeen>;
export type NotificationsSeenOutput = zod.output<typeof NotificationsSeen>;

export const NotificationsTestPassed = zod.object({
  node: zod.string().describe("The Node that sent the Test"),
});

export type NotificationsTestPassed = zod.input<typeof NotificationsTestPassed>;
export type NotificationsTestPassedOutput = zod.output<typeof NotificationsTestPassed>;

export const OfferInputBody = zod.object({
  plexHome: zod
    .boolean()
    .exactOptional()
    .describe(
      "Plex only: true adds the Member to the Plex Home; false shares the server as a friend",
    ),
});

export type OfferInputBody = zod.input<typeof OfferInputBody>;
export type OfferInputBodyOutput = zod.output<typeof OfferInputBody>;

export const openRestoreInputBodyPassphraseMax = 1024;

export const OpenRestoreInputBody = zod.object({
  passphrase: zod.string().min(1).max(openRestoreInputBodyPassphraseMax),
});

export type OpenRestoreInputBody = zod.input<typeof OpenRestoreInputBody>;
export type OpenRestoreInputBodyOutput = zod.output<typeof OpenRestoreInputBody>;

export const ownPatchInputBodyDisplayNameMax = 100;

export const OwnPatchInputBody = zod.object({
  displayName: zod.string().min(1).max(ownPatchInputBodyDisplayNameMax).exactOptional(),
  keyPrompt: zod
    .enum(["ask", "never"])
    .exactOptional()
    .describe("Whether the prompt to add a passkey may show after sign-in"),
});

export type OwnPatchInputBody = zod.input<typeof OwnPatchInputBody>;
export type OwnPatchInputBodyOutput = zod.output<typeof OwnPatchInputBody>;

export const PairingController = zod.object({
  key: zod.string().describe("The Controller key's fingerprint"),
  link: zod.string(),
  name: zod.string(),
});

export type PairingController = zod.input<typeof PairingController>;
export type PairingControllerOutput = zod.output<typeof PairingController>;

export const pairingJoinBodyCodeMax = 1024;

export const PairingJoinBody = zod.object({
  code: zod.string().min(1).max(pairingJoinBodyCodeMax),
});

export type PairingJoinBody = zod.input<typeof PairingJoinBody>;
export type PairingJoinBodyOutput = zod.output<typeof PairingJoinBody>;

export const PairingProblem = zod.object({
  code: zod.enum([
    "controller_unreachable",
    "join_code_unknown",
    "join_code_expired",
    "join_code_used",
    "controller_key_mismatch",
    "internal",
  ]),
  detail: zod.string(),
});

export type PairingProblem = zod.input<typeof PairingProblem>;
export type PairingProblemOutput = zod.output<typeof PairingProblem>;

export const PairingWorkerClaim = zod.object({
  controller: PairingController.exactOptional().describe("Set once joined"),
  nodeAddress: zod
    .string()
    .exactOptional()
    .describe(
      "The SLN1 text to paste into the Controller's Add a Node dialog; absent once joined without a wait",
    ),
  nodeId: zod.uuid().exactOptional().describe("This Node's id; set once joined"),
  problem: PairingProblem.exactOptional().describe("Why a failed Join failed"),
  state: zod.enum(["awaiting-dial", "joined", "failed"]),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("When this Node stops waiting for the dial"),
});

export type PairingWorkerClaim = zod.input<typeof PairingWorkerClaim>;
export type PairingWorkerClaimOutput = zod.output<typeof PairingWorkerClaim>;

export const passkeyRenameInputBodyNameMax = 100;

export const PasskeyRenameInputBody = zod.object({
  name: zod.string().min(1).max(passkeyRenameInputBodyNameMax),
});

export type PasskeyRenameInputBody = zod.input<typeof PasskeyRenameInputBody>;
export type PasskeyRenameInputBodyOutput = zod.output<typeof PasskeyRenameInputBody>;

export const patchIntakeRunInputBodyFoldersMax = 10000;

export const patchIntakeRunInputBodyLeaveMax = 10000;

export const patchIntakeRunInputBodyPeopleMax = 10000;

export const patchIntakeRunInputBodyProfilesMax = 10000;

export const PatchIntakeRunInputBody = zod.object({
  folders: zod.array(IntakeFolderChoice).max(patchIntakeRunInputBodyFoldersMax).nullish(),
  leave: zod.array(IntakeLeaveChoice).max(patchIntakeRunInputBodyLeaveMax).nullish(),
  people: zod.array(IntakePersonChoice).max(patchIntakeRunInputBodyPeopleMax).nullish(),
  profiles: zod.array(IntakeProfileChoice).max(patchIntakeRunInputBodyProfilesMax).nullish(),
});

export type PatchIntakeRunInputBody = zod.input<typeof PatchIntakeRunInputBody>;
export type PatchIntakeRunInputBodyOutput = zod.output<typeof PatchIntakeRunInputBody>;

export const PlanInputBody = zod.object({
  draft: FilesRenameDraft.exactOptional().describe(
    "Unsaved naming settings to plan under instead of the stored ones",
  ),
  scope: FilesRenameScope,
});

export type PlanInputBody = zod.input<typeof PlanInputBody>;
export type PlanInputBodyOutput = zod.output<typeof PlanInputBody>;

export const PlaybackBlocked = zod.object({
  choosable: zod.boolean().describe("A Target can choose this dimension"),
  dimension: zod.enum([
    "resolution",
    "video_codec",
    "hdr",
    "audio_codec",
    "channels",
    "container",
    "subtitles",
    "audio_track",
    "stream_count",
    "video_profile",
    "bit_depth",
    "frame_rate",
    "video_shape",
    "audio_format",
    "bitrate",
    "unreadable",
    "player_error",
    "unknown",
  ]),
  value: zod
    .string()
    .describe(
      "The played file's value in release words; the reason's name for audio_track, video_shape and audio_format; empty where none applies",
    ),
});

export type PlaybackBlocked = zod.input<typeof PlaybackBlocked>;
export type PlaybackBlockedOutput = zod.output<typeof PlaybackBlocked>;

export const PlaybackEvidence = zod.object({
  contentType: zod.string(),
  fact: zod.enum([
    "container",
    "bitrate",
    "resolution",
    "video_codec",
    "video_profile",
    "bit_depth",
    "hdr",
    "dolby_vision",
    "audio_codec",
    "channels",
    "subtitle_codec",
    "subtitle_image",
  ]),
  playId: zod.uuid(),
  startedAt: zod.iso.datetime({ offset: true }),
  title: zod.string(),
  value: zod.string(),
  workId: zod.uuid(),
});

export type PlaybackEvidence = zod.input<typeof PlaybackEvidence>;
export type PlaybackEvidenceOutput = zod.output<typeof PlaybackEvidence>;

export const PlaybackFactValue = zod.object({
  fact: zod.enum([
    "container",
    "bitrate",
    "resolution",
    "video_codec",
    "video_profile",
    "bit_depth",
    "hdr",
    "dolby_vision",
    "audio_codec",
    "channels",
    "subtitle_codec",
    "subtitle_image",
  ]),
  value: zod.string(),
});

export type PlaybackFactValue = zod.input<typeof PlaybackFactValue>;
export type PlaybackFactValueOutput = zod.output<typeof PlaybackFactValue>;

export const PlaybackSuggestion = zod.object({
  blocked: zod.array(PlaybackBlocked).describe("Values left out because they blocked direct play"),
  highest: zod.enum(["2160p", "1080p", "720p", "480p"]),
  name: zod.string(),
  notAudioCodecs: zod.array(
    zod.enum(["TrueHD", "DTS-HD MA", "DTS", "DD+", "DD", "AAC", "FLAC", "PCM", "Opus", "MP3"]),
  ),
  notChannels: zod.array(zod.enum(["7.1", "5.1", "2.0", "1.0"])),
  notHdr: zod.array(zod.enum(["DV", "HDR10+", "HDR10", "HLG", "SDR"])),
  unproven: zod
    .array(PlaybackBlocked)
    .describe("Values left out because the player hasn't received them unchanged in the window"),
  videoCodecs: zod.array(zod.enum(["x264", "x265", "AV1", "VP9", "XviD", "MPEG2"])),
});

export type PlaybackSuggestion = zod.input<typeof PlaybackSuggestion>;
export type PlaybackSuggestionOutput = zod.output<typeof PlaybackSuggestion>;

export const PlaybackTargetRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type PlaybackTargetRef = zod.input<typeof PlaybackTargetRef>;
export type PlaybackTargetRefOutput = zod.output<typeof PlaybackTargetRef>;

export const PlaybackVersion = zod.object({
  fileId: zod.uuid(),
  label: zod.string(),
  separateItem: zod
    .boolean()
    .describe(
      "The server lists the file as a separate item, which the player can't choose as a version",
    ),
});

export type PlaybackVersion = zod.input<typeof PlaybackVersion>;
export type PlaybackVersionOutput = zod.output<typeof PlaybackVersion>;

export const PlaybackWorkLine = zod.object({
  contentType: zod.string().describe("The Work's Content Type, whose noun the line uses"),
  fact: PlaybackFactValue.exactOptional().describe(
    "Absent unless state is not_proven: the first tracked fact not proven",
  ),
  itemId: zod.uuid().describe("The snapshot's Item, which Search for one scopes to"),
  profile: PlaybackTargetRef.exactOptional().describe("Absent unless state is not_in_profile"),
  state: zod.enum(["no_file", "not_in_profile", "not_listed", "not_proven"]),
  title: zod.string(),
  workId: zod.uuid(),
});

export type PlaybackWorkLine = zod.input<typeof PlaybackWorkLine>;
export type PlaybackWorkLineOutput = zod.output<typeof PlaybackWorkLine>;

export const PlaybackOutcome = zod.object({
  evidence: zod
    .array(PlaybackEvidence)
    .exactOptional()
    .describe("Absent unless kind is version, suggest or existing: one per proven value"),
  kind: zod.enum(["version", "suggest", "existing", "no_target", "unproven", "steps"]),
  missing: PlaybackBlocked.exactOptional().describe(
    "Absent unless kind is unproven: the first dimension with no proven value",
  ),
  plays: zod.int().min(1),
  suggestion: PlaybackSuggestion.exactOptional().describe("Absent unless kind is suggest"),
  target: PlaybackTargetRef.exactOptional().describe(
    "Absent unless kind is existing, or steps: the Target whose After download choices would avoid them",
  ),
  version: PlaybackVersion.exactOptional().describe("Absent unless kind is version"),
  works: zod.array(PlaybackWorkLine).exactOptional().describe("Absent unless kind is existing"),
});

export type PlaybackOutcome = zod.input<typeof PlaybackOutcome>;
export type PlaybackOutcomeOutput = zod.output<typeof PlaybackOutcome>;

export const PlaybackGroup = zod.object({
  cause: zod
    .array(PlaybackBlocked)
    .describe(
      "The dimensions the player's line names: the first no Target fixes, else at most two",
    ),
  dimensions: zod.array(PlaybackBlocked).describe("In dimension table order"),
  outcomes: zod.array(PlaybackOutcome).describe("Largest first"),
  plays: zod.int().min(1),
  reasons: zod.array(zod.string()).describe("As the server gave them"),
  targets: zod
    .array(PlaybackTargetRef)
    .describe("The Targets the transcoded files met when they played"),
});

export type PlaybackGroup = zod.input<typeof PlaybackGroup>;
export type PlaybackGroupOutput = zod.output<typeof PlaybackGroup>;

export const playbackPlayerDirectPlaysMin = 0;

export const playbackPlayerDirectStreamsMin = 0;

export const playbackPlayerPlaysMin = 0;

export const playbackPlayerTranscodedMin = 0;

export const playbackPlayerUnmatchedMin = 0;

export const PlaybackPlayer = zod.object({
  directPlays: zod.int().min(playbackPlayerDirectPlaysMin),
  directStreams: zod.int().min(playbackPlayerDirectStreamsMin),
  groups: zod.array(PlaybackGroup).describe("Largest first"),
  key: zod.string(),
  lastPlayedAt: zod.iso.datetime({ offset: true }),
  name: zod.string(),
  platform: zod.string(),
  plays: zod.int().min(playbackPlayerPlaysMin),
  product: zod.string(),
  transcoded: zod.int().min(playbackPlayerTranscodedMin),
  unmatched: zod.int().min(playbackPlayerUnmatchedMin),
});

export type PlaybackPlayer = zod.input<typeof PlaybackPlayer>;
export type PlaybackPlayerOutput = zod.output<typeof PlaybackPlayer>;

export const playbackReportPlaysMin = 0;

export const playbackReportTranscodedMin = 0;

export const playbackReportUnmatchedMin = 0;

export const PlaybackReport = zod.object({
  players: zod.array(PlaybackPlayer).describe("Worst first"),
  plays: zod.int().min(playbackReportPlaysMin),
  plex: zod.boolean().describe("The server is Plex, which gives no reasons"),
  reachable: zod
    .boolean()
    .describe("false while the server's Connect from Node is offline, when nothing is recorded"),
  since: zod.iso
    .datetime({ offset: true })
    .describe("The report covers plays that started at or after this"),
  transcoded: zod.int().min(playbackReportTranscodedMin),
  unmatched: zod
    .int()
    .min(playbackReportUnmatchedMin)
    .describe("Transcoded plays with no snapshot"),
  window: zod.int().min(1).describe("Keep play history for, in seconds"),
});

export type PlaybackReport = zod.input<typeof PlaybackReport>;
export type PlaybackReportOutput = zod.output<typeof PlaybackReport>;

export const PlexServersOutputBody = zod.object({
  servers: zod.array(MediaserversPlexServerView),
});

export type PlexServersOutputBody = zod.input<typeof PlexServersOutputBody>;
export type PlexServersOutputBodyOutput = zod.output<typeof PlexServersOutputBody>;

export const Problem = zod.object({
  code: zod.string(),
  detail: zod.string().exactOptional(),
  errors: zod.array(FieldError).exactOptional(),
  status: zod.int(),
  title: zod.string(),
});

export type Problem = zod.input<typeof Problem>;
export type ProblemOutput = zod.output<typeof Problem>;

export const ProvidersOutputBody = zod.object({
  providers: zod.array(NotificationsProvider),
});

export type ProvidersOutputBody = zod.input<typeof ProvidersOutputBody>;
export type ProvidersOutputBodyOutput = zod.output<typeof ProvidersOutputBody>;

export const pullInputBodyDestinationIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const PullInputBody = zod.object({
  destinationId: zod.string().regex(pullInputBodyDestinationIdRegExp),
});

export type PullInputBody = zod.input<typeof PullInputBody>;
export type PullInputBodyOutput = zod.output<typeof PullInputBody>;

export const ReachabilityActionView = zod.object({
  kind: zod.enum(["pair-node", "map-ports", "set-up-relay"]),
  label: zod.string(),
  nodeId: zod.uuid().exactOptional(),
});

export type ReachabilityActionView = zod.input<typeof ReachabilityActionView>;
export type ReachabilityActionViewOutput = zod.output<typeof ReachabilityActionView>;

export const ReachabilityAddressStep = zod.object({
  current: zod.string().describe("The Address today; empty while none is set"),
  offer: zod
    .string()
    .exactOptional()
    .describe(
      "The https:// Address to offer once the certificate for the name is valid; absent before",
    ),
});

export type ReachabilityAddressStep = zod.input<typeof ReachabilityAddressStep>;
export type ReachabilityAddressStepOutput = zod.output<typeof ReachabilityAddressStep>;

export const ReachabilityAddressView = zod.object({
  deprecated: zod.boolean().describe("An IPv6 address the Node no longer uses for new connections"),
  temporary: zod
    .boolean()
    .describe("A temporary IPv6 address, which the OS replaces regularly for privacy"),
  value: zod.string().describe("The address and its prefix length"),
});

export type ReachabilityAddressView = zod.input<typeof ReachabilityAddressView>;
export type ReachabilityAddressViewOutput = zod.output<typeof ReachabilityAddressView>;

export const ReachabilityFixID = zod.enum([
  "forward-not-seen",
  "manual-forward",
  "no-gateway",
  "mappable",
  "mappable-plex",
  "cgnat",
  "double-nat",
  "vpn",
  "firewall",
  "firewall-unknown",
  "firewall-docker",
  "bind",
  "bind-program",
  "bind-family",
  "bind-unknown",
  "plain-http",
  "private-address",
  "stale-a",
  "extra-a",
  "private-a",
  "dns-failed",
  "no-a",
  "aaaa-off-origin",
  "prefix-change",
  "aaaa-failed",
  "private-aaaa",
  "broken-aaaa",
  "untested-ipv6",
  "proxy-port",
  "proxy-forward",
  "custom-url",
  "certificate",
  "identity",
  "sign-in-server",
  "sign-in-ui",
  "echo-unconfirmed",
  "not-tested",
  "relay-offline",
  "relay-forward",
  "relay-listen",
  "relay-ipv4",
  "relay-client-address",
  "connection-up",
  "connection-leg",
  "relay-aaaa",
  "bypass6",
  "allowed-networks",
  "turn-on-relay",
  "turn-on-relay-ui",
  "drop-record",
  "aaaa-missing",
  "turn-off-ipv6-enough",
  "aaaa-not-stable",
  "bind-ipv6-port",
  "nat66",
  "open-pinhole",
  "plex-ipv6-off",
  "plex-pass",
  "plex-no-ipv6",
  "plex-temporary",
]);

export type ReachabilityFixID = zod.input<typeof ReachabilityFixID>;
export type ReachabilityFixIDOutput = zod.output<typeof ReachabilityFixID>;

export const ReachabilityFixView = zod.object({
  action: zod
    .union([ReachabilityActionView, zod.null()])
    .describe("The fix's button, null with none"),
  command: zod.string().exactOptional().describe("The firewall command, when the fix carries one"),
  details: zod.string().exactOptional(),
  id: ReachabilityFixID,
  step: zod.string(),
  title: zod.string(),
});

export type ReachabilityFixView = zod.input<typeof ReachabilityFixView>;
export type ReachabilityFixViewOutput = zod.output<typeof ReachabilityFixView>;

export const ReachabilityCard = zod.object({
  exposureId: zod.uuid(),
  fix: ReachabilityFixView,
  kind: zod.enum(["untested", "warn", "fail"]),
  note: zod
    .string()
    .exactOptional()
    .describe("A line under the step while the Origin hop offers IPv6 is enough"),
  subject: zod.string(),
  verdict: zod.enum(["reachable", "fixable", "needs-relay"]),
});

export type ReachabilityCard = zod.input<typeof ReachabilityCard>;
export type ReachabilityCardOutput = zod.output<typeof ReachabilityCard>;

export const ReachabilityChanged = zod.object({
  exposureIds: zod.array(zod.uuid()),
});

export type ReachabilityChanged = zod.input<typeof ReachabilityChanged>;
export type ReachabilityChangedOutput = zod.output<typeof ReachabilityChanged>;

export const ReachabilityCheckID = zod.enum([
  "dns.a",
  "dns.aaaa",
  "origin.bind",
  "origin.firewall",
  "origin.class",
  "outside.connect",
  "outside.connect-back",
  "tls.certificate",
  "identity",
  "http.plain",
  "plex.custom-url",
  "plex.mapping",
  "relay.online",
  "relay.forward",
  "relay.listen",
  "relay.ipv4",
  "relay.client-address",
  "connection.up",
  "connection.leg",
  "dns.bypass6",
  "plex.allowed-networks",
  "origin.class6",
  "origin.pinhole",
  "plex.ipv6",
]);

export type ReachabilityCheckID = zod.input<typeof ReachabilityCheckID>;
export type ReachabilityCheckIDOutput = zod.output<typeof ReachabilityCheckID>;

export const ReachabilityCheckView = zod.object({
  by: zod.string().exactOptional().describe("The Node that saw it"),
  fact: zod.boolean().describe("Shown, never pointing: an overruled local guess or a connect-back"),
  family: zod.enum(["ipv4", "ipv6"]).exactOptional(),
  fix: zod.union([ReachabilityFixView, zod.null()]),
  found: zod.string().exactOptional().describe("What a fact check that doesn't pass found"),
  id: ReachabilityCheckID,
  meaning: zod.string(),
  observed: zod.string().exactOptional(),
  points: zod
    .enum(["reachable", "fixable", "needs-relay"])
    .exactOptional()
    .describe("What a failing or untested result points to"),
  result: zod.enum(["passes", "fails", "not-tested", "not-used", "not-reached"]),
});

export type ReachabilityCheckView = zod.input<typeof ReachabilityCheckView>;
export type ReachabilityCheckViewOutput = zod.output<typeof ReachabilityCheckView>;

export const ReachabilityClassLine = zod.object({
  line: zod.string(),
  name: zod.string(),
  nodeId: zod.uuid(),
});

export type ReachabilityClassLine = zod.input<typeof ReachabilityClassLine>;
export type ReachabilityClassLineOutput = zod.output<typeof ReachabilityClassLine>;

export const ReachabilityCounts = zod.object({
  fix: zod.int().describe("Fixable, resting on a failing check"),
  lookRight: zod.int().describe("Reachable by what SlipStream sees here, not tested from outside"),
  relay: zod.int().describe("Needs a relay"),
  untested: zod.int().describe("Fixable, resting on Not tested"),
  work: zod.int().describe("Reachable and tested from outside"),
});

export type ReachabilityCounts = zod.input<typeof ReachabilityCounts>;
export type ReachabilityCountsOutput = zod.output<typeof ReachabilityCounts>;

export const reachabilityPortChangePublicPortMax = 65535;

export const ReachabilityPortChange = zod.object({
  local: zod
    .string()
    .exactOptional()
    .describe(
      "Where the target Node delivers the port, as host:port; left out, 127.0.0.1 and the public port",
    ),
  publicPort: zod
    .int()
    .min(1)
    .max(reachabilityPortChangePublicPortMax)
    .describe("The port the Relay Node listens on"),
  target: zod.uuid().describe("The Node the Relay Node forwards the port to"),
  transport: zod.enum(["tcp", "udp"]),
});

export type ReachabilityPortChange = zod.input<typeof ReachabilityPortChange>;
export type ReachabilityPortChangeOutput = zod.output<typeof ReachabilityPortChange>;

export const ReachabilityExposureChange = zod.object({
  ipv6Enough: zod
    .boolean()
    .exactOptional()
    .describe("Whether players who connect over IPv6 are enough, so the route needs no IPv4"),
  port: ReachabilityPortChange.exactOptional().describe("A named port's new ports and target"),
  public: zod
    .string()
    .exactOptional()
    .describe("A Media Server's address players outside the home use"),
  relayed: zod.boolean().exactOptional().describe("Whether the route goes through the Relay Node"),
});

export type ReachabilityExposureChange = zod.input<typeof ReachabilityExposureChange>;
export type ReachabilityExposureChangeOutput = zod.output<typeof ReachabilityExposureChange>;

export const ReachabilityPortView = zod.object({
  local: zod.string().describe("Where the target Node delivers the port, as host:port"),
  publicPort: zod.int().describe("The port the Relay Node listens on"),
  target: zod.uuid().describe("The Node the Relay Node forwards the port to"),
  transport: zod.enum(["tcp", "udp"]),
});

export type ReachabilityPortView = zod.input<typeof ReachabilityPortView>;
export type ReachabilityPortViewOutput = zod.output<typeof ReachabilityPortView>;

export const ReachabilityExposureView = zod.object({
  id: zod.uuid(),
  ipv6Enough: zod
    .boolean()
    .describe("Players who connect over IPv6 are enough, so the route needs no IPv4"),
  kind: zod.enum(["ui-portal", "media-server", "named-port"]),
  notice: zod
    .enum(["ipv6-enough-off"])
    .exactOptional()
    .describe(
      "On a write's answer only. ipv6-enough-off: turning Through the Relay Node on turned IPv6 is enough off",
    ),
  port: zod
    .union([ReachabilityPortView, zod.null()])
    .describe("Null unless the kind is named-port"),
  public: zod
    .string()
    .describe(
      "The address players outside the home use; the UI and portal's is Address, and a named port has none",
    ),
  relayed: zod.boolean().describe("The route goes through the Relay Node, always for a named port"),
  subject: zod
    .string()
    .describe("SlipStream UI and portal, the Media Server's name, or the named port"),
});

export type ReachabilityExposureView = zod.input<typeof ReachabilityExposureView>;
export type ReachabilityExposureViewOutput = zod.output<typeof ReachabilityExposureView>;

export const ReachabilityFactID = zod.enum([
  "split-horizon",
  "tested-through-proxy",
  "proxy-leg",
  "sign-in-page",
  "ipv6-viewers-direct",
  "ipv6-skips-proxy",
  "address-churn",
  "tester-away",
  "same-network",
  "at-address",
  "serves-it",
  "tester-dns",
  "claim-contradicted",
  "link-unconfirmed",
  "plex-relay-quality",
  "plex-mapping",
  "plex-tested",
  "other-program",
  "own-bind",
  "echo-through-program",
  "echo-own-stream",
  "echo-tester-address",
  "echo-source",
  "class",
  "class-from-reaching",
  "mapping-permanent",
  "stun-varies-port",
  "stun-varies-address",
  "firewalld-partial",
  "connect-back",
  "cloudflare",
  "ttl",
  "relay-mismatched",
  "nptv6",
  "nat66-upstream",
  "class6-unchecked",
  "no-public6",
  "tester-skip6",
  "ipv6-enough-offer",
  "cut-off.no-ipv6",
  "cut-off.members",
  "plex-ipv6-port",
  "server-ipv6-off",
]);

export type ReachabilityFactID = zod.input<typeof ReachabilityFactID>;
export type ReachabilityFactIDOutput = zod.output<typeof ReachabilityFactID>;

export const ReachabilityFactView = zod.object({
  id: ReachabilityFactID,
  text: zod.string(),
});

export type ReachabilityFactView = zod.input<typeof ReachabilityFactView>;
export type ReachabilityFactViewOutput = zod.output<typeof ReachabilityFactView>;

export const ReachabilityGatewayView = zod.object({
  address: zod.string().exactOptional().describe("The IPv4 router, absent with none"),
  address6: zod.string().exactOptional().describe("The IPv6 router, absent with none"),
  protocols6: zod
    .array(zod.enum(["pcp", "igd2"]))
    .describe("The protocols the IPv6 router answers for opening ports in its firewall"),
  wan: zod
    .string()
    .exactOptional()
    .describe("The address the router says it has on the internet, empty when it said none"),
});

export type ReachabilityGatewayView = zod.input<typeof ReachabilityGatewayView>;
export type ReachabilityGatewayViewOutput = zod.output<typeof ReachabilityGatewayView>;

export const ReachabilityHopView = zod.object({
  checks: zod.array(ReachabilityCheckView),
  facts: zod.array(ReachabilityFactView),
  kind: zod.enum(["player", "dns", "proxy", "relay", "tls", "node-link", "origin", "media-server"]),
  worst: zod.enum(["passes", "fails", "not-tested", "not-used", "not-reached"]),
});

export type ReachabilityHopView = zod.input<typeof ReachabilityHopView>;
export type ReachabilityHopViewOutput = zod.output<typeof ReachabilityHopView>;

export const ReachabilityIfaceView = zod.object({
  addresses: zod.array(ReachabilityAddressView),
  name: zod.string(),
  tunnel: zod.boolean(),
});

export type ReachabilityIfaceView = zod.input<typeof ReachabilityIfaceView>;
export type ReachabilityIfaceViewOutput = zod.output<typeof ReachabilityIfaceView>;

export const ReachabilityIpv6EnoughView = zod.object({
  cutOff: zod
    .array(zod.string())
    .describe(
      "The confirm dialog's lines: who can't connect with the switch on, from the last check; empty turns it on with no dialog",
    ),
  on: zod.boolean(),
  relayed: zod
    .boolean()
    .describe("The route goes through the Relay Node, so the switch is disabled"),
  relayedNote: zod.string().exactOptional().describe("Why the switch is disabled, while relayed"),
});

export type ReachabilityIpv6EnoughView = zod.input<typeof ReachabilityIpv6EnoughView>;
export type ReachabilityIpv6EnoughViewOutput = zod.output<typeof ReachabilityIpv6EnoughView>;

export const ReachabilityNodeName = zod.object({
  name: zod.string(),
  nodeId: zod.uuid(),
});

export type ReachabilityNodeName = zod.input<typeof ReachabilityNodeName>;
export type ReachabilityNodeNameOutput = zod.output<typeof ReachabilityNodeName>;

export const ReachabilityLastRun = zod.object({
  at: zod.iso.datetime({ offset: true }),
  testers: zod.array(ReachabilityNodeName),
});

export type ReachabilityLastRun = zod.input<typeof ReachabilityLastRun>;
export type ReachabilityLastRunOutput = zod.output<typeof ReachabilityLastRun>;

export const ReachabilityListenView = zod.object({
  ipv4: zod.enum(["unknown", "yes", "no"]),
  ipv6: zod.enum(["unknown", "yes", "no"]),
  loopback: zod.boolean(),
  port: zod.int(),
  program: zod.string().describe("Empty when SlipStream couldn't see the owner"),
});

export type ReachabilityListenView = zod.input<typeof ReachabilityListenView>;
export type ReachabilityListenViewOutput = zod.output<typeof ReachabilityListenView>;

export const ReachabilityMappingView = zod.object({
  addr: zod
    .string()
    .exactOptional()
    .describe("The address the IPv6 router opened its firewall to, absent for IPv4"),
  expires: zod.iso.datetime({ offset: true }).nullable(),
  external: zod.int(),
  family: zod.enum(["ipv4", "ipv6"]),
  internal: zod.int(),
  permanent: zod.boolean().describe("The router took the mapping only with no expiry"),
});

export type ReachabilityMappingView = zod.input<typeof ReachabilityMappingView>;
export type ReachabilityMappingViewOutput = zod.output<typeof ReachabilityMappingView>;

export const ReachabilitySeenRecord = zod.object({
  relay: zod.boolean().describe("The address is the Relay Node's"),
  ttlSeconds: zod.int().describe("0 when the lookup didn't report one"),
  type: zod.enum(["a", "aaaa", "caa"]),
  value: zod.string(),
});

export type ReachabilitySeenRecord = zod.input<typeof ReachabilitySeenRecord>;
export type ReachabilitySeenRecordOutput = zod.output<typeof ReachabilitySeenRecord>;

export const ReachabilityRelayAddrs = zod.object({
  a: zod.string().describe("The Relay Node's public IPv4 address"),
  aaaa: zod
    .string()
    .describe(
      "Its global IPv6 address; empty when it has none, and the name then needs no AAAA record",
    ),
});

export type ReachabilityRelayAddrs = zod.input<typeof ReachabilityRelayAddrs>;
export type ReachabilityRelayAddrsOutput = zod.output<typeof ReachabilityRelayAddrs>;

export const ReachabilityNameCheck = zod.object({
  name: zod.string(),
  problem: zod
    .string()
    .exactOptional()
    .describe(
      "Why the Relay Node's lookup of the name failed and when it looks again; absent when the lookup worked, and verdict then says what the records lack",
    ),
  seen: zod.array(ReachabilitySeenRecord).describe("What the Relay Node's lookup found"),
  until: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe(
      "When the last address that isn't the Relay Node's expires from caches; absent with none",
    ),
  verdict: zod.enum(["only", "missing", "mixed", "aaaa-elsewhere", "cloudflare", "caa"]),
  want: ReachabilityRelayAddrs.describe("The records the name needs"),
});

export type ReachabilityNameCheck = zod.input<typeof ReachabilityNameCheck>;
export type ReachabilityNameCheckOutput = zod.output<typeof ReachabilityNameCheck>;

export const reachabilityNewExposurePublicPortMax = 65535;

export const ReachabilityNewExposure = zod.object({
  kind: zod.enum(["ui-portal", "media-server", "named-port"]),
  local: zod
    .string()
    .exactOptional()
    .describe(
      "Where the target Node delivers the port, as host:port, for kind named-port; left out, 127.0.0.1 and the public port",
    ),
  public: zod
    .string()
    .exactOptional()
    .describe("The address players outside the home use, for kind media-server"),
  publicPort: zod
    .int()
    .min(1)
    .max(reachabilityNewExposurePublicPortMax)
    .exactOptional()
    .describe("The port the Relay Node listens on, for kind named-port"),
  serverId: zod.uuid().exactOptional().describe("The Media Server, for kind media-server"),
  target: zod
    .uuid()
    .exactOptional()
    .describe("The Node the Relay Node forwards the port to, for kind named-port"),
  transport: zod.enum(["tcp", "udp"]).exactOptional().describe("For kind named-port"),
});

export type ReachabilityNewExposure = zod.input<typeof ReachabilityNewExposure>;
export type ReachabilityNewExposureOutput = zod.output<typeof ReachabilityNewExposure>;

export const ReachabilityRuleView = zod.object({
  family: zod.enum(["ipv4", "ipv6"]),
  policy: zod.enum(["unknown", "allows", "blocks"]),
  port: zod.int(),
});

export type ReachabilityRuleView = zod.input<typeof ReachabilityRuleView>;
export type ReachabilityRuleViewOutput = zod.output<typeof ReachabilityRuleView>;

export const ReachabilityNodeNetwork = zod.object({
  class6: zod
    .enum(["none", "local-only", "global6", "nptv6", "nat66", "nat66-upstream"])
    .exactOptional()
    .describe("The Node's IPv6 class; absent while unknown"),
  firewall: zod.array(ReachabilityRuleView),
  gateway: zod
    .union([ReachabilityGatewayView, zod.null()])
    .describe("Null when no router was asked"),
  interfaces: zod.array(ReachabilityIfaceView),
  line: zod.string().describe("The Node's class, in no signal color"),
  listeners: zod.array(ReachabilityListenView),
  mappings: zod.array(ReachabilityMappingView),
  name: zod.string(),
  nodeId: zod.uuid(),
  now: zod
    .boolean()
    .describe("Read on opening; false is the last stored look, for a Node that is away"),
  observedAt: zod.iso.datetime({ offset: true }).nullable(),
  picked6: zod
    .string()
    .exactOptional()
    .describe(
      "The Stable IPv6 address field's hint naming the address SlipStream picked; absent with no pick",
    ),
});

export type ReachabilityNodeNetwork = zod.input<typeof ReachabilityNodeNetwork>;
export type ReachabilityNodeNetworkOutput = zod.output<typeof ReachabilityNodeNetwork>;

export const ReachabilityPlexStep = zod.object({
  exposure: zod.uuid(),
  listed: zod.boolean().describe("Plex lists every one of them"),
  server: zod.string().describe("The Plex server's name"),
  urls: zod
    .array(zod.string())
    .describe("The Relay Node's URLs for Plex's custom server access URLs, IPv4 first"),
  writes: zod
    .boolean()
    .describe("SlipStream can add them itself; false shows the value to add by hand"),
});

export type ReachabilityPlexStep = zod.input<typeof ReachabilityPlexStep>;
export type ReachabilityPlexStepOutput = zod.output<typeof ReachabilityPlexStep>;

export const ReachabilityPlexURLs = zod.object({
  manual: zod
    .array(zod.string())
    .describe("What to add in Plex by hand while SlipStream can't write it; empty once it wrote"),
  wrote: zod.boolean().describe("SlipStream added the URLs to Plex"),
});

export type ReachabilityPlexURLs = zod.input<typeof ReachabilityPlexURLs>;
export type ReachabilityPlexURLsOutput = zod.output<typeof ReachabilityPlexURLs>;

export const ReachabilityRelayCandidate = zod.object({
  caveats: zod
    .array(zod.string())
    .describe("Sentences on what limits it as a Relay Node, such as needing someone signed in"),
  name: zod.string(),
  nodeId: zod.uuid(),
  public4: zod.string().describe("Its public IPv4 address"),
});

export type ReachabilityRelayCandidate = zod.input<typeof ReachabilityRelayCandidate>;
export type ReachabilityRelayCandidateOutput = zod.output<typeof ReachabilityRelayCandidate>;

export const ReachabilityRelayExposure = zod.object({
  id: zod.uuid(),
  ipv6Enough: zod.boolean(),
  kind: zod.enum(["ui-portal", "media-server", "named-port"]),
  label: zod.string(),
  needsRelay: zod
    .boolean()
    .describe(
      "Its last verdict is Needs a relay, so the step ticks it unless IPv6 is enough is on",
    ),
  port: zod
    .union([ReachabilityPortView, zod.null()])
    .describe("Null unless the kind is named-port"),
  relayed: zod.boolean(),
});

export type ReachabilityRelayExposure = zod.input<typeof ReachabilityRelayExposure>;
export type ReachabilityRelayExposureOutput = zod.output<typeof ReachabilityRelayExposure>;

export const ReachabilityRelayListener = zod.object({
  bound: zod.boolean(),
  family: zod.enum(["ipv4", "ipv6"]),
  forward: zod.uuid().describe("The route the port is for"),
  problem: zod
    .string()
    .exactOptional()
    .describe("Why the Relay Node couldn't listen and what to do; absent while it listens"),
});

export type ReachabilityRelayListener = zod.input<typeof ReachabilityRelayListener>;
export type ReachabilityRelayListenerOutput = zod.output<typeof ReachabilityRelayListener>;

export const ReachabilityRelaySeat = zod.object({
  global6: zod.string().describe("Its global IPv6 address; empty when it has none"),
  name: zod.string(),
  nodeId: zod.uuid(),
  public4: zod.string().describe("Its public IPv4 address; empty when it has none"),
  standing: zod.enum(["online", "reconnecting", "offline", "lapsed", "mismatched"]),
});

export type ReachabilityRelaySeat = zod.input<typeof ReachabilityRelaySeat>;
export type ReachabilityRelaySeatOutput = zod.output<typeof ReachabilityRelaySeat>;

export const ReachabilityStatusPart = zod.object({
  exposureId: zod.uuid().exactOptional().describe("The route the part is about, which it links to"),
  text: zod.string(),
  tone: zod.enum(["ok", "neutral", "warn", "fail"]),
});

export type ReachabilityStatusPart = zod.input<typeof ReachabilityStatusPart>;
export type ReachabilityStatusPartOutput = zod.output<typeof ReachabilityStatusPart>;

export const ReachabilityStatus = zod.object({
  counts: ReachabilityCounts,
  parts: zod
    .array(ReachabilityStatusPart)
    .describe("The status sentence's parts, joined with · on screen"),
});

export type ReachabilityStatus = zod.input<typeof ReachabilityStatus>;
export type ReachabilityStatusOutput = zod.output<typeof ReachabilityStatus>;

export const ReachabilityRelaySetup = zod.object({
  address: ReachabilityAddressStep,
  candidates: zod
    .array(ReachabilityRelayCandidate)
    .describe("Paired Nodes with a public IPv4 address"),
  dns: zod
    .union([ReachabilityNameCheck, zod.null()])
    .describe("The certificate name looked up from the Relay Node; null while no name is set"),
  draining: zod
    .union([ReachabilityRelaySeat, zod.null()])
    .describe("The old Relay Node while a move is pending; null without one"),
  exposures: zod
    .array(ReachabilityRelayExposure)
    .describe("Everything set up for use away from home"),
  holder: zod
    .union([ReachabilityRelaySeat, zod.null()])
    .describe("The Node with the Relaying Role; null while no Node has it"),
  lead: zod
    .enum(["join-code", "node-address"])
    .describe(
      "How the server step offers to pair a new server: join-code when the Controller's network is open, node-address otherwise",
    ),
  listeners: zod
    .array(ReachabilityRelayListener)
    .describe("Each public port of the Relay Node per address family"),
  plex: zod.array(ReachabilityPlexStep).describe("One entry per relayed Plex server"),
  recheckMs: zod.int().describe("How often to read this again while the DNS step is open"),
  status: ReachabilityStatus.describe("Remote access's status sentence"),
});

export type ReachabilityRelaySetup = zod.input<typeof ReachabilityRelaySetup>;
export type ReachabilityRelaySetupOutput = zod.output<typeof ReachabilityRelaySetup>;

export const ReachabilityRoute = zod.object({
  card: zod.enum(["none", "untested", "warn", "fail"]),
  checked: zod.boolean().describe("False until the first check of this route finished"),
  exposure: ReachabilityExposureView,
  families: zod.string().exactOptional().describe("The families the route offers, as its tag"),
  familiesDefinition: zod.string().exactOptional().describe("The tag's definition, for IPv6 only"),
  fix: zod
    .union([ReachabilityFixView, zod.null()])
    .describe("The step that fixes the deciding check, null with none"),
  folded: zod.boolean().describe("Reachable and tested: the route shows as one line"),
  hops: zod.array(ReachabilityHopView),
  ipv6Enough: ReachabilityIpv6EnoughView.exactOptional().describe(
    "The route menu's IPv6 is enough; absent on a named port and a route through the Admin's own proxy",
  ),
  judgedAt: zod.iso.datetime({ offset: true }).nullable(),
  route: zod.enum(["direct", "own-proxy", "through-relay", "unplaced"]).exactOptional(),
  skipped: zod
    .string()
    .nullable()
    .describe(
      "Why the route wasn't checked since its last result, null while the Node that serves it is online",
    ),
  tested: zod.boolean().describe("Every offered family was tested from outside"),
  testedBy: zod.string().exactOptional(),
  verdict: zod.enum(["reachable", "fixable", "needs-relay"]).exactOptional(),
});

export type ReachabilityRoute = zod.input<typeof ReachabilityRoute>;
export type ReachabilityRouteOutput = zod.output<typeof ReachabilityRoute>;

export const ReachabilitySuggestionView = zod.object({
  addressPrivate: zod
    .boolean()
    .describe("The UI and portal has no Address outsiders can use: set one first"),
  kind: zod.enum(["ui-portal", "media-server"]),
  public: zod.string().describe("The prefilled public address, empty when none is known"),
  serverId: zod.uuid().exactOptional(),
  subject: zod.string(),
});

export type ReachabilitySuggestionView = zod.input<typeof ReachabilitySuggestionView>;
export type ReachabilitySuggestionViewOutput = zod.output<typeof ReachabilitySuggestionView>;

export const ReachabilityRemoteAccess = zod.object({
  card: zod
    .union([ReachabilityCard, zod.null()])
    .describe("The one recommendation, null when every route works and was tested"),
  lastRun: zod.union([ReachabilityLastRun, zod.null()]).describe("Null before the first check"),
  nodes: zod
    .array(ReachabilityClassLine)
    .describe("One line per Node, the Controller first; empty while nothing is set up"),
  nothingWanted: zod
    .boolean()
    .describe("Nothing is set up for use away from home: the page shows its Empty state"),
  routes: zod.array(ReachabilityRoute),
  status: ReachabilityStatus,
  suggestions: zod.array(ReachabilitySuggestionView),
});

export type ReachabilityRemoteAccess = zod.input<typeof ReachabilityRemoteAccess>;
export type ReachabilityRemoteAccessOutput = zod.output<typeof ReachabilityRemoteAccess>;

export const ReachabilityRunStarted = zod.object({
  runId: zod.int().describe("The Scheduled task run the routes were queued in"),
});

export type ReachabilityRunStarted = zod.input<typeof ReachabilityRunStarted>;
export type ReachabilityRunStartedOutput = zod.output<typeof ReachabilityRunStarted>;

export const ReachabilitySettingsBody = zod.object({
  settings: zod.array(SettingField),
});

export type ReachabilitySettingsBody = zod.input<typeof ReachabilitySettingsBody>;
export type ReachabilitySettingsBodyOutput = zod.output<typeof ReachabilitySettingsBody>;

export const ReachabilitySettingsValues = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type ReachabilitySettingsValues = zod.input<typeof ReachabilitySettingsValues>;
export type ReachabilitySettingsValuesOutput = zod.output<typeof ReachabilitySettingsValues>;

export const ReconcilingChanged = zod.object({});

export type ReconcilingChanged = zod.input<typeof ReconcilingChanged>;
export type ReconcilingChangedOutput = zod.output<typeof ReconcilingChanged>;

export const reconcilingForgetRequestIdsMax = 1000;

export const ReconcilingForgetRequest = zod.object({
  found: zod
    .enum(["not_looked", "no_files", "files"])
    .exactOptional()
    .describe("With no ids, how the group's files were found; left out, any"),
  ids: zod
    .array(zod.string())
    .max(reconcilingForgetRequestIdsMax)
    .nullish()
    .describe("The torrents; left out, every torrent in the group reason and found name"),
  reason: zod
    .enum(["not_held", "conflict"])
    .exactOptional()
    .describe("With no ids, the group's reason; left out, any"),
});

export type ReconcilingForgetRequest = zod.input<typeof ReconcilingForgetRequest>;
export type ReconcilingForgetRequestOutput = zod.output<typeof ReconcilingForgetRequest>;

export const reconcilingGroupCountMin = 0;

export const ReconcilingGroup = zod.object({
  count: zod.int().min(reconcilingGroupCountMin),
  found: zod.enum(["not_looked", "no_files", "files"]).describe("What its Node found of its files"),
  reason: zod
    .enum(["not_held", "conflict"])
    .describe(
      "not_held: recorded, and no Node reported it after the restore. conflict: two Nodes hold it and both keep it",
    ),
});

export type ReconcilingGroup = zod.input<typeof ReconcilingGroup>;
export type ReconcilingGroupOutput = zod.output<typeof ReconcilingGroup>;

export const reconcilingNodeRowHeldMin = 0;

export const ReconcilingNodeRow = zod.object({
  adopted: zod.boolean().describe("Whether its torrents were matched with the library"),
  continued: zod
    .boolean()
    .describe(
      "Whether Reconciling stopped waiting on it. It still keeps every torrent until SlipStream has matched its list of torrents with the library",
    ),
  granted: zod
    .string()
    .nullable()
    .describe(
      "The line naming the Downloading Role its adoption gave it, such as vps-relay now has the Downloading Role for the 1,240 torrents it reported; null when it got none",
    ),
  held: zod.int().min(reconcilingNodeRowHeldMin).describe("How many torrents its list held"),
  id: zod.uuid(),
  link: zod
    .enum(["in-step", "reconnecting", "offline", "lapsed", "mismatched"])
    .describe(
      "Its connection to this Controller. A Node on a new machine that stays offline may still be paired with the old Controller",
    ),
  linkSince: zod.iso.datetime({ offset: true }).describe("When its connection last changed"),
  name: zod.string(),
  refused: zod
    .string()
    .nullable()
    .describe(
      "Why SlipStream refused its list of torrents; null when it didn't. It keeps every torrent until SlipStream has matched its list of torrents with the library",
    ),
  reported: zod.boolean().describe("Whether every page of its list of torrents is in"),
  since: zod.iso.datetime({ offset: true }).describe("When Reconciling began waiting on it"),
});

export type ReconcilingNodeRow = zod.input<typeof ReconcilingNodeRow>;
export type ReconcilingNodeRowOutput = zod.output<typeof ReconcilingNodeRow>;

export const ReconcilingRestore = zod.object({
  backup: zod.string().describe("The Backup's name"),
  newMachine: zod
    .boolean()
    .describe("Whether the Backup was restored on a machine other than the one that took it"),
  rehome: zod.boolean().describe("Whether the old Controller's folders still need finding"),
  startedAt: zod.iso.datetime({ offset: true }).describe("When Reconciling began"),
  takenAt: zod.iso.datetime({ offset: true }).describe("When the Backup was taken"),
});

export type ReconcilingRestore = zod.input<typeof ReconcilingRestore>;
export type ReconcilingRestoreOutput = zod.output<typeof ReconcilingRestore>;

export const ReconcilingRootRow = zod.object({
  continued: zod.boolean().describe("Whether Reconciling stopped waiting on its scan"),
  id: zod.uuid(),
  label: zod
    .string()
    .describe("The root as a person reads it, such as Movies library root on Media server"),
  saved: zod
    .boolean()
    .describe(
      "Whether the re-home step saved it. A root not saved waits for its folder, and no scan reads it",
    ),
  scanned: zod.boolean().describe("Whether a scan finished since it was saved"),
});

export type ReconcilingRootRow = zod.input<typeof ReconcilingRootRow>;
export type ReconcilingRootRowOutput = zod.output<typeof ReconcilingRootRow>;

export const ReconcilingUnknown = zod.object({
  address: zod.string().describe("The address it connected from"),
  arch: zod.string(),
  at: zod.iso.datetime({ offset: true }).describe("When it last tried to connect"),
  fingerprint: zod.string().describe("Its node key's fingerprint"),
  os: zod.string(),
});

export type ReconcilingUnknown = zod.input<typeof ReconcilingUnknown>;
export type ReconcilingUnknownOutput = zod.output<typeof ReconcilingUnknown>;

export const ReconcilingPage = zod.object({
  nodes: zod
    .array(ReconcilingNodeRow)
    .describe("Each Node Reconciling waits on, or whose adoption gave it the Downloading Role"),
  restore: zod
    .union([ReconcilingRestore, zod.null()])
    .describe(
      "The restore Reconciling runs for; null outside one, when the page lists only the Nodes that keep their torrents",
    ),
  review: zod
    .array(ReconcilingGroup)
    .describe("The review list's groups, with how many torrents each holds"),
  roots: zod.array(ReconcilingRootRow).describe("Each library root Reconciling waits on"),
  unknown: zod
    .array(ReconcilingUnknown)
    .describe(
      "Nodes not in this Backup that tried to connect lately, newest last; empty outside a restore",
    ),
});

export type ReconcilingPage = zod.input<typeof ReconcilingPage>;
export type ReconcilingPageOutput = zod.output<typeof ReconcilingPage>;

export const reconcilingReaddRequestIdsMax = 1000;

export const ReconcilingReaddRequest = zod.object({
  found: zod
    .enum(["not_looked", "no_files", "files"])
    .exactOptional()
    .describe("With no ids, how the group's files were found; left out, any"),
  ids: zod
    .array(zod.string())
    .max(reconcilingReaddRequestIdsMax)
    .nullish()
    .describe("The torrents; left out, every torrent in the group reason and found name"),
  nodeId: zod
    .uuid()
    .exactOptional()
    .describe("The Node to re-add them on; left out, each on the Node it was recorded on"),
  reason: zod
    .enum(["not_held", "conflict"])
    .exactOptional()
    .describe("With no ids, the group's reason; left out, any"),
});

export type ReconcilingReaddRequest = zod.input<typeof ReconcilingReaddRequest>;
export type ReconcilingReaddRequestOutput = zod.output<typeof ReconcilingReaddRequest>;

export const reconcilingSaveRootForgetMin = 0;

export const reconcilingSaveRootPathMax = 4096;

export const ReconcilingSaveRoot = zod.object({
  forget: zod
    .int()
    .min(reconcilingSaveRootForgetMin)
    .exactOptional()
    .describe(
      "The missing file count the Admin confirmed, for Save anyway: those files are forgotten",
    ),
  nodeId: zod
    .uuid()
    .exactOptional()
    .describe("The Storage Node whose disk holds it now; left out, its Node"),
  path: zod
    .string()
    .max(reconcilingSaveRootPathMax)
    .exactOptional()
    .describe("The folder that holds it now, in its Node's path style; left out, its folder"),
  rootId: zod.uuid(),
});

export type ReconcilingSaveRoot = zod.input<typeof ReconcilingSaveRoot>;
export type ReconcilingSaveRootOutput = zod.output<typeof ReconcilingSaveRoot>;

export const reconcilingRehomeRequestRootsMax = 1000;

export const ReconcilingRehomeRequest = zod.object({
  done: zod
    .boolean()
    .describe(
      "Whether this ends the step, so SlipStream stops waiting for the old Controller's folders",
    ),
  roots: zod
    .array(ReconcilingSaveRoot)
    .max(reconcilingRehomeRequestRootsMax)
    .describe(
      "Each library root to save. A root left out stays for later: no scan reads it and Reconciling waits on it",
    ),
});

export type ReconcilingRehomeRequest = zod.input<typeof ReconcilingRehomeRequest>;
export type ReconcilingRehomeRequestOutput = zod.output<typeof ReconcilingRehomeRequest>;

export const ReconcilingSavedRoot = zod.object({
  missing: zod
    .int()
    .nullable()
    .describe(
      "How many recorded files aren't at the place, when that is why. Send it as forget to save anyway",
    ),
  refused: zod
    .string()
    .nullable()
    .describe("Why the root edit refused it, null once it is saved and its scan starts"),
  rootId: zod.uuid(),
});

export type ReconcilingSavedRoot = zod.input<typeof ReconcilingSavedRoot>;
export type ReconcilingSavedRootOutput = zod.output<typeof ReconcilingSavedRoot>;

export const ReconcilingRehomed = zod.object({
  roots: zod.array(ReconcilingSavedRoot).describe("How each root's save went, in the order asked"),
});

export type ReconcilingRehomed = zod.input<typeof ReconcilingRehomed>;
export type ReconcilingRehomedOutput = zod.output<typeof ReconcilingRehomed>;

export const ReconcilingReviewed = zod.object({
  found: zod.enum(["not_looked", "no_files", "files"]),
  id: zod.uuid(),
  name: zod.string(),
  nodeId: zod.uuid().describe("The Node it was recorded on"),
  readd: zod
    .uuid()
    .nullable()
    .describe("The Node Re-add puts it on once Reconciling finishes; null until Re-add is pressed"),
  reason: zod.enum(["not_held", "conflict"]),
  since: zod.iso.datetime({ offset: true }).describe("When it joined the review list"),
});

export type ReconcilingReviewed = zod.input<typeof ReconcilingReviewed>;
export type ReconcilingReviewedOutput = zod.output<typeof ReconcilingReviewed>;

export const ReconcilingReviewPage = zod.object({
  next: zod
    .string()
    .nullable()
    .describe(
      "The after of the next page; null on the last page. Rows added or removed meanwhile never move it",
    ),
  torrents: zod.array(ReconcilingReviewed),
});

export type ReconcilingReviewPage = zod.input<typeof ReconcilingReviewPage>;
export type ReconcilingReviewPageOutput = zod.output<typeof ReconcilingReviewPage>;

export const rehomeRootInputBodyForgetMin = 0;

export const rehomeRootInputBodyPathMax = 4096;

export const RehomeRootInputBody = zod.object({
  forget: zod
    .int()
    .min(rehomeRootInputBodyForgetMin)
    .exactOptional()
    .describe(
      "The missing file count the Admin confirmed from a rehome_missing response: those files are forgotten, so their episodes or movies show as missing and SlipStream searches for them again. A different count is refused with rehome_missing again",
    ),
  nodeId: zod
    .uuid()
    .exactOptional()
    .describe("The Storage Node whose disk holds it now; left out, its Node"),
  path: zod
    .string()
    .max(rehomeRootInputBodyPathMax)
    .exactOptional()
    .describe("The folder that holds it now, in its Node's path style; left out, its folder"),
});

export type RehomeRootInputBody = zod.input<typeof RehomeRootInputBody>;
export type RehomeRootInputBodyOutput = zod.output<typeof RehomeRootInputBody>;

export const RelayingForward = zod.object({
  exposure: zod.uuid(),
  inBps: zod.int().describe("Bytes per second from players, now"),
  label: zod.string().describe("The route's name, as Remote access shows it"),
  open: zod.int().describe("Connections open now"),
  outBps: zod.int().describe("Bytes per second to players, now"),
  publicPort: zod.int(),
  target: zod.uuid().describe("The Node it forwards to"),
  transport: zod.enum(["tcp", "udp"]),
});

export type RelayingForward = zod.input<typeof RelayingForward>;
export type RelayingForwardOutput = zod.output<typeof RelayingForward>;

export const RelayingListener = zod.object({
  bound: zod.boolean(),
  family: zod.enum(["ipv4", "ipv6"]),
  problem: zod
    .string()
    .exactOptional()
    .describe("Why it couldn't listen and what to do; absent while it listens"),
  publicPort: zod.int(),
  transport: zod.enum(["tcp", "udp"]),
});

export type RelayingListener = zod.input<typeof RelayingListener>;
export type RelayingListenerOutput = zod.output<typeof RelayingListener>;

export const RelayingMove = zod.object({
  from: zod.uuid().describe("The old Relay Node, which keeps forwarding until the move ends"),
  since: zod.iso.datetime({ offset: true }),
  to: zod
    .uuid()
    .exactOptional()
    .describe(
      "The new Relay Node; absent when the Relaying Role was taken off with no other Node given it",
    ),
  waitingOn: zod
    .array(zod.enum(["dns", "plex"]))
    .describe(
      "What the move still waits on: dns until DNS names only the new Relay Node, plex until plex.tv lists its URL",
    ),
});

export type RelayingMove = zod.input<typeof RelayingMove>;
export type RelayingMoveOutput = zod.output<typeof RelayingMove>;

export const RelayingTraffic = zod.object({
  in: zod.int().describe("Bytes from players"),
  out: zod.int().describe("Bytes to players"),
});

export type RelayingTraffic = zod.input<typeof RelayingTraffic>;
export type RelayingTrafficOutput = zod.output<typeof RelayingTraffic>;

export const RelayingRelay = zod.object({
  forwards: zod.array(RelayingForward).describe("Each route the Relay Node forwards"),
  last30: RelayingTraffic.describe("Bytes through it in the last 30 UTC days"),
  listeners: zod.array(RelayingListener).describe("Each public port per address family"),
  month: RelayingTraffic.describe("Bytes through it this UTC calendar month"),
  move: RelayingMove.exactOptional().describe(
    "The pending move off this Relay Node or onto it; absent without one",
  ),
});

export type RelayingRelay = zod.input<typeof RelayingRelay>;
export type RelayingRelayOutput = zod.output<typeof RelayingRelay>;

export const RenameInputBody = zod.object({
  works: zod.array(FilesConfirmedWork).min(1).describe("Each Work to rename as its plan showed"),
});

export type RenameInputBody = zod.input<typeof RenameInputBody>;
export type RenameInputBodyOutput = zod.output<typeof RenameInputBody>;

export const renameTrackerInputBodyNameMax = 100;

export const RenameTrackerInputBody = zod.object({
  name: zod.string().min(1).max(renameTrackerInputBodyNameMax),
});

export type RenameTrackerInputBody = zod.input<typeof RenameTrackerInputBody>;
export type RenameTrackerInputBodyOutput = zod.output<typeof RenameTrackerInputBody>;

export const replaceInputBodyDeleteOlderDefault = true;

export const ReplaceInputBody = zod.object({
  deleteOlder: zod
    .boolean()
    .default(replaceInputBodyDeleteOlderDefault)
    .describe(
      "Delete every older Backup, copies included, once the Backup of the new passphrase passes its check",
    ),
});

export type ReplaceInputBody = zod.input<typeof ReplaceInputBody>;
export type ReplaceInputBodyOutput = zod.output<typeof ReplaceInputBody>;

export const requestsTypeCountUsedMin = 0;

export const RequestsTypeCount = zod.object({
  contentType: zod.string(),
  used: zod.int().min(requestsTypeCountUsedMin),
});

export type RequestsTypeCount = zod.input<typeof RequestsTypeCount>;
export type RequestsTypeCountOutput = zod.output<typeof RequestsTypeCount>;

export const requestsAccountUseTotalMin = 0;

export const RequestsAccountUse = zod.object({
  accountId: zod.uuid(),
  total: zod
    .int()
    .min(requestsAccountUseTotalMin)
    .describe("Requests this week that were approved automatically, across every Content Type"),
  types: zod.array(RequestsTypeCount),
});

export type RequestsAccountUse = zod.input<typeof RequestsAccountUse>;
export type RequestsAccountUseOutput = zod.output<typeof RequestsAccountUse>;

export const requestsViewCountsAvailableMin = 0;

export const requestsViewCountsDelayedMin = 0;

export const requestsViewCountsDeniedMin = 0;

export const requestsViewCountsInProgressMin = 0;

export const requestsViewCountsPendingMin = 0;

export const RequestsViewCounts = zod.object({
  available: zod.int().min(requestsViewCountsAvailableMin),
  delayed: zod
    .int()
    .min(requestsViewCountsDelayedMin)
    .describe("The In progress Requests that are Delayed"),
  denied: zod.int().min(requestsViewCountsDeniedMin),
  inProgress: zod.int().min(requestsViewCountsInProgressMin),
  pending: zod.int().min(requestsViewCountsPendingMin),
});

export type RequestsViewCounts = zod.input<typeof RequestsViewCounts>;
export type RequestsViewCountsOutput = zod.output<typeof RequestsViewCounts>;

export const requestsProgressDoneMin = 0;

export const requestsProgressTotalMin = 0;

export const RequestsProgress = zod.object({
  done: zod.int().min(requestsProgressDoneMin).describe("Bytes downloaded, as last recorded"),
  total: zod.int().min(requestsProgressTotalMin),
});

export type RequestsProgress = zod.input<typeof RequestsProgress>;
export type RequestsProgressOutput = zod.output<typeof RequestsProgress>;

export const RequestsLevelStage = zod.object({
  key: zod.string(),
  label: zod.string(),
  progress: zod
    .union([RequestsProgress, zod.null()])
    .describe("Summed over the level's downloads; null while none downloads"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
});

export type RequestsLevelStage = zod.input<typeof RequestsLevelStage>;
export type RequestsLevelStageOutput = zod.output<typeof RequestsLevelStage>;

export const RequestsPick = zod.object({
  key: zod.string(),
  label: zod.string().describe("The catalog's words when the Request was made"),
});

export type RequestsPick = zod.input<typeof RequestsPick>;
export type RequestsPickOutput = zod.output<typeof RequestsPick>;

export const RequestsItemPick = zod.object({
  in: zod
    .union([RequestsPick, zod.null()])
    .describe("The level the Item sits in; null for a Content Type with no levels"),
  key: zod.string(),
  label: zod.string().describe("The catalog's words when the Request was made"),
});

export type RequestsItemPick = zod.input<typeof RequestsItemPick>;
export type RequestsItemPickOutput = zod.output<typeof RequestsItemPick>;

export const RequestsPicks = zod.object({
  items: zod
    .array(RequestsItemPick)
    .describe(
      "Items picked on their own. With no levels and no Items the Request is the whole Work",
    ),
  levels: zod.array(RequestsPick),
});

export type RequestsPicks = zod.input<typeof RequestsPicks>;
export type RequestsPicksOutput = zod.output<typeof RequestsPicks>;

export const RequestsRequester = zod.object({
  disabled: zod.boolean(),
  id: zod.uuid(),
  name: zod.string(),
});

export type RequestsRequester = zod.input<typeof RequestsRequester>;
export type RequestsRequesterOutput = zod.output<typeof RequestsRequester>;

export const requestsAdminRequestWatchersMin = 0;

export const RequestsAdminRequest = zod.object({
  approval: zod
    .union([
      zod.literal("admin"),
      zod.literal("auto"),
      zod.literal("own"),
      zod.literal("library"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "How it was approved: by an Admin or the API key, automatically within the Member's limit, an Admin's own, or because the library already monitored everything; null unless approved",
    ),
  availableAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("null until it is ready to watch"),
  blocked: zod
    .union([zod.literal("type_off"), zod.literal("no_root"), zod.literal(null)])
    .nullable()
    .describe("Why an approval when it was made couldn't add it; null for none"),
  contentType: zod.string(),
  decidedAt: zod.iso.datetime({ offset: true }).nullable().describe("null while Pending"),
  decidedBy: zod
    .string()
    .nullable()
    .describe(
      "The Admin who approved or denied it; null for the API key, an automatic approval, a deleted Admin and while Pending",
    ),
  delayed: zod
    .boolean()
    .describe(
      "Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more",
    ),
  delayedWhy: zod
    .array(zod.enum(["no_file", "failed", "unmonitored"]))
    .describe(
      "Each reason it is Delayed: no_file after the Delayed time, failed when a download failed and searching stopped, unmonitored when it isn't monitored any more; empty unless Delayed",
    ),
  future: zod.boolean().describe("Items a refresh adds are part of the Request"),
  gone: zod.boolean().describe("Approved, and the Work is no longer in the library"),
  id: zod.uuid(),
  key: zod.string().describe("The Work's catalog key"),
  label: zod.string().describe("The Work's title when the Request was made"),
  levels: zod
    .array(RequestsLevelStage)
    .describe("Each top level a pick touches, in the Work's order"),
  madeAt: zod.iso.datetime({ offset: true }),
  note: zod
    .string()
    .exactOptional()
    .describe(
      "The requester's note, only to the requester, the Accounts that follow it and Admins",
    ),
  picks: RequestsPicks,
  poster: zod
    .string()
    .nullable()
    .describe("The poster's image path; null when the catalog had none"),
  progress: zod
    .union([RequestsProgress, zod.null()])
    .describe(
      "Summed over its requested Items' downloads, at any stage; null while none downloads",
    ),
  reason: zod
    .string()
    .exactOptional()
    .describe(
      "Why it was denied, or what approval left out, only to the requester, the Accounts that follow it and Admins",
    ),
  releaseDay: zod.iso
    .date()
    .nullable()
    .describe("The next day something it requests comes out; null for none"),
  requester: zod.union([RequestsRequester, zod.null()]).describe("null for a Former Member"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
  unreleased: zod.boolean().describe("Nothing it requests is out yet"),
  watchers: zod.int().min(requestsAdminRequestWatchersMin).describe("How many Accounts follow it"),
  workId: zod.uuid().nullable().describe("null while the Work isn't in the library"),
});

export type RequestsAdminRequest = zod.input<typeof RequestsAdminRequest>;
export type RequestsAdminRequestOutput = zod.output<typeof RequestsAdminRequest>;

export const RequestsAdminPage = zod.object({
  counts: RequestsViewCounts,
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  rows: zod.array(RequestsAdminRequest),
});

export type RequestsAdminPage = zod.input<typeof RequestsAdminPage>;
export type RequestsAdminPageOutput = zod.output<typeof RequestsAdminPage>;

export const RequestsApproved = zod.object({
  itemIds: zod
    .array(zod.uuid())
    .describe("The released Items approval monitored, for Manual search"),
  request: RequestsAdminRequest,
  workId: zod.uuid(),
});

export type RequestsApproved = zod.input<typeof RequestsApproved>;
export type RequestsApprovedOutput = zod.output<typeof RequestsApproved>;

export const RequestsBrief = zod.object({
  delayed: zod.boolean(),
  following: zod.boolean(),
  gone: zod.boolean().describe("Approved, and the Work is no longer in the library"),
  id: zod.uuid(),
  mine: zod.boolean(),
  progress: zod
    .union([RequestsProgress, zod.null()])
    .describe("Summed over its requested Items' downloads; null while none downloads"),
  releaseDay: zod.iso
    .date()
    .nullable()
    .describe(
      "The first day something it requests comes out; null unless unreleased with a known day",
    ),
  requester: zod
    .string()
    .nullable()
    .describe("The requester's display name; null for a Former Member"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
  unreleased: zod.boolean().describe("Nothing it requests is out yet"),
});

export type RequestsBrief = zod.input<typeof RequestsBrief>;
export type RequestsBriefOutput = zod.output<typeof RequestsBrief>;

export const RequestsChanged = zod.object({});

export type RequestsChanged = zod.input<typeof RequestsChanged>;
export type RequestsChangedOutput = zod.output<typeof RequestsChanged>;

export const RequestsPlacement = zod.object({
  profileId: zod.uuid().nullable().describe("null when none is set"),
  rootId: zod.uuid().nullable().describe("null when none is set"),
});

export type RequestsPlacement = zod.input<typeof RequestsPlacement>;
export type RequestsPlacementOutput = zod.output<typeof RequestsPlacement>;

export const requestsDetailSearchItemsMin = 0;

export const requestsDetailWatchersMin = 0;

export const RequestsDetail = zod.object({
  approval: zod
    .union([
      zod.literal("admin"),
      zod.literal("auto"),
      zod.literal("own"),
      zod.literal("library"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "How it was approved: by an Admin or the API key, automatically within the Member's limit, an Admin's own, or because the library already monitored everything; null unless approved",
    ),
  availableAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("null until it is ready to watch"),
  blocked: zod
    .union([zod.literal("type_off"), zod.literal("no_root"), zod.literal(null)])
    .nullable()
    .describe("Why an approval when it was made couldn't add it; null for none"),
  contentType: zod.string(),
  decidedAt: zod.iso.datetime({ offset: true }).nullable().describe("null while Pending"),
  decidedBy: zod
    .string()
    .nullable()
    .describe(
      "The Admin who approved or denied it; null for the API key, an automatic approval, a deleted Admin and while Pending",
    ),
  defaults: RequestsPlacement.describe("The Profile and root an approval gives a new Work"),
  delayed: zod
    .boolean()
    .describe(
      "Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more",
    ),
  delayedWhy: zod
    .array(zod.enum(["no_file", "failed", "unmonitored"]))
    .describe(
      "Each reason it is Delayed: no_file after the Delayed time, failed when a download failed and searching stopped, unmonitored when it isn't monitored any more; empty unless Delayed",
    ),
  future: zod.boolean().describe("Items a refresh adds are part of the Request"),
  gone: zod.boolean().describe("Approved, and the Work is no longer in the library"),
  gonePicks: zod.array(RequestsPick).describe("Picks the Work no longer has"),
  id: zod.uuid(),
  inLibrary: zod.boolean(),
  key: zod.string().describe("The Work's catalog key"),
  label: zod.string().describe("The Work's title when the Request was made"),
  levels: zod
    .array(RequestsLevelStage)
    .describe("Each top level a pick touches, in the Work's order"),
  madeAt: zod.iso.datetime({ offset: true }),
  note: zod
    .string()
    .exactOptional()
    .describe(
      "The requester's note, only to the requester, the Accounts that follow it and Admins",
    ),
  picks: RequestsPicks,
  poster: zod
    .string()
    .nullable()
    .describe("The poster's image path; null when the catalog had none"),
  progress: zod
    .union([RequestsProgress, zod.null()])
    .describe(
      "Summed over its requested Items' downloads, at any stage; null while none downloads",
    ),
  reason: zod
    .string()
    .exactOptional()
    .describe(
      "Why it was denied, or what approval left out, only to the requester, the Accounts that follow it and Admins",
    ),
  releaseDay: zod.iso
    .date()
    .nullable()
    .describe("The next day something it requests comes out; null for none"),
  requester: zod.union([RequestsRequester, zod.null()]).describe("null for a Former Member"),
  searchItems: zod
    .int()
    .min(requestsDetailSearchItemsMin)
    .describe("How many Items approving searches for"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
  unreleased: zod.boolean().describe("Nothing it requests is out yet"),
  watchers: zod.int().min(requestsDetailWatchersMin).describe("How many Accounts follow it"),
  work: zod
    .union([RequestsPlacement, zod.null()])
    .describe("The Work's own Profile and root; null while it isn't in the library"),
  workId: zod.uuid().nullable().describe("null while the Work isn't in the library"),
});

export type RequestsDetail = zod.input<typeof RequestsDetail>;
export type RequestsDetailOutput = zod.output<typeof RequestsDetail>;

export const RequestsFollowable = zod.object({
  covers: RequestsPicks.describe("What it already requests of what you requested"),
  following: zod.boolean().describe("Whether the caller follows it"),
  id: zod.uuid(),
  requester: zod
    .string()
    .nullable()
    .describe("The requester's display name; null for a Former Member"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
});

export type RequestsFollowable = zod.input<typeof RequestsFollowable>;
export type RequestsFollowableOutput = zod.output<typeof RequestsFollowable>;

export const RequestsReadyLevel = zod.object({
  key: zod.string(),
  label: zod.string(),
  number: zod.int(),
});

export type RequestsReadyLevel = zod.input<typeof RequestsReadyLevel>;
export type RequestsReadyLevelOutput = zod.output<typeof RequestsReadyLevel>;

export const requestsReadyItemsMin = 0;

export const requestsReadyPlayableMin = 0;

export const requestsReadyReleasedMin = 0;

export const RequestsReady = zod.object({
  items: zod.int().min(requestsReadyItemsMin).describe("Other Items ready to watch"),
  levels: zod
    .array(RequestsReadyLevel)
    .describe("Levels whose released Items are all ready to watch"),
  playable: zod
    .int()
    .min(requestsReadyPlayableMin)
    .describe("Items that are out and ready to watch"),
  released: zod.int().min(requestsReadyReleasedMin).describe("Items that are out"),
});

export type RequestsReady = zod.input<typeof RequestsReady>;
export type RequestsReadyOutput = zod.output<typeof RequestsReady>;

export const RequestsStanding = zod.object({
  availability: zod
    .enum(["none", "partly", "requested", "playable"])
    .describe(
      "playable when everything released is ready to watch, partly when some of it is, requested when an active Request names some of it",
    ),
  ready: RequestsReady,
  releaseDay: zod.iso.date().nullable().describe("null unless unreleased with a known day"),
  request: zod
    .union([RequestsBrief, zod.null()])
    .describe("The active Request naming it, else your own latest ended one; null for none"),
  unreleased: zod
    .boolean()
    .describe("Nothing of it is out yet, by the catalog's date for a Work not in the library"),
  workId: zod.uuid().nullable().describe("null while the Work isn't in the library"),
});

export type RequestsStanding = zod.input<typeof RequestsStanding>;
export type RequestsStandingOutput = zod.output<typeof RequestsStanding>;

export const RequestsFound = zod.object({
  contentType: zod.string(),
  key: zod.string(),
  label: zod.string(),
  overview: zod.string(),
  poster: zod.string().nullable().describe("null when the catalog has none"),
  standing: RequestsStanding,
  year: zod.int().nullable().describe("null when the catalog has none"),
});

export type RequestsFound = zod.input<typeof RequestsFound>;
export type RequestsFoundOutput = zod.output<typeof RequestsFound>;

export const requestsIdsBodyIdsMax = 100;

export const RequestsIdsBody = zod.object({
  ids: zod.array(zod.uuid()).min(1).max(requestsIdsBodyIdsMax).nullable(),
});

export type RequestsIdsBody = zod.input<typeof RequestsIdsBody>;
export type RequestsIdsBodyOutput = zod.output<typeof RequestsIdsBody>;

export const RequestsLibraryRow = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  contentType: zod.string(),
  cuts: zod
    .array(zod.string())
    .describe("Cuts beyond the standard one that are ready to watch, such as Extended"),
  key: zod.string(),
  label: zod.string(),
  poster: zod.string().nullable().describe("null when the Work has none"),
  standing: RequestsStanding,
  year: zod.int().nullable().describe("null when the Work has none"),
});

export type RequestsLibraryRow = zod.input<typeof RequestsLibraryRow>;
export type RequestsLibraryRowOutput = zod.output<typeof RequestsLibraryRow>;

export const RequestsLibraryPage = zod.object({
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  rows: zod.array(RequestsLibraryRow),
});

export type RequestsLibraryPage = zod.input<typeof RequestsLibraryPage>;
export type RequestsLibraryPageOutput = zod.output<typeof RequestsLibraryPage>;

export const RequestsListed = zod.object({});

export type RequestsListed = zod.input<typeof RequestsListed>;
export type RequestsListedOutput = zod.output<typeof RequestsListed>;

export const requestsMemberRequestWatchersMin = 0;

export const RequestsMemberRequest = zod.object({
  approval: zod
    .union([
      zod.literal("admin"),
      zod.literal("auto"),
      zod.literal("own"),
      zod.literal("library"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "On your own approved Request, how it was approved: by an Admin, automatically within your limit, as an Admin's own, or because the library already monitored everything; null otherwise",
    ),
  availableAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("null until it is ready to watch"),
  contentType: zod.string(),
  decidedAt: zod.iso.datetime({ offset: true }).nullable().describe("null while Pending"),
  delayed: zod
    .boolean()
    .describe(
      "Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more",
    ),
  deniedBy: zod
    .string()
    .nullable()
    .describe(
      "On a denied Request you made or follow, the display name of the Admin who denied it; null otherwise, and for the API key or a deleted Admin",
    ),
  followedBy: zod
    .string()
    .exactOptional()
    .describe("On your own Request, the display name of who it passes to if you cancel"),
  following: zod.boolean().describe("The caller follows it"),
  future: zod.boolean().describe("Items a refresh adds are part of the Request"),
  gone: zod.boolean().describe("Approved, and the Work is no longer in the library"),
  id: zod.uuid(),
  key: zod.string().describe("The Work's catalog key"),
  label: zod.string().describe("The Work's title when the Request was made"),
  levels: zod
    .array(RequestsLevelStage)
    .describe("Each top level a pick touches, in the Work's order"),
  madeAt: zod.iso.datetime({ offset: true }),
  mine: zod.boolean().describe("The caller made it"),
  note: zod
    .string()
    .exactOptional()
    .describe(
      "The requester's note, only to the requester, the Accounts that follow it and Admins",
    ),
  picks: RequestsPicks,
  poster: zod
    .string()
    .nullable()
    .describe("The poster's image path; null when the catalog had none"),
  progress: zod
    .union([RequestsProgress, zod.null()])
    .describe(
      "Summed over its requested Items' downloads, at any stage; null while none downloads",
    ),
  reason: zod
    .string()
    .exactOptional()
    .describe(
      "Why it was denied, or what approval left out, only to the requester, the Accounts that follow it and Admins",
    ),
  releaseDay: zod.iso
    .date()
    .nullable()
    .describe("The next day something it requests comes out; null for none"),
  requester: zod
    .string()
    .nullable()
    .describe("The requester's display name; null for a Former Member"),
  stage: zod.enum([
    "pending",
    "approved",
    "searching",
    "downloading",
    "processing",
    "available",
    "denied",
  ]),
  unreleased: zod.boolean().describe("Nothing it requests is out yet"),
  watchers: zod.int().min(requestsMemberRequestWatchersMin).describe("How many Accounts follow it"),
  workId: zod.uuid().nullable().describe("null while the Work isn't in the library"),
});

export type RequestsMemberRequest = zod.input<typeof RequestsMemberRequest>;
export type RequestsMemberRequestOutput = zod.output<typeof RequestsMemberRequest>;

export const RequestsMade = zod.object({
  covered: zod
    .array(RequestsFollowable)
    .describe("The active Requests that already named some of what you requested, to follow"),
  request: RequestsMemberRequest,
});

export type RequestsMade = zod.input<typeof RequestsMade>;
export type RequestsMadeOutput = zod.output<typeof RequestsMade>;

export const requestsMemberCountsAvailableMin = 0;

export const requestsMemberCountsDeniedMin = 0;

export const requestsMemberCountsInProgressMin = 0;

export const requestsMemberCountsPendingMin = 0;

export const RequestsMemberCounts = zod.object({
  available: zod.int().min(requestsMemberCountsAvailableMin),
  denied: zod.int().min(requestsMemberCountsDeniedMin),
  inProgress: zod.int().min(requestsMemberCountsInProgressMin),
  pending: zod.int().min(requestsMemberCountsPendingMin),
});

export type RequestsMemberCounts = zod.input<typeof RequestsMemberCounts>;
export type RequestsMemberCountsOutput = zod.output<typeof RequestsMemberCounts>;

export const RequestsNoun = zod.object({
  many: zod.string(),
  one: zod.string(),
});

export type RequestsNoun = zod.input<typeof RequestsNoun>;
export type RequestsNounOutput = zod.output<typeof RequestsNoun>;

export const requestsWeeklyWeeklyMin = 0;
export const requestsWeeklyWeeklyMax = 100;

export const RequestsWeekly = zod.object({
  weekly: zod
    .int()
    .min(requestsWeeklyWeeklyMin)
    .max(requestsWeeklyWeeklyMax)
    .nullable()
    .describe("null for No limit"),
});

export type RequestsWeekly = zod.input<typeof RequestsWeekly>;
export type RequestsWeeklyOutput = zod.output<typeof RequestsWeekly>;

export const requestsMemberLimitDefaultMin = 0;
export const requestsMemberLimitDefaultMax = 100;

export const requestsMemberLimitLimitMin = 0;
export const requestsMemberLimitLimitMax = 100;

export const requestsMemberLimitUsedMin = 0;

export const RequestsMemberLimit = zod.object({
  contentType: zod.string(),
  default: zod
    .int()
    .min(requestsMemberLimitDefaultMin)
    .max(requestsMemberLimitDefaultMax)
    .nullable()
    .describe("The default limit; null for No limit"),
  limit: zod
    .int()
    .min(requestsMemberLimitLimitMin)
    .max(requestsMemberLimitLimitMax)
    .nullable()
    .describe("The limit that applies; null for No limit"),
  noun: RequestsNoun,
  override: zod
    .union([RequestsWeekly, zod.null()])
    .describe("The Account's own limit; null when it uses the default"),
  used: zod
    .int()
    .min(requestsMemberLimitUsedMin)
    .describe("Requests this week that were approved automatically"),
});

export type RequestsMemberLimit = zod.input<typeof RequestsMemberLimit>;
export type RequestsMemberLimitOutput = zod.output<typeof RequestsMemberLimit>;

export const RequestsMemberPage = zod.object({
  counts: zod
    .union([RequestsMemberCounts, zod.null()])
    .describe("Your Requests in each view; null for all Members' Requests"),
  next: zod.string().exactOptional().describe("The cursor of the next page; absent on the last"),
  rows: zod.array(RequestsMemberRequest),
});

export type RequestsMemberPage = zod.input<typeof RequestsMemberPage>;
export type RequestsMemberPageOutput = zod.output<typeof RequestsMemberPage>;

export const RequestsMemberRequests = zod.object({
  autoApprove: zod.boolean(),
  types: zod.array(RequestsMemberLimit).describe("Each Content Type Members can request"),
});

export type RequestsMemberRequests = zod.input<typeof RequestsMemberRequests>;
export type RequestsMemberRequestsOutput = zod.output<typeof RequestsMemberRequests>;

export const requestsMemberTypeUseLimitMin = 0;
export const requestsMemberTypeUseLimitMax = 100;

export const requestsMemberTypeUseUsedMin = 0;

export const RequestsMemberTypeUse = zod.object({
  contentType: zod.string(),
  limit: zod
    .int()
    .min(requestsMemberTypeUseLimitMin)
    .max(requestsMemberTypeUseLimitMax)
    .nullable()
    .describe("Requests a week approved automatically; null for No limit"),
  noun: RequestsNoun,
  renewsAt: zod.iso.datetime({ offset: true }).describe("When the week renews"),
  used: zod
    .int()
    .min(requestsMemberTypeUseUsedMin)
    .describe("Requests this week that were approved automatically"),
});

export type RequestsMemberTypeUse = zod.input<typeof RequestsMemberTypeUse>;
export type RequestsMemberTypeUseOutput = zod.output<typeof RequestsMemberTypeUse>;

export const RequestsMemberStatus = zod.object({
  autoApprove: zod.boolean(),
  open: zod.boolean().describe("Whether Members can request anything"),
  types: zod.array(RequestsMemberTypeUse).describe("Each Content Type Members can request"),
  zone: zod
    .string()
    .describe("The Controller's time zone, as an IANA name, that the week renews in"),
});

export type RequestsMemberStatus = zod.input<typeof RequestsMemberStatus>;
export type RequestsMemberStatusOutput = zod.output<typeof RequestsMemberStatus>;

export const WorksTextValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["text"]),
  text: zod.string(),
});

export type WorksTextValue = zod.input<typeof WorksTextValue>;
export type WorksTextValueOutput = zod.output<typeof WorksTextValue>;

export const WorksNumberValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["number"]),
  number: zod.number(),
});

export type WorksNumberValue = zod.input<typeof WorksNumberValue>;
export type WorksNumberValueOutput = zod.output<typeof WorksNumberValue>;

export const worksDateValueDateRegExp = new RegExp("^[0-9]{4}(-[0-9]{2}(-[0-9]{2})?)?$");

export const WorksDateValue = zod.object({
  date: zod.string().regex(worksDateValueDateRegExp).describe("YYYY, YYYY-MM or YYYY-MM-DD"),
  key: zod.string(),
  kind: zod.enum(["date"]),
});

export type WorksDateValue = zod.input<typeof WorksDateValue>;
export type WorksDateValueOutput = zod.output<typeof WorksDateValue>;

export const worksDurationValueMsMin = 0;

export const WorksDurationValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["duration"]),
  ms: zod.int().min(worksDurationValueMsMin),
});

export type WorksDurationValue = zod.input<typeof WorksDurationValue>;
export type WorksDurationValueOutput = zod.output<typeof WorksDurationValue>;

export const WorksTextsValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["texts"]),
  texts: zod.array(zod.string()).describe("In the source's order"),
});

export type WorksTextsValue = zod.input<typeof WorksTextsValue>;
export type WorksTextsValueOutput = zod.output<typeof WorksTextsValue>;

export const WorksPerson = zod.object({
  department: zod.string().describe("Empty when the source names none"),
  name: zod.string(),
  photoUrl: zod
    .string()
    .nullable()
    .describe(
      "The artwork route for the person's photo, without a size; null when the source has none",
    ),
  role: zod
    .string()
    .describe("The character played or the job done; empty when the source names none"),
});

export type WorksPerson = zod.input<typeof WorksPerson>;
export type WorksPersonOutput = zod.output<typeof WorksPerson>;

export const WorksPeopleValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["people"]),
  people: zod.array(WorksPerson).describe("In the source's order"),
});

export type WorksPeopleValue = zod.input<typeof WorksPeopleValue>;
export type WorksPeopleValueOutput = zod.output<typeof WorksPeopleValue>;

export const WorksLinkValue = zod.object({
  key: zod.string(),
  kind: zod.enum(["link"]),
  label: zod.string(),
  url: zod.url(),
});

export type WorksLinkValue = zod.input<typeof WorksLinkValue>;
export type WorksLinkValueOutput = zod.output<typeof WorksLinkValue>;

export const WorksFieldValue = zod.discriminatedUnion("kind", [
  WorksTextValue,
  WorksNumberValue,
  WorksDateValue,
  WorksDurationValue,
  WorksTextsValue,
  WorksPeopleValue,
  WorksLinkValue,
]);

export type WorksFieldValue = zod.input<typeof WorksFieldValue>;
export type WorksFieldValueOutput = zod.output<typeof WorksFieldValue>;

export const RequestsWorkItem = zod.object({
  code: zod
    .string()
    .describe(
      "The code its row leads with, such as S02E03, or its position when its type places none",
    ),
  cuts: zod.array(zod.string()).describe("Cuts beyond the standard one that are ready to watch"),
  key: zod.string(),
  label: zod.string(),
  playable: zod.boolean().describe("Ready to watch"),
  releaseDay: zod.iso.date().nullable().describe("null when unknown"),
  released: zod.boolean(),
  request: zod.union([RequestsBrief, zod.null()]).describe("The Request naming it; null for none"),
});

export type RequestsWorkItem = zod.input<typeof RequestsWorkItem>;
export type RequestsWorkItemOutput = zod.output<typeof RequestsWorkItem>;

export const RequestsWorkLevel = zod.object({
  aside: zod.boolean(),
  items: zod.array(RequestsWorkItem),
  key: zod.string(),
  label: zod.string(),
});

export type RequestsWorkLevel = zod.input<typeof RequestsWorkLevel>;
export type RequestsWorkLevelOutput = zod.output<typeof RequestsWorkLevel>;

export const RequestsOpenIn = zod.object({
  app: zod.string().describe("The app it opens in, such as Plex"),
  server: zod.string().describe("The Media Server's name"),
  url: zod.url(),
});

export type RequestsOpenIn = zod.input<typeof RequestsOpenIn>;
export type RequestsOpenInOutput = zod.output<typeof RequestsOpenIn>;

export const worksRatingScaleExclusiveMin = 0;

export const worksRatingValueMin = 0;

export const worksRatingVotesMin = 0;

export const WorksRating = zod.object({
  fetchedAt: zod.iso.datetime({ offset: true }),
  label: zod.string().describe("The source's name as a person reads it"),
  scale: zod.number().gt(worksRatingScaleExclusiveMin).describe("The value's maximum"),
  source: zod.string().describe("The ratings source, such as imdb"),
  value: zod.number().min(worksRatingValueMin),
  votes: zod.int().min(worksRatingVotesMin).nullable().describe("Null when the source counts none"),
});

export type WorksRating = zod.input<typeof WorksRating>;
export type WorksRatingOutput = zod.output<typeof WorksRating>;

export const RequestsMemberWork = zod.object({
  contentType: zod.string(),
  fields: zod
    .array(WorksFieldValue)
    .describe("Each field with its place, as the Content Type describes it; details left out"),
  grows: zod.boolean().describe("The Content Type's Works gain Items, so future means something"),
  inLibrary: zod.boolean(),
  items: zod.array(RequestsWorkItem).describe("Items in no level"),
  key: zod.string(),
  label: zod.string(),
  levels: zod.array(RequestsWorkLevel),
  openIn: zod.array(RequestsOpenIn).describe("Where you can watch it"),
  overview: zod.string(),
  poster: zod.string().nullable().describe("null when the Work has none"),
  ratings: zod.array(WorksRating),
  requests: zod.array(RequestsMemberRequest).describe("The Requests naming it that you can see"),
  standing: RequestsStanding,
  year: zod.int().nullable().describe("null when the Work has none"),
});

export type RequestsMemberWork = zod.input<typeof RequestsMemberWork>;
export type RequestsMemberWorkOutput = zod.output<typeof RequestsMemberWork>;

export const RequestsMyChanged = zod.object({});

export type RequestsMyChanged = zod.input<typeof RequestsMyChanged>;
export type RequestsMyChangedOutput = zod.output<typeof RequestsMyChanged>;

export const RequestsOutcome = zod.object({
  id: zod.uuid(),
  outcome: zod.enum([
    "approved",
    "denied",
    "deleted",
    "not_pending",
    "not_found",
    "type_off",
    "no_root",
    "catalog_unreachable",
  ]),
});

export type RequestsOutcome = zod.input<typeof RequestsOutcome>;
export type RequestsOutcomeOutput = zod.output<typeof RequestsOutcome>;

export const RequestsOutcomes = zod.object({
  results: zod.array(RequestsOutcome).describe("One per id, in the order sent"),
});

export type RequestsOutcomes = zod.input<typeof RequestsOutcomes>;
export type RequestsOutcomesOutput = zod.output<typeof RequestsOutcomes>;

export const RequestsRequestSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "Take Requests and the default limit per Content Type, then the settings under Details",
    ),
});

export type RequestsRequestSettings = zod.input<typeof RequestsRequestSettings>;
export type RequestsRequestSettingsOutput = zod.output<typeof RequestsRequestSettings>;

export const RequestsSearchResults = zod.object({
  missing: zod.array(zod.string()).describe("Content Types whose catalog didn't respond"),
  results: zod.array(RequestsFound),
});

export type RequestsSearchResults = zod.input<typeof RequestsSearchResults>;
export type RequestsSearchResultsOutput = zod.output<typeof RequestsSearchResults>;

export const RequestsUsage = zod.object({
  accounts: zod
    .array(RequestsAccountUse)
    .describe("Each Member with a Request approved automatically this week"),
});

export type RequestsUsage = zod.input<typeof RequestsUsage>;
export type RequestsUsageOutput = zod.output<typeof RequestsUsage>;

export const ResetLinkInputBody = zod.object({
  removePasskeys: zod
    .boolean()
    .exactOptional()
    .describe("Also remove the Account's passkeys, for when someone else may have had access"),
});

export type ResetLinkInputBody = zod.input<typeof ResetLinkInputBody>;
export type ResetLinkInputBodyOutput = zod.output<typeof ResetLinkInputBody>;

export const RestoreSummaryNode = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type RestoreSummaryNode = zod.input<typeof RestoreSummaryNode>;
export type RestoreSummaryNodeOutput = zod.output<typeof RestoreSummaryNode>;

export const RestoreSummary = zod.object({
  address: zod
    .string()
    .describe(
      "The host the Backup's SlipStream address names, where its passkeys work; empty while it set none",
    ),
  controller: zod.string().describe("The name of the Controller the Backup is of"),
  copiesOn: zod
    .array(zod.string())
    .describe(
      "The names of the Nodes that hold the Backup's destinations. On a new machine the copies taken there after the Backup aren't listed",
    ),
  newMachine: zod
    .boolean()
    .describe("The Backup is of another machine. Confirm that its Controller stays off"),
  nodes: zod
    .array(RestoreSummaryNode)
    .nullable()
    .describe("Every Node the Backup lists, the Controller first"),
  takenAt: zod.iso.datetime({ offset: true }),
  version: zod.string().describe("The SlipStream version that took the Backup"),
});

export type RestoreSummary = zod.input<typeof RestoreSummary>;
export type RestoreSummaryOutput = zod.output<typeof RestoreSummary>;

export const RestoreStaged = zod.object({
  id: zod.string().describe("Names the staged restore in the confirm step"),
  summary: RestoreSummary,
});

export type RestoreStaged = zod.input<typeof RestoreStaged>;
export type RestoreStagedOutput = zod.output<typeof RestoreStaged>;

export const RestoreUploaded = zod.object({
  id: zod.string().describe("Names the upload in the open and confirm steps"),
});

export type RestoreUploaded = zod.input<typeof RestoreUploaded>;
export type RestoreUploadedOutput = zod.output<typeof RestoreUploaded>;

export const rollBackInputBodyTypedMax = 64;

export const rollBackInputBodyVersionMax = 64;

export const RollBackInputBody = zod.object({
  typed: zod
    .string()
    .max(rollBackInputBodyTypedMax)
    .describe("The version as the Admin typed it to confirm"),
  version: zod
    .string()
    .min(1)
    .max(rollBackInputBodyVersionMax)
    .describe("The version the preview showed, such as 2.5.0"),
});

export type RollBackInputBody = zod.input<typeof RollBackInputBody>;
export type RollBackInputBodyOutput = zod.output<typeof RollBackInputBody>;

export const RootSettingsInputBody = zod.object({
  sampleEvery: zod.int().nullish().describe("Seconds; null resets it to its default"),
});

export type RootSettingsInputBody = zod.input<typeof RootSettingsInputBody>;
export type RootSettingsInputBodyOutput = zod.output<typeof RootSettingsInputBody>;

export const rootsBusyImportsMin = 0;

export const rootsBusyMovesMin = 0;

export const rootsBusyTransfersMin = 0;

export const RootsBusy = zod.object({
  imports: zod.int().min(rootsBusyImportsMin).describe("The Imports into it that haven't finished"),
  moves: zod
    .int()
    .min(rootsBusyMovesMin)
    .describe("The Moves from it or into it that haven't finished"),
  transfers: zod
    .int()
    .min(rootsBusyTransfersMin)
    .describe("The Transfers into it or sending a file from it"),
});

export type RootsBusy = zod.input<typeof RootsBusy>;
export type RootsBusyOutput = zod.output<typeof RootsBusy>;

export const RootsChanged = zod.object({
  rootIds: zod.array(zod.string()),
});

export type RootsChanged = zod.input<typeof RootsChanged>;
export type RootsChangedOutput = zod.output<typeof RootsChanged>;

export const RootsFile = zod.object({
  name: zod.string(),
  path: zod.string(),
});

export type RootsFile = zod.input<typeof RootsFile>;
export type RootsFileOutput = zod.output<typeof RootsFile>;

export const RootsFolder = zod.object({
  name: zod.string(),
  path: zod.string(),
  readable: zod.boolean().describe("SlipStream can list it"),
});

export type RootsFolder = zod.input<typeof RootsFolder>;
export type RootsFolderOutput = zod.output<typeof RootsFolder>;

export const RootsFolderProblem = zod.object({
  account: zod
    .string()
    .exactOptional()
    .describe("For denied, the account SlipStream runs as on the Node"),
  kind: zod.enum(["not_found", "not_a_folder", "denied", "unresponsive", "io"]),
  osText: zod.string().describe("The error as the Node's OS put it"),
});

export type RootsFolderProblem = zod.input<typeof RootsFolderProblem>;
export type RootsFolderProblemOutput = zod.output<typeof RootsFolderProblem>;

export const RootsInUse = zod.object({
  files: zod.int().describe("The files it holds, those waiting to be deleted counted"),
  grabs: zod.int().describe("The Grabs in flight for its Works or into it"),
  moves: zod.int().describe("The Moves from it or into it that haven't finished"),
});

export type RootsInUse = zod.input<typeof RootsInUse>;
export type RootsInUseOutput = zod.output<typeof RootsInUse>;

export const RootsPlace = zod.object({
  free: zod.int(),
  kind: zod
    .enum(["local", "removable", "network"])
    .exactOptional()
    .describe("Absent for a root whose volume its Node hasn't read yet"),
  name: zod.string(),
  path: zod.string(),
  rootId: zod.uuid().exactOptional().describe("The root this place is"),
  total: zod.int(),
});

export type RootsPlace = zod.input<typeof RootsPlace>;
export type RootsPlaceOutput = zod.output<typeof RootsPlace>;

export const RootsSegment = zod.object({
  name: zod.string(),
  path: zod.string(),
});

export type RootsSegment = zod.input<typeof RootsSegment>;
export type RootsSegmentOutput = zod.output<typeof RootsSegment>;

export const RootsVolume = zod.object({
  free: zod.int().describe("The bytes SlipStream may write"),
  id: zod.string().describe("The filesystem id, or the volume serial on Windows"),
  kind: zod.enum(["local", "removable", "network"]),
  mount: zod.string(),
  name: zod.string().describe("The volume as its Node names it, such as D: (Media) or /mnt/media"),
  sampledAt: zod.iso.datetime({ offset: true }),
  total: zod.int(),
});

export type RootsVolume = zod.input<typeof RootsVolume>;
export type RootsVolumeOutput = zod.output<typeof RootsVolume>;

export const RootsListing = zod.object({
  files: zod
    .array(RootsFile)
    .describe("For purpose database: its .db files, in natural order without case"),
  folders: zod.array(RootsFolder).describe("Its subfolders, in natural order without case"),
  hidden: zod.int().describe("The hidden subfolders left out"),
  parent: zod
    .string()
    .describe("The folder above it; empty at a drive, a share or /, and for the places"),
  path: zod.string().describe("The folder as its Node cleaned it; empty for the Node's places"),
  places: zod
    .array(RootsPlace)
    .describe("For the empty path: the roots on the Node, then its drives or mounts"),
  segments: zod
    .array(RootsSegment)
    .describe("Its breadcrumbs as its Node splits it; a drive or a share is one"),
  service: zod
    .boolean()
    .describe("SlipStream runs as a Windows service there, which sees no mapped drive letters"),
  volume: RootsVolume.exactOptional().describe("The volume it sits on, when the Node read it"),
});

export type RootsListing = zod.input<typeof RootsListing>;
export type RootsListingOutput = zod.output<typeof RootsListing>;

export const RootsMadeFolder = zod.object({
  path: zod.string().describe("The new folder, joined by the Node"),
});

export type RootsMadeFolder = zod.input<typeof RootsMadeFolder>;
export type RootsMadeFolderOutput = zod.output<typeof RootsMadeFolder>;

export const RootsMissingFile = zod.object({
  path: zod
    .string()
    .describe("Where the file records its bytes, relative to the root and / separated"),
  reason: zod
    .enum(["missing", "size_differs"])
    .describe("missing: nothing is at that path; size_differs: a file is there at another size"),
});

export type RootsMissingFile = zod.input<typeof RootsMissingFile>;
export type RootsMissingFileOutput = zod.output<typeof RootsMissingFile>;

export const RootsMissingFiles = zod.object({
  count: zod.int().describe("The recorded files not at the new place"),
  first: zod.array(RootsMissingFile).describe("Up to the first 20 of them, in file order"),
});

export type RootsMissingFiles = zod.input<typeof RootsMissingFiles>;
export type RootsMissingFilesOutput = zod.output<typeof RootsMissingFiles>;

export const rootsNewRootContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const rootsNewRootPathMax = 4096;

export const RootsNewRoot = zod.object({
  contentType: zod.string().regex(rootsNewRootContentTypeRegExp),
  makeDefault: zod
    .boolean()
    .exactOptional()
    .describe(
      "Make it its Content Type's default; a Content Type's first root is its default whatever this says",
    ),
  nodeId: zod.uuid().describe("A Node with the Storage Role"),
  path: zod
    .string()
    .min(1)
    .max(rootsNewRootPathMax)
    .describe("An absolute path to an existing folder on the Node, in its own path style"),
});

export type RootsNewRoot = zod.input<typeof RootsNewRoot>;
export type RootsNewRootOutput = zod.output<typeof RootsNewRoot>;

export const RootsRootVolume = zod.object({
  free: zod.int().describe("The bytes SlipStream may write"),
  id: zod.string().describe("The filesystem id, or the volume serial on Windows"),
  kind: zod.enum(["local", "removable", "network"]),
  mount: zod.string(),
  name: zod.string().describe("The volume as its Node names it, such as D: (Media) or /mnt/media"),
  rootIds: zod.array(zod.string()).describe("The roots its Node last found ready on it"),
  sampledAt: zod.iso.datetime({ offset: true }).describe("When its Node read these figures"),
  total: zod.int(),
});

export type RootsRootVolume = zod.input<typeof RootsRootVolume>;
export type RootsRootVolumeOutput = zod.output<typeof RootsRootVolume>;

export const RootsNodeVolumes = zod.object({
  live: zod
    .boolean()
    .describe(
      "The Node is online, so its figures are current. Otherwise each volume's figures are from its sampledAt",
    ),
  nodeId: zod.uuid(),
  volumes: zod.array(RootsRootVolume).describe("Its volumes that hold a root, by name"),
});

export type RootsNodeVolumes = zod.input<typeof RootsNodeVolumes>;
export type RootsNodeVolumesOutput = zod.output<typeof RootsNodeVolumes>;

export const RootsProgress = zod.object({
  checked: zod.int().describe("The recorded files checked so far"),
  total: zod.int().describe("The recorded files to check"),
});

export type RootsProgress = zod.input<typeof RootsProgress>;
export type RootsProgressOutput = zod.output<typeof RootsProgress>;

export const RootsRefusal = zod.object({
  reason: zod
    .enum([
      "not_absolute",
      "not_found",
      "not_a_folder",
      "unwritable",
      "inside_root",
      "contains_root",
      "inside_data",
      "contains_data",
      "inside_downloads",
      "contains_downloads",
      "unresponsive",
      "network_share",
      "outside",
      "inside_backups",
      "contains_backups",
      "node_offline",
    ])
    .describe("Why the folder can't serve its purpose"),
  rootId: zod
    .uuid()
    .exactOptional()
    .describe("The root the folder is inside, contains or carries the marker of"),
});

export type RootsRefusal = zod.input<typeof RootsRefusal>;
export type RootsRefusalOutput = zod.output<typeof RootsRefusal>;

export const rootsRunningDoneMin = 0;

export const rootsRunningTotalMin = 0;

export const RootsRunning = zod.object({
  done: zod.int().min(rootsRunningDoneMin).describe("The files listed, compared or probed so far"),
  phase: zod
    .enum(["listing", "comparing", "probing"])
    .describe(
      "listing: reading the folder, total null; comparing: matching the listed files with the records; probing: reading media info",
    ),
  runId: zod.int().describe("The run Cancel library scan cancels"),
  total: zod
    .int()
    .min(rootsRunningTotalMin)
    .nullable()
    .describe("The files to compare or probe; null while listing"),
});

export type RootsRunning = zod.input<typeof RootsRunning>;
export type RootsRunningOutput = zod.output<typeof RootsRunning>;

export const RootsStopped = zod.object({
  gone: zod.int().min(1).describe("The recorded files the scan didn't find"),
  of: zod.int().min(1).describe("The files the root records"),
});

export type RootsStopped = zod.input<typeof RootsStopped>;
export type RootsStoppedOutput = zod.output<typeof RootsStopped>;

export const RootsScan = zod.object({
  held: zod
    .boolean()
    .describe("First setup's SlipStream v1 step holds its scans, and summary says until when"),
  lastAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the last library scan of its folder finished; null until one has"),
  running: zod
    .union([RootsRunning, zod.null()])
    .describe("Its unit of the open Library scan run while that unit runs; null otherwise"),
  stopped: zod
    .union([RootsStopped, zod.null()])
    .describe(
      "The gone files that stopped that scan, which Mark them gone confirms; null when it didn't stop",
    ),
  summary: zod
    .string()
    .describe("What that scan found, or why it stopped, as a sentence; empty until one finished"),
});

export type RootsScan = zod.input<typeof RootsScan>;
export type RootsScanOutput = zod.output<typeof RootsScan>;

export const rootsRootContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const RootsRoot = zod.object({
  contentType: zod.string().regex(rootsRootContentTypeRegExp),
  default: zod.boolean().describe("Where its Content Type's new Works go"),
  fileBytes: zod.int().describe("The bytes of its files"),
  id: zod.uuid(),
  label: zod.string().describe("The root in words, such as Movies library root on den"),
  nodeId: zod.uuid().describe("The Storage Node whose disk holds it"),
  path: zod.string().describe("The folder as its Node cleaned it"),
  rehome: RootsProgress.exactOptional().describe(
    "The re-home checking its files at the new place now; absent while none is",
  ),
  scan: RootsScan.describe("Its library scan at its folder"),
  state: zod
    .enum([
      "ready",
      "missing",
      "unmounted",
      "foreign",
      "unwritable",
      "unresponsive",
      "checking",
      "offline",
      "written_off",
    ])
    .describe(
      "Only ready takes imports. checking: its Node hasn't reported it yet; offline and written_off come from its Node's standing",
    ),
  volumeId: zod
    .string()
    .exactOptional()
    .describe("The volume its Node last found it ready on; absent before it did"),
  works: zod.int().describe("The Works that live in it"),
});

export type RootsRoot = zod.input<typeof RootsRoot>;
export type RootsRootOutput = zod.output<typeof RootsRoot>;

export const RootsRootList = zod.object({
  roots: zod.array(RootsRoot).describe("By Content Type, oldest first in each"),
});

export type RootsRootList = zod.input<typeof RootsRootList>;
export type RootsRootListOutput = zod.output<typeof RootsRootList>;

export const RootsRootSettings = zod.object({
  sampleEvery: SettingDurationField,
});

export type RootsRootSettings = zod.input<typeof RootsRootSettings>;
export type RootsRootSettingsOutput = zod.output<typeof RootsRootSettings>;

export const RootsScanStarted = zod.object({
  runId: zod.int().describe("The Library scan run that scans the root"),
});

export type RootsScanStarted = zod.input<typeof RootsScanStarted>;
export type RootsScanStartedOutput = zod.output<typeof RootsScanStarted>;

export const RootsSuggestions = zod.object({
  suggestions: zod
    .array(zod.string())
    .describe("Up to 25 folders completing the text, in the separators it was typed with"),
});

export type RootsSuggestions = zod.input<typeof RootsSuggestions>;
export type RootsSuggestionsOutput = zod.output<typeof RootsSuggestions>;

export const RootsVerdict = zod.object({
  path: zod.string().describe("The folder as its Node cleaned it"),
  refusal: RootsRefusal.exactOptional().describe(
    "Why it can't serve its purpose; absent when usable",
  ),
  usable: zod.boolean(),
  volume: RootsVolume.exactOptional().describe("The volume it sits on, when the Node read it"),
});

export type RootsVerdict = zod.input<typeof RootsVerdict>;
export type RootsVerdictOutput = zod.output<typeof RootsVerdict>;

export const RootsVolumeList = zod.object({
  nodes: zod
    .array(RootsNodeVolumes)
    .describe("Each Storage Node with a volume that holds a root, in id order"),
});

export type RootsVolumeList = zod.input<typeof RootsVolumeList>;
export type RootsVolumeListOutput = zod.output<typeof RootsVolumeList>;

export const RootsVolumesChanged = zod.object({
  nodeId: zod.uuid(),
  volumeIds: zod.array(zod.string()),
});

export type RootsVolumesChanged = zod.input<typeof RootsVolumesChanged>;
export type RootsVolumesChangedOutput = zod.output<typeof RootsVolumesChanged>;

export const SearchSettingsInputBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type SearchSettingsInputBody = zod.input<typeof SearchSettingsInputBody>;
export type SearchSettingsInputBodyOutput = zod.output<typeof SearchSettingsInputBody>;

export const seenInputBodyThroughMin = 0;

export const SeenInputBody = zod.object({
  through: zod.int().min(seenInputBodyThroughMin).describe("The seq of the newest row seen"),
});

export type SeenInputBody = zod.input<typeof SeenInputBody>;
export type SeenInputBodyOutput = zod.output<typeof SeenInputBody>;

export const SendToInputBody = zod.object({
  builtInOn: zod
    .uuid()
    .exactOptional()
    .describe("A downloading Node, for its built-in client; send this or clientId"),
  clientId: zod.uuid().exactOptional().describe("An external client; send this or builtInOn"),
});

export type SendToInputBody = zod.input<typeof SendToInputBody>;
export type SendToInputBodyOutput = zod.output<typeof SendToInputBody>;

export const ServerUsersOutputBody = zod.object({
  users: zod.array(MediaserversServerUser),
});

export type ServerUsersOutputBody = zod.input<typeof ServerUsersOutputBody>;
export type ServerUsersOutputBodyOutput = zod.output<typeof ServerUsersOutputBody>;

export const ServersOutputBody = zod.object({
  servers: zod.array(MediaserversServerView).describe("By name"),
});

export type ServersOutputBody = zod.input<typeof ServersOutputBody>;
export type ServersOutputBodyOutput = zod.output<typeof ServersOutputBody>;

export const ServingWorker = zod.object({
  controller: zod.string().describe("Its Controller's name"),
  fingerprint: zod.string().describe("This Worker's key fingerprint, as its Controller lists it"),
  holding: zod
    .array(zod.string())
    .describe("The labels of the Roles it holds beside Serving, in table order"),
  name: zod.string().describe("This Worker's name"),
  seeding: zod.int().describe("How many torrents it seeds"),
  since: zod.iso
    .datetime({ offset: true })
    .exactOptional()
    .describe("Since when this Worker can't reach its Controller; absent while it can"),
});

export type ServingWorker = zod.input<typeof ServingWorker>;
export type ServingWorkerOutput = zod.output<typeof ServingWorker>;

export const SetNamingInputBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type SetNamingInputBody = zod.input<typeof SetNamingInputBody>;
export type SetNamingInputBodyOutput = zod.output<typeof SetNamingInputBody>;

export const SettingsInputBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type SettingsInputBody = zod.input<typeof SettingsInputBody>;
export type SettingsInputBodyOutput = zod.output<typeof SettingsInputBody>;

export const SettingsOutputBody = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "Wait before sending a new Health item, Give up on a message after and Warn when a connection has failed for",
    ),
});

export type SettingsOutputBody = zod.input<typeof SettingsOutputBody>;
export type SettingsOutputBodyOutput = zod.output<typeof SettingsOutputBody>;

export const ShareAccessInputBody = zod.object({
  as: zod
    .enum(["friend", "home"])
    .describe(
      "friend shares the Libraries for Members; home also adds the Member to the Plex Home",
    ),
});

export type ShareAccessInputBody = zod.input<typeof ShareAccessInputBody>;
export type ShareAccessInputBodyOutput = zod.output<typeof ShareAccessInputBody>;

export const ShellAlerts = zod.object({
  conversions: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe(
      "fail while a Conversion failed and waits for an Admin, warn while no Node can convert one; null otherwise",
    ),
  health: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe("The worst level across every Health category, null while nothing is wrong"),
  nodes: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe(
      "warn while a Node has been offline longer than a brief drop, or the Controller is doing a Role's work for an offline Node; fail while a Node has been offline or on another version longer than the offline grace; null otherwise",
    ),
  tasks: zod
    .union([zod.literal("warn"), zod.literal("fail"), zod.literal(null)])
    .nullable()
    .describe(
      "The worst level in the Scheduled tasks Health category, null while nothing is wrong",
    ),
});

export type ShellAlerts = zod.input<typeof ShellAlerts>;
export type ShellAlertsOutput = zod.output<typeof ShellAlerts>;

export const shellBannerRootsMin = 0;

export const ShellBanner = zod.object({
  nodes: zod
    .array(zod.string())
    .describe("The name of each Node whose torrents Reconciling waits on"),
  rehome: zod
    .boolean()
    .describe(
      "Whether the old Controller's folders still need finding. The shell opens that step until it is saved",
    ),
  roots: zod
    .int()
    .min(shellBannerRootsMin)
    .describe("How many library roots Reconciling waits on to finish scanning"),
});

export type ShellBanner = zod.input<typeof ShellBanner>;
export type ShellBannerOutput = zod.output<typeof ShellBanner>;

export const shellSubtitleReportsWaitingMin = 0;

export const ShellSubtitleReports = zod.object({
  waiting: zod.int().min(shellSubtitleReportsWaitingMin),
  work: zod.uuid().nullable().describe("The Work when exactly one report waits; null otherwise"),
});

export type ShellSubtitleReports = zod.input<typeof ShellSubtitleReports>;
export type ShellSubtitleReportsOutput = zod.output<typeof ShellSubtitleReports>;

export const shellCountsActivityMin = 0;

export const shellCountsDelayedRequestsMin = 0;

export const shellCountsPendingImportsMin = 0;

export const shellCountsPendingRequestsMin = 0;

export const ShellCounts = zod.object({
  activity: zod
    .int()
    .min(shellCountsActivityMin)
    .describe("The Grabs neither imported nor failed, and the Conversions running"),
  alerts: ShellAlerts,
  delayedRequests: zod
    .int()
    .min(shellCountsDelayedRequestsMin)
    .describe("The In progress Requests that are Delayed; requests.changed keeps it current"),
  downloads: DownloadclientsAggregate.describe(
    "Every download at once; torrents.live keeps it current",
  ),
  pendingImports: zod
    .int()
    .min(shellCountsPendingImportsMin)
    .describe("The Imports, of any source, with a file waiting for the Admin, ignored ones aside"),
  pendingRequests: zod
    .int()
    .min(shellCountsPendingRequestsMin)
    .describe("The Pending Requests; requests.changed keeps it current"),
  reconciling: zod
    .union([ShellBanner, zod.null()])
    .describe(
      "What Reconciling after a restore waits on, for the shell's line; null outside it. reconciling.changed keeps it current",
    ),
  subtitleReports: ShellSubtitleReports.describe(
    "The open subtitle reports in Needs you; subtitles.reports-changed keeps it current",
  ),
});

export type ShellCounts = zod.input<typeof ShellCounts>;
export type ShellCountsOutput = zod.output<typeof ShellCounts>;

export const SourceInputBody = zod.object({
  directory: zod.string().exactOptional().describe("The CA's ACME directory, for other-ca"),
  eabKey: zod
    .string()
    .exactOptional()
    .describe("The External Account Binding HMAC key, base64url, sent with eabKeyId"),
  eabKeyId: zod
    .string()
    .exactOptional()
    .describe("The External Account Binding key ID, for a CA that needs one"),
  source: zod.enum(["lets-encrypt", "other-ca", "files"]),
});

export type SourceInputBody = zod.input<typeof SourceInputBody>;
export type SourceInputBodyOutput = zod.output<typeof SourceInputBody>;

export const startInputBodyContinueWithoutMax = 31;

export const startInputBodyTimeZoneMax = 64;

export const StartInputBody = zod.object({
  continueWithout: zod
    .array(zod.string())
    .max(startInputBodyContinueWithoutMax)
    .describe("The ids of the Workers the Admin continues without"),
  timeZone: zod
    .string()
    .max(startInputBodyTimeZoneMax)
    .exactOptional()
    .describe(
      "The time zone's name, such as Europe/London; empty keeps the Controller's clock. Required when the preview's tells.timeZone is true",
    ),
});

export type StartInputBody = zod.input<typeof StartInputBody>;
export type StartInputBodyOutput = zod.output<typeof StartInputBody>;

export const subtitlesWindowLimitMin = 0;

export const subtitlesWindowRemainingMin = 0;

export const subtitlesWindowUsedMin = 0;

export const SubtitlesWindow = zod.object({
  exact: zod
    .boolean()
    .describe(
      "Whether the provider counts the window up to the last call, or reports it with a lag",
    ),
  limit: zod.int().min(subtitlesWindowLimitMin),
  remaining: zod.int().min(subtitlesWindowRemainingMin),
  resets: zod.iso.datetime({ offset: true }),
  used: zod.int().min(subtitlesWindowUsedMin),
});

export type SubtitlesWindow = zod.input<typeof SubtitlesWindow>;
export type SubtitlesWindowOutput = zod.output<typeof SubtitlesWindow>;

export const SubtitlesAllowance = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When the provider reported it"),
  downloads: zod
    .union([SubtitlesWindow, zod.null()])
    .describe("Null when the provider reported no download count"),
  searches: zod
    .union([SubtitlesWindow, zod.null()])
    .describe("Null when the provider reported no search count"),
});

export type SubtitlesAllowance = zod.input<typeof SubtitlesAllowance>;
export type SubtitlesAllowanceOutput = zod.output<typeof SubtitlesAllowance>;

export const SubtitlesOutcome = zod.object({
  kind: zod.enum(["ok", "not_found", "refused", "limited", "capped", "unreachable"]),
  provider: zod.string(),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a limited or capped provider accepts requests again"),
});

export type SubtitlesOutcome = zod.input<typeof SubtitlesOutcome>;
export type SubtitlesOutcomeOutput = zod.output<typeof SubtitlesOutcome>;

export const SubtitlesEnded = zod.object({
  answer: zod
    .union([SubtitlesOutcome, zod.null()])
    .describe("Why the provider didn't serve the download, on unfetched"),
  kind: zod.enum([
    "added",
    "failed_timing",
    "unreadable",
    "image",
    "wrong_episode",
    "marked_bad",
    "unfetched",
  ]),
  match: zod.int().nullable().describe("The timing match, in percent"),
  threshold: zod.int().nullable().describe("The timing match a subtitle needs, in percent"),
});

export type SubtitlesEnded = zod.input<typeof SubtitlesEnded>;
export type SubtitlesEndedOutput = zod.output<typeof SubtitlesEnded>;

export const SubtitlesAttempt = zod.object({
  outcome: zod.union([SubtitlesEnded, zod.null()]).describe("How it ended; null until it finished"),
  provider: zod.string().nullable(),
  step: zod.enum(["downloading", "checking", "finished"]),
  uploadId: zod.uuid().nullable().describe("A refused upload SlipStream can keep anyway"),
});

export type SubtitlesAttempt = zod.input<typeof SubtitlesAttempt>;
export type SubtitlesAttemptOutput = zod.output<typeof SubtitlesAttempt>;

export const SubtitlesAttempted = zod.object({
  attemptId: zod.uuid(),
  fileId: zod.uuid(),
});

export type SubtitlesAttempted = zod.input<typeof SubtitlesAttempted>;
export type SubtitlesAttemptedOutput = zod.output<typeof SubtitlesAttempted>;

export const SubtitlesAttempting = zod.object({
  attemptId: zod
    .uuid()
    .describe("Read its steps with getSubtitleAttempt, which subtitles.attempt refreshes"),
});

export type SubtitlesAttempting = zod.input<typeof SubtitlesAttempting>;
export type SubtitlesAttemptingOutput = zod.output<typeof SubtitlesAttempting>;

export const SubtitlesTried = zod.object({
  at: zod.iso.datetime({ offset: true }),
  match: zod.int().nullable().describe("Its timing match, in percent"),
  outcome: zod.enum([
    "passed",
    "failed_timing",
    "marked_bad",
    "unreadable",
    "image",
    "wrong_episode",
    "too_large",
  ]),
  reporter: zod
    .string()
    .nullable()
    .describe(
      "The Member whose subtitle report marked it bad; null for a search's try or an Admin's mark",
    ),
});

export type SubtitlesTried = zod.input<typeof SubtitlesTried>;
export type SubtitlesTriedOutput = zod.output<typeof SubtitlesTried>;

export const SubtitlesCandidate = zod.object({
  disabled: zod
    .boolean()
    .describe(
      "It can't be picked because it has image subtitles or its provider is paused. A candidate marked bad can be picked, which undoes the Mark bad",
    ),
  key: zod.string(),
  provider: zod.string(),
  reasons: zod
    .array(zod.enum(["made_by_person", "same_group", "same_source", "provider_order"]))
    .describe("The ranking steps it meets"),
  release: zod.string(),
  tried: zod.union([SubtitlesTried, zod.null()]).describe("Its earlier try for this file and want"),
});

export type SubtitlesCandidate = zod.input<typeof SubtitlesCandidate>;
export type SubtitlesCandidateOutput = zod.output<typeof SubtitlesCandidate>;

export const SubtitlesCandidates = zod.object({
  candidates: zod.array(SubtitlesCandidate).describe("Best first"),
  outcomes: zod
    .array(SubtitlesOutcome)
    .describe(
      "How the search ended on each provider, in search order. SlipStream doesn't search a paused provider, and its outcome shows the pause",
    ),
  state: zod.enum(["searching", "done"]),
});

export type SubtitlesCandidates = zod.input<typeof SubtitlesCandidates>;
export type SubtitlesCandidatesOutput = zod.output<typeof SubtitlesCandidates>;

export const SubtitlesChanged = zod.object({
  fileIds: zod.array(zod.string()),
  workIds: zod.array(zod.string()),
});

export type SubtitlesChanged = zod.input<typeof SubtitlesChanged>;
export type SubtitlesChangedOutput = zod.output<typeof SubtitlesChanged>;

export const subtitlesCloseSubtitleReportBodyNoteMax = 200;

export const SubtitlesCloseSubtitleReportBody = zod.object({
  note: zod
    .string()
    .max(subtitlesCloseSubtitleReportBodyNoteMax)
    .exactOptional()
    .describe("What the report's Members read with the news it closed"),
});

export type SubtitlesCloseSubtitleReportBody = zod.input<typeof SubtitlesCloseSubtitleReportBody>;
export type SubtitlesCloseSubtitleReportBodyOutput = zod.output<
  typeof SubtitlesCloseSubtitleReportBody
>;

export const subtitlesExtraSizeMin = 0;

export const SubtitlesExtra = zod.object({
  name: zod.string().describe("Its name after the video's own"),
  path: zod.string().describe("Relative to the root"),
  size: zod.int().min(subtitlesExtraSizeMin),
});

export type SubtitlesExtra = zod.input<typeof SubtitlesExtra>;
export type SubtitlesExtraOutput = zod.output<typeof SubtitlesExtra>;

export const subtitlesTrackStreamMin = 0;

export const SubtitlesTrack = zod.object({
  codec: zod.string(),
  forced: zod.boolean(),
  ignored: zod.boolean().describe("The Admin chose not to count it"),
  image: zod.boolean(),
  language: zod.string(),
  meets: zod.string().nullable().describe("The want it meets"),
  stream: zod
    .int()
    .min(subtitlesTrackStreamMin)
    .describe("Its position among the file's subtitle tracks"),
});

export type SubtitlesTrack = zod.input<typeof SubtitlesTrack>;
export type SubtitlesTrackOutput = zod.output<typeof SubtitlesTrack>;

export const subtitlesLastSearchFoundMin = 0;

export const SubtitlesLastSearch = zod.object({
  at: zod.iso.datetime({ offset: true }),
  bestMatch: zod.int().nullable().describe("The best timing match among them, in percent"),
  found: zod.int().min(subtitlesLastSearchFoundMin),
});

export type SubtitlesLastSearch = zod.input<typeof SubtitlesLastSearch>;
export type SubtitlesLastSearchOutput = zod.output<typeof SubtitlesLastSearch>;

export const SubtitlesWantReport = zod.object({
  id: zod.uuid(),
  reason: zod
    .union([
      zod.literal("reported_again"),
      zod.literal("has_subtitle"),
      zod.literal("not_wanted"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Why a stuck file waits for you, when its subtitle's state can't tell it"),
  state: zod.enum(["searching", "fixed", "stuck"]).describe("Where this file of the report stands"),
});

export type SubtitlesWantReport = zod.input<typeof SubtitlesWantReport>;
export type SubtitlesWantReportOutput = zod.output<typeof SubtitlesWantReport>;

export const subtitlesFitMatchMin = 0;
export const subtitlesFitMatchMax = 100;

export const SubtitlesFit = zod.object({
  match: zod
    .int()
    .min(subtitlesFitMatchMin)
    .max(subtitlesFitMatchMax)
    .describe("The timing match, in percent"),
  offsetMs: zod.int(),
  ratio: zod.number().describe("The framerate change, 1 when none"),
  segments: zod
    .int()
    .min(1)
    .describe(
      "How many stretches of the subtitle have one timing each; more than 1 where the timing jumps, such as at an ad break",
    ),
});

export type SubtitlesFit = zod.input<typeof SubtitlesFit>;
export type SubtitlesFitOutput = zod.output<typeof SubtitlesFit>;

export const SubtitlesSidecar = zod.object({
  final: zod.boolean().describe("Subtitle search doesn't look for a better one"),
  fit: zod
    .union([SubtitlesFit, zod.null()])
    .describe("Its Timing sync numbers; null when SlipStream didn't check its timing"),
  hindiWarning: zod.boolean().describe("A found file named .hi, which Media Servers read as Hindi"),
  name: zod.string().describe("Its name after the video's own, such as en.sdh.srt"),
  provider: zod.string().nullable().describe("The Subtitle Provider it came from"),
  release: zod
    .string()
    .nullable()
    .describe("The release name it was made for, as the provider names it"),
  source: zod.enum(["provider", "upload", "found", "sibling"]),
  stray: zod
    .string()
    .nullable()
    .describe("Its path under another name while it can't use its own, relative to the root"),
  timingDue: zod.boolean().describe("SlipStream is checking its timing against a new file"),
});

export type SubtitlesSidecar = zod.input<typeof SubtitlesSidecar>;
export type SubtitlesSidecarOutput = zod.output<typeof SubtitlesSidecar>;

export const SubtitlesWantState = zod.object({
  kind: zod.enum(["not_needed", "embedded", "met", "missing"]),
  missing: zod
    .union([
      zod.literal("no_holder"),
      zod.literal("no_provider"),
      zod.literal("paused"),
      zod.literal("no_aired_number"),
      zod.literal("map_failed"),
      zod.literal("map_due"),
      zod.literal("none_passed"),
      zod.literal("nothing_found"),
      zod.literal("never_searched"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Why a missing want has no subtitle yet, the first that applies"),
  next: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Its next search; null when none is planned"),
  sidecar: zod.union([SubtitlesSidecar, zod.null()]).describe("The subtitle file that meets it"),
  track: zod
    .int()
    .nullable()
    .describe("The embedded track that meets it, by its position among the file's subtitle tracks"),
  why: zod
    .union([zod.literal("audio_in_language"), zod.literal("full_covers"), zod.literal(null)])
    .nullable()
    .describe("Why a not_needed want needs nothing"),
});

export type SubtitlesWantState = zod.input<typeof SubtitlesWantState>;
export type SubtitlesWantStateOutput = zod.output<typeof SubtitlesWantState>;

export const targetsWantedLanguageLanguageMin = 2;
export const targetsWantedLanguageLanguageMax = 5;

export const TargetsWantedLanguage = zod.object({
  audio: zod
    .enum(["always", "no_audio"])
    .describe(
      "When the language is wanted. always is whatever the audio, and no_audio is only when no audio track is in the language",
    ),
  forced: zod
    .boolean()
    .describe(
      "Whether only the lines in another language, such as signs, are wanted, not every line of dialogue",
    ),
  hearingImpaired: zod
    .enum(["avoid", "allow", "prefer"])
    .describe(
      "How hearing-impaired subtitles rank. avoid uses one only when nothing else fits, and prefer chooses one first when one fits",
    ),
  language: zod
    .string()
    .min(targetsWantedLanguageLanguageMin)
    .max(targetsWantedLanguageLanguageMax)
    .describe("An ISO 639 code, or pt-BR for Brazilian Portuguese"),
});

export type TargetsWantedLanguage = zod.input<typeof TargetsWantedLanguage>;
export type TargetsWantedLanguageOutput = zod.output<typeof TargetsWantedLanguage>;

export const SubtitlesWantView = zod.object({
  last: zod
    .union([SubtitlesLastSearch, zod.null()])
    .describe("What its last search found; null until one ran"),
  report: zod
    .union([SubtitlesWantReport, zod.null()])
    .describe("The open subtitle report holding it on this file; null when none does"),
  state: SubtitlesWantState,
  want: zod.string().describe("The want in the path's form: en, pt-BR, en-forced"),
  wanted: TargetsWantedLanguage,
});

export type SubtitlesWantView = zod.input<typeof SubtitlesWantView>;
export type SubtitlesWantViewOutput = zod.output<typeof SubtitlesWantView>;

export const SubtitlesFileSubtitles = zod.object({
  companions: zod
    .array(SubtitlesExtra)
    .describe("Subtitle files beside the video that meet no want"),
  embedded: zod
    .array(SubtitlesTrack)
    .describe("The media record's subtitle tracks, in stream order"),
  episodes: zod.array(zod.int()).describe("An episode file's Aired numbers"),
  fileId: zod.uuid(),
  path: zod.string().describe("Relative to the root"),
  season: zod.int().nullable().describe("An episode file's Aired season"),
  wants: zod.array(SubtitlesWantView).describe("In Profile order"),
});

export type SubtitlesFileSubtitles = zod.input<typeof SubtitlesFileSubtitles>;
export type SubtitlesFileSubtitlesOutput = zod.output<typeof SubtitlesFileSubtitles>;

export const SubtitlesScans = zod.object({
  left: zod.int().min(1).describe("Files whose audio is still to scan"),
  name: zod.string(),
  nodeId: zod.uuid(),
});

export type SubtitlesScans = zod.input<typeof SubtitlesScans>;
export type SubtitlesScansOutput = zod.output<typeof SubtitlesScans>;

export const subtitlesLeadDaysMin = 0;

export const subtitlesLeadMissingMin = 0;

export const SubtitlesLead = zod.object({
  days: zod
    .int()
    .min(subtitlesLeadDaysMin)
    .describe(
      "Days the missing subtitles take at the smallest daily download allowance a Subtitle Provider last reported, 0 when none reported one",
    ),
  interval: zod.int().describe("Seconds between Subtitle search runs"),
  kind: zod
    .enum(["no_languages", "uncovered", "off", "ready"])
    .describe(
      "Which sentence leads the section, the first that applies: no Profile has a Wanted Language, a Content Type with Wanted Languages has no Subtitle Provider that can search, Subtitle search is off, or ready",
    ),
  missing: zod
    .int()
    .min(subtitlesLeadMissingMin)
    .describe("Wanted subtitles that no subtitle file or embedded track meets yet"),
  scans: zod
    .array(SubtitlesScans)
    .describe(
      "Each Storage Node with files whose audio SlipStream still has to scan, in Node order",
    ),
  uncovered: zod
    .array(zod.string())
    .describe(
      "The Content Types with Wanted Languages for which no Subtitle Provider is on with its key",
    ),
});

export type SubtitlesLead = zod.input<typeof SubtitlesLead>;
export type SubtitlesLeadOutput = zod.output<typeof SubtitlesLead>;

export const SubtitlesMemberSubtitleLanguage = zod.object({
  forced: zod.boolean(),
  language: zod.string().describe("Its language code, such as en or pt-BR"),
  reported: zod.boolean().describe("You are on an open report of it"),
});

export type SubtitlesMemberSubtitleLanguage = zod.input<typeof SubtitlesMemberSubtitleLanguage>;
export type SubtitlesMemberSubtitleLanguageOutput = zod.output<
  typeof SubtitlesMemberSubtitleLanguage
>;

export const SubtitlesMemberSubtitleItem = zod.object({
  key: zod.string(),
  languages: zod
    .array(SubtitlesMemberSubtitleLanguage)
    .describe("The languages a file of it wants, in Profile order"),
});

export type SubtitlesMemberSubtitleItem = zod.input<typeof SubtitlesMemberSubtitleItem>;
export type SubtitlesMemberSubtitleItemOutput = zod.output<typeof SubtitlesMemberSubtitleItem>;

export const SubtitlesMemberSubtitles = zod.object({
  items: zod.array(SubtitlesMemberSubtitleItem).describe("Its Playable Items"),
  left: zod.int().nullable().describe("Your subtitle reports left today; null for an Admin"),
  off: zod.boolean().describe("Subtitle reports are off"),
  resets: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When your count of today's reports starts again; null for an Admin"),
});

export type SubtitlesMemberSubtitles = zod.input<typeof SubtitlesMemberSubtitles>;
export type SubtitlesMemberSubtitlesOutput = zod.output<typeof SubtitlesMemberSubtitles>;

export const SubtitlesMyReportsChanged = zod.object({
  contentType: zod.string(),
  itemKey: zod.string(),
  workKey: zod.string(),
});

export type SubtitlesMyReportsChanged = zod.input<typeof SubtitlesMyReportsChanged>;
export type SubtitlesMyReportsChangedOutput = zod.output<typeof SubtitlesMyReportsChanged>;

export const SubtitlesNodeSettings = zod.object({
  settings: zod.array(SettingField).describe("How many audio scans the Node runs at once"),
});

export type SubtitlesNodeSettings = zod.input<typeof SubtitlesNodeSettings>;
export type SubtitlesNodeSettingsOutput = zod.output<typeof SubtitlesNodeSettings>;

export const SubtitlesProfileLanguages = zod.object({
  contentType: zod.string(),
  id: zod.uuid(),
  languages: zod.array(TargetsWantedLanguage).describe("In the Admin's order"),
  name: zod.string(),
});

export type SubtitlesProfileLanguages = zod.input<typeof SubtitlesProfileLanguages>;
export type SubtitlesProfileLanguagesOutput = zod.output<typeof SubtitlesProfileLanguages>;

export const SubtitlesStanding = zod.object({
  kind: zod
    .enum(["ready", "needs_key", "out", "rejected", "failing", "off"])
    .describe(
      "The first that applies: off, a key is needed, the key was rejected, out of downloads or rate limited, failing, ready",
    ),
  since: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the provider rejected the key, or when a failing provider started failing"),
  until: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a provider that is out accepts requests again"),
  words: zod
    .string()
    .nullable()
    .describe(
      "The provider's own words for a rejected key, or the last error of a failing provider",
    ),
});

export type SubtitlesStanding = zod.input<typeof SubtitlesStanding>;
export type SubtitlesStandingOutput = zod.output<typeof SubtitlesStanding>;

export const SubtitlesProvider = zod.object({
  account: zod
    .string()
    .nullable()
    .describe("The account the key belongs to, as the provider names it"),
  allowance: zod
    .union([SubtitlesAllowance, zod.null()])
    .describe("What the provider last reported of the key's allowance; null until it reports one"),
  hasKey: zod.boolean(),
  id: zod.string().describe("The provider, such as subdl"),
  keyPage: zod
    .url()
    .nullable()
    .describe("Where an Admin gets a key; null for a provider that needs none"),
  kinds: zod
    .array(zod.enum(["feature", "episode"]))
    .describe("What it searches: films by their ids, episodes by their series and Aired numbers"),
  name: zod.string(),
  needsKey: zod.boolean().describe("The provider needs the Admin's key"),
  on: zod.boolean(),
  plan: zod.string().nullable().describe("The account's plan, as the provider names it"),
  position: zod.int().min(1).describe("Its place in the search order"),
  state: SubtitlesStanding,
});

export type SubtitlesProvider = zod.input<typeof SubtitlesProvider>;
export type SubtitlesProviderOutput = zod.output<typeof SubtitlesProvider>;

export const SubtitlesProviderChange = zod.object({
  on: zod.boolean(),
});

export type SubtitlesProviderChange = zod.input<typeof SubtitlesProviderChange>;
export type SubtitlesProviderChangeOutput = zod.output<typeof SubtitlesProviderChange>;

export const subtitlesProviderKeyKeyMax = 256;

export const SubtitlesProviderKey = zod.object({
  key: zod.string().min(1).max(subtitlesProviderKeyKeyMax),
});

export type SubtitlesProviderKey = zod.input<typeof SubtitlesProviderKey>;
export type SubtitlesProviderKeyOutput = zod.output<typeof SubtitlesProviderKey>;

export const SubtitlesProviderList = zod.object({
  providers: zod.array(SubtitlesProvider).describe("In search order"),
});

export type SubtitlesProviderList = zod.input<typeof SubtitlesProviderList>;
export type SubtitlesProviderListOutput = zod.output<typeof SubtitlesProviderList>;

export const SubtitlesProviderOrder = zod.object({
  ids: zod.array(zod.string()).describe("Every provider's id once, in the new search order"),
});

export type SubtitlesProviderOrder = zod.input<typeof SubtitlesProviderOrder>;
export type SubtitlesProviderOrderOutput = zod.output<typeof SubtitlesProviderOrder>;

export const SubtitlesProvidersChanged = zod.object({});

export type SubtitlesProvidersChanged = zod.input<typeof SubtitlesProvidersChanged>;
export type SubtitlesProvidersChangedOutput = zod.output<typeof SubtitlesProvidersChanged>;

export const SubtitlesReportsChanged = zod.object({
  workIds: zod.array(zod.string()),
});

export type SubtitlesReportsChanged = zod.input<typeof SubtitlesReportsChanged>;
export type SubtitlesReportsChangedOutput = zod.output<typeof SubtitlesReportsChanged>;

export const SubtitlesStarted = zod.object({
  searchId: zod.uuid(),
});

export type SubtitlesStarted = zod.input<typeof SubtitlesStarted>;
export type SubtitlesStartedOutput = zod.output<typeof SubtitlesStarted>;

export const SubtitlesSubtitleReporter = zod.object({
  at: zod.iso.datetime({ offset: true }),
  name: zod.string().nullable().describe("Null when the Account is gone"),
  note: zod.string().nullable(),
  opened: zod.boolean().describe("This Account opened the report; the others joined it"),
  problem: zod.enum(["out_of_sync", "wrong_language", "wrong_item", "bad_text", "missing"]),
});

export type SubtitlesSubtitleReporter = zod.input<typeof SubtitlesSubtitleReporter>;
export type SubtitlesSubtitleReporterOutput = zod.output<typeof SubtitlesSubtitleReporter>;

export const SubtitlesSubtitleReport = zod.object({
  code: zod.string().describe("The Item's code, such as S02E03; empty for a movie"),
  files: zod.int().min(1).describe("The files the report holds"),
  forced: zod.boolean(),
  id: zod.uuid(),
  itemKey: zod.string(),
  language: zod.string(),
  reason: zod
    .union([
      zod.literal("reported_again"),
      zod.literal("has_subtitle"),
      zod.literal("not_wanted"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Why the stuck file waits for you, when its subtitle's state can't tell it"),
  replacedAfterSeconds: zod
    .int()
    .nullable()
    .describe(
      "How long after SlipStream replaced the subtitles the report came, for reported_again",
    ),
  reporters: zod.array(SubtitlesSubtitleReporter).describe("In the order they filed"),
  servers: zod
    .array(zod.string())
    .describe("The Media Servers covering a has_subtitle file's root"),
  stage: zod.enum(["searching", "needs_you"]),
  stuckFile: zod.uuid().nullable().describe("The first file that waits for you"),
});

export type SubtitlesSubtitleReport = zod.input<typeof SubtitlesSubtitleReport>;
export type SubtitlesSubtitleReportOutput = zod.output<typeof SubtitlesSubtitleReport>;

export const subtitlesSubtitleReportBodyContentTypeMax = 64;

export const subtitlesSubtitleReportBodyItemKeyMax = 200;

export const subtitlesSubtitleReportBodyLanguageMax = 64;

export const subtitlesSubtitleReportBodyNoteMax = 200;

export const subtitlesSubtitleReportBodyWorkKeyMax = 200;

export const SubtitlesSubtitleReportBody = zod.object({
  contentType: zod.string().max(subtitlesSubtitleReportBodyContentTypeMax),
  forced: zod.boolean(),
  itemKey: zod.string().max(subtitlesSubtitleReportBodyItemKeyMax),
  language: zod
    .string()
    .max(subtitlesSubtitleReportBodyLanguageMax)
    .describe("Its language code, such as en or pt-BR"),
  note: zod.string().max(subtitlesSubtitleReportBodyNoteMax).exactOptional(),
  problem: zod.enum(["out_of_sync", "wrong_language", "wrong_item", "bad_text", "missing"]),
  workKey: zod.string().max(subtitlesSubtitleReportBodyWorkKeyMax),
});

export type SubtitlesSubtitleReportBody = zod.input<typeof SubtitlesSubtitleReportBody>;
export type SubtitlesSubtitleReportBodyOutput = zod.output<typeof SubtitlesSubtitleReportBody>;

export const SubtitlesSubtitleSettings = zod.object({
  lead: SubtitlesLead,
  profiles: zod
    .array(SubtitlesProfileLanguages)
    .describe("Each Profile with a Wanted Language, by name"),
  settings: zod
    .array(SettingField)
    .describe("Subtitle search, upgrades and how often it runs, then the settings under Details"),
});

export type SubtitlesSubtitleSettings = zod.input<typeof SubtitlesSubtitleSettings>;
export type SubtitlesSubtitleSettingsOutput = zod.output<typeof SubtitlesSubtitleSettings>;

export const subtitlesUploadNameMax = 255;

export const SubtitlesUpload = zod.object({
  bytes: zod.string().describe("The file, in base64"),
  name: zod
    .string()
    .min(1)
    .max(subtitlesUploadNameMax)
    .describe("The file's name, whose extension says its format"),
});

export type SubtitlesUpload = zod.input<typeof SubtitlesUpload>;
export type SubtitlesUploadOutput = zod.output<typeof SubtitlesUpload>;

export const SubtitlesValuesBody = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type SubtitlesValuesBody = zod.input<typeof SubtitlesValuesBody>;
export type SubtitlesValuesBodyOutput = zod.output<typeof SubtitlesValuesBody>;

export const SubtitlesWorkSubtitles = zod.object({
  files: zod.array(SubtitlesFileSubtitles),
  reports: zod.array(SubtitlesSubtitleReport).describe("The Work's open subtitle reports"),
});

export type SubtitlesWorkSubtitles = zod.input<typeof SubtitlesWorkSubtitles>;
export type SubtitlesWorkSubtitlesOutput = zod.output<typeof SubtitlesWorkSubtitles>;

export const SupersededReplacement = zod.object({
  address: zod.string(),
  key: zod.string(),
});

export type SupersededReplacement = zod.input<typeof SupersededReplacement>;
export type SupersededReplacementOutput = zod.output<typeof SupersededReplacement>;

export const SupersededView = zod.object({
  at: zod.iso.datetime({ offset: true }).exactOptional(),
  replacement: SupersededReplacement.exactOptional(),
  state: zod.enum(["none", "unproven", "proven", "stopped", "retired"]),
  worker: zod.string().exactOptional(),
  workerId: zod.string().exactOptional(),
});

export type SupersededView = zod.input<typeof SupersededView>;
export type SupersededViewOutput = zod.output<typeof SupersededView>;

export const SystemBuild = zod.object({
  commit: zod.string().exactOptional(),
  fingerprint: zod.string().exactOptional(),
  libtorrent: zod.string().exactOptional(),
  nativeBundle: zod.string().exactOptional(),
  stamped: zod.boolean(),
  target: zod.string().exactOptional(),
  version: zod.string().exactOptional(),
});

export type SystemBuild = zod.input<typeof SystemBuild>;
export type SystemBuildOutput = zod.output<typeof SystemBuild>;

export const SystemConfigSection = zod.object({
  fields: zod.array(SettingField),
  id: zod.enum(["web", "log", "torrent", "backups", "converting"]),
});

export type SystemConfigSection = zod.input<typeof SystemConfigSection>;
export type SystemConfigSectionOutput = zod.output<typeof SystemConfigSection>;

export const SystemHealth = zod.object({
  status: zod.enum(["ok"]),
});

export type SystemHealth = zod.input<typeof SystemHealth>;
export type SystemHealthOutput = zod.output<typeof SystemHealth>;

export const SystemHttpFacts = zod.object({
  configured: zod
    .string()
    .describe("http.listen at start; listeners.http differs after a fallback to a later port"),
});

export type SystemHttpFacts = zod.input<typeof SystemHttpFacts>;
export type SystemHttpFactsOutput = zod.output<typeof SystemHttpFacts>;

export const SystemListeners = zod.object({
  control: zod.string(),
  http: zod.string(),
  link: zod.string(),
  torrent: zod.string(),
});

export type SystemListeners = zod.input<typeof SystemListeners>;
export type SystemListenersOutput = zod.output<typeof SystemListeners>;

export const SystemLogRecord = zod.object({
  attrs: zod.unknown().describe("The record's other attributes"),
  level: zod.enum(["debug", "info", "warn", "error"]),
  msg: zod.string(),
  seq: zod.int(),
  subsystem: zod.string(),
  time: zod.iso.datetime({ offset: true }),
});

export type SystemLogRecord = zod.input<typeof SystemLogRecord>;
export type SystemLogRecordOutput = zod.output<typeof SystemLogRecord>;

export const SystemLogReset = zod.object({
  reason: zod.enum(["lapped", "restarted"]),
  startedAt: zod.iso.datetime({ offset: true }).describe("When the serving process started"),
});

export type SystemLogReset = zod.input<typeof SystemLogReset>;
export type SystemLogResetOutput = zod.output<typeof SystemLogReset>;

export const SystemMoving = zod.object({
  peer: zod
    .string()
    .exactOptional()
    .describe("The other machine's name; absent on a Serving Worker"),
  side: zod
    .enum(["sender", "receiver", "serving"])
    .describe(
      "sender is the Controller giving the library, receiver the Node taking it, serving a Serving Worker of the Controller giving it",
    ),
  stage: zod
    .enum([
      "pausing",
      "freezing",
      "shipping",
      "committed",
      "stepping-down",
      "aborted",
      "abandoned",
      "receiving",
      "staged",
      "swapping",
      "swapped",
      "going",
      "swapping-back",
    ])
    .exactOptional()
    .describe("Absent on a Serving Worker"),
  until: zod.iso.datetime({ offset: true }).describe("When the pause should end"),
});

export type SystemMoving = zod.input<typeof SystemMoving>;
export type SystemMovingOutput = zod.output<typeof SystemMoving>;

export const SystemNodeConfig = zod.object({
  sections: zod.array(SystemConfigSection),
});

export type SystemNodeConfig = zod.input<typeof SystemNodeConfig>;
export type SystemNodeConfigOutput = zod.output<typeof SystemNodeConfig>;

export const SystemPasskeys = zod.object({
  available: zod.boolean(),
  reason: zod
    .enum(["ip_address", "plain_http", "not_a_domain"])
    .exactOptional()
    .describe(
      "Why it can't: an IP address, a name over plain HTTP other than localhost, or a host that isn't a domain name",
    ),
});

export type SystemPasskeys = zod.input<typeof SystemPasskeys>;
export type SystemPasskeysOutput = zod.output<typeof SystemPasskeys>;

export const SystemRemoved = zod.object({
  at: zod.iso.datetime({ offset: true }),
  controller: zod.string().describe("The name of the Controller that removed the Node"),
});

export type SystemRemoved = zod.input<typeof SystemRemoved>;
export type SystemRemovedOutput = zod.output<typeof SystemRemoved>;

export const SystemReport = zod.object({
  build: SystemBuild,
  dataDir: zod.string(),
  http: SystemHttpFacts,
  listeners: SystemListeners,
  logsDir: zod.string(),
  pid: zod.int(),
  seed: zod.string(),
  startedAt: zod.iso.datetime({ offset: true }),
});

export type SystemReport = zod.input<typeof SystemReport>;
export type SystemReportOutput = zod.output<typeof SystemReport>;

export const SystemRestarting = zod.object({
  boundPort: zod.int().describe("The port the stopping process serves on"),
  nextPort: zod
    .int()
    .exactOptional()
    .describe("The port the successor binds, when http.listen waits for this restart"),
  startedAt: zod.iso
    .datetime({ offset: true })
    .describe("When the stopping process started; its successor's startedAt is later"),
});

export type SystemRestarting = zod.input<typeof SystemRestarting>;
export type SystemRestartingOutput = zod.output<typeof SystemRestarting>;

export const SystemStatus = zod.object({
  claim: zod.enum(["unclaimed", "controller", "worker"]),
  handover: SystemMoving.exactOptional().describe(
    "Set while this Node or its Controller is changing the Controller",
  ),
  passkeys: SystemPasskeys.describe("Whether passkeys work at the address this request used"),
  removed: SystemRemoved.exactOptional().describe(
    "Set on a Node its Controller removed, until it joins again",
  ),
  startedAt: zod.iso
    .datetime({ offset: true })
    .describe(
      "When this process started. A page waiting out a restart reads a later one once the Node is back",
    ),
  superseded: zod
    .boolean()
    .exactOptional()
    .describe(
      "Whether a restore on another machine replaced this Controller, or an Admin stopped or retired it",
    ),
});

export type SystemStatus = zod.input<typeof SystemStatus>;
export type SystemStatusOutput = zod.output<typeof SystemStatus>;

export const targetsAdviceSurroundOnlyLosslessMin = 0;

export const targetsAdviceTranscodedPlaysMin = 0;

export const targetsAdviceWorksMin = 0;

export const TargetsAdvice = zod.object({
  suggest: zod
    .union([zod.literal("ac3"), zod.literal("stereo"), zod.literal(null)])
    .nullable()
    .describe("The added track that would help; null for none"),
  surroundOnlyLossless: zod
    .int()
    .min(targetsAdviceSurroundOnlyLosslessMin)
    .describe("Of those, Works whose only surround tracks are TrueHD or DTS"),
  transcodedPlays: zod
    .int()
    .min(targetsAdviceTranscodedPlaysMin)
    .nullable()
    .describe(
      "Plays of its files in the last 30 days that transcoded for audio; null with no Media Server",
    ),
  works: zod.int().min(targetsAdviceWorksMin).describe("Works with a file filling the Target"),
});

export type TargetsAdvice = zod.input<typeof TargetsAdvice>;
export type TargetsAdviceOutput = zod.output<typeof TargetsAdvice>;

export const TargetsAnyCut = zod.object({
  kind: zod.enum(["any"]).describe("Any cut: one file per Target, of whatever cut"),
});

export type TargetsAnyCut = zod.input<typeof TargetsAnyCut>;
export type TargetsAnyCutOutput = zod.output<typeof TargetsAnyCut>;

export const targetsBackfillRestNewNameMax = 100;

export const TargetsBackfillRest = zod.object({
  newName: zod
    .string()
    .max(targetsBackfillRestNewNameMax)
    .exactOptional()
    .describe(
      "The name of a new Profile, the old one without the made-from Target, that the rest move to",
    ),
  profileId: zod.uuid().exactOptional().describe("An existing Profile the rest move to"),
});

export type TargetsBackfillRest = zod.input<typeof TargetsBackfillRest>;
export type TargetsBackfillRestOutput = zod.output<typeof TargetsBackfillRest>;

export const TargetsBackfill = zod.object({
  convert: zod.array(zod.uuid()).describe("The Works to convert"),
  default: zod.uuid().describe("The Profile new Works take"),
  rest: TargetsBackfillRest.describe("Where the other Works go"),
});

export type TargetsBackfill = zod.input<typeof TargetsBackfill>;
export type TargetsBackfillOutput = zod.output<typeof TargetsBackfill>;

export const TargetsNamed = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type TargetsNamed = zod.input<typeof TargetsNamed>;
export type TargetsNamedOutput = zod.output<typeof TargetsNamed>;

export const TargetsCause = zod.object({
  class: zod
    .enum([
      "h264_8",
      "hevc_8",
      "hevc_10",
      "av1_8",
      "av1_10",
      "hdr10",
      "hlg",
      "dv5",
      "dv81",
      "decode_sdr",
      "decode_hdr10",
    ])
    .describe("The source class it covers"),
  count: zod.int().min(1).describe("The Conversions waiting on it"),
  node: zod
    .union([TargetsNamed, zod.null()])
    .describe("The Node its sentence names; null when none"),
  notifiedAt: zod.iso.datetime({ offset: true }).describe("When the Admin was notified"),
  shape: zod.string().describe("The settings shape it covers, such as h264.8.sdr.bt2390"),
  why: zod.enum([
    "no_role",
    "lapsed",
    "runs_elsewhere",
    "pinned_elsewhere",
    "failed_here",
    "untested",
    "test_failed",
    "retesting",
    "proof_lost",
    "processor_off",
    "none_online",
    "no_holder",
  ]),
});

export type TargetsCause = zod.input<typeof TargetsCause>;
export type TargetsCauseOutput = zod.output<typeof TargetsCause>;

export const TargetsChanged = zod.object({
  workIds: zod.array(zod.string()),
});

export type TargetsChanged = zod.input<typeof TargetsChanged>;
export type TargetsChangedOutput = zod.output<typeof TargetsChanged>;

export const targetsConversionSpecKbpsMin = 100;
export const targetsConversionSpecKbpsMax = 200000;

export const TargetsConversionSpec = zod.object({
  audio: zod.enum(["copy", "stereo_aac", "ac3_51_and_stereo_aac"]),
  codec: zod.enum(["h264", "hevc", "av1"]),
  container: zod.enum(["mkv", "mp4"]),
  curve: zod
    .enum(["bt2390", "hable", "mobius", "reinhard"])
    .describe("The tone mapping curve from HDR to SDR"),
  depth: zod.union([zod.literal(8), zod.literal(10)]),
  dropCommentary: zod.boolean(),
  kbps: zod
    .int()
    .min(targetsConversionSpecKbpsMin)
    .max(targetsConversionSpecKbpsMax)
    .describe("The video bitrate at maxHeight"),
  keepDolbyVision: zod.boolean(),
  maxHeight: zod
    .union([zod.literal(2160), zod.literal(1080), zod.literal(720), zod.literal(480)])
    .describe("The largest output height. A wider picture fits the 16:9 box of that height"),
  range: zod
    .enum(["sdr", "hdr10", "source"])
    .describe("source keeps the source's range, with HDR10+ written as HDR10"),
  runOnNodeId: zod
    .uuid()
    .nullable()
    .describe("The one Node its Conversions run on; null for any Node that can"),
});

export type TargetsConversionSpec = zod.input<typeof TargetsConversionSpec>;
export type TargetsConversionSpecOutput = zod.output<typeof TargetsConversionSpec>;

export const targetsConversionViewKbpsMin = 100;
export const targetsConversionViewKbpsMax = 200000;

export const targetsConversionViewOlderMin = 0;

export const TargetsConversionView = zod.object({
  audio: zod.enum(["copy", "stereo_aac", "ac3_51_and_stereo_aac"]),
  causes: zod.array(TargetsCause).describe("Why no Node can convert some of its Conversions"),
  codec: zod.enum(["h264", "hevc", "av1"]),
  container: zod.enum(["mkv", "mp4"]),
  curve: zod
    .enum(["bt2390", "hable", "mobius", "reinhard"])
    .describe("The tone mapping curve from HDR to SDR"),
  depth: zod.union([zod.literal(8), zod.literal(10)]),
  dropCommentary: zod.boolean(),
  kbps: zod
    .int()
    .min(targetsConversionViewKbpsMin)
    .max(targetsConversionViewKbpsMax)
    .describe("The video bitrate at maxHeight"),
  keepDolbyVision: zod.boolean(),
  maxHeight: zod
    .union([zod.literal(2160), zod.literal(1080), zod.literal(720), zod.literal(480)])
    .describe("The largest output height. A wider picture fits the 16:9 box of that height"),
  older: zod
    .int()
    .min(targetsConversionViewOlderMin)
    .describe("Made files the Target's older settings made"),
  range: zod
    .enum(["sdr", "hdr10", "source"])
    .describe("source keeps the source's range, with HDR10+ written as HDR10"),
  runOnNodeId: zod.uuid().nullable().describe("null for any Node that can"),
  version: zod.int().min(1).describe("Rises with each change of the settings, not of Run on"),
});

export type TargetsConversionView = zod.input<typeof TargetsConversionView>;
export type TargetsConversionViewOutput = zod.output<typeof TargetsConversionView>;

export const targetsCutContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const TargetsCut = zod.object({
  aliases: zod
    .array(zod.string())
    .describe(
      "The phrases that name it in a title or file name, a custom cut's name first; Standard is read where none is named",
    ),
  contentType: zod
    .string()
    .regex(targetsCutContentTypeRegExp)
    .exactOptional()
    .describe("The Content Type that adds it, for origin type"),
  key: zod.string(),
  name: zod.string(),
  origin: zod
    .enum(["builtin", "type", "custom"])
    .describe("Built into SlipStream, added by a Content Type, or added by an Admin"),
});

export type TargetsCut = zod.input<typeof TargetsCut>;
export type TargetsCutOutput = zod.output<typeof TargetsCut>;

export const TargetsCutChange = zod.object({
  cut: TargetsCut,
  impact: TargetsImpact,
});

export type TargetsCutChange = zod.input<typeof TargetsCutChange>;
export type TargetsCutChangeOutput = zod.output<typeof TargetsCutChange>;

export const TargetsCutList = zod.object({
  cuts: zod
    .array(TargetsCut)
    .describe(
      "The built-in cuts, Standard first, then each Content Type's by type, then the custom ones by name",
    ),
});

export type TargetsCutList = zod.input<typeof TargetsCutList>;
export type TargetsCutListOutput = zod.output<typeof TargetsCutList>;

export const TargetsNamedCuts = zod.object({
  cuts: zod.array(zod.string()).min(1).describe("Cut keys in list order"),
  kind: zod
    .enum(["cuts"])
    .describe(
      "Named cuts: with Standard, each other cut once a release or file of it turns up for an Item; without it, every cut every time",
    ),
});

export type TargetsNamedCuts = zod.input<typeof TargetsNamedCuts>;
export type TargetsNamedCutsOutput = zod.output<typeof TargetsNamedCuts>;

export const TargetsEditions = zod.discriminatedUnion("kind", [TargetsAnyCut, TargetsNamedCuts]);

export type TargetsEditions = zod.input<typeof TargetsEditions>;
export type TargetsEditionsOutput = zod.output<typeof TargetsEditions>;

export const targetsEntryGraceSecondsMin = 3600;
export const targetsEntryGraceSecondsMax = 7776000;

export const TargetsEntry = zod.object({
  fromTargetId: zod
    .uuid()
    .exactOptional()
    .describe(
      "For derive and download_then_derive: the Target above it whose file it is made from",
    ),
  graceSeconds: zod
    .int()
    .min(targetsEntryGraceSecondsMin)
    .max(targetsEntryGraceSecondsMax)
    .exactOptional()
    .describe(
      "For download_then_derive: how long SlipStream searches for a download before it makes the file",
    ),
  sourcing: zod
    .enum(["download", "derive", "download_then_derive"])
    .describe(
      "How the Target gets its file: download, made from another Target's file (derive), or downloaded, or made from another Target's file after a wait (download_then_derive)",
    ),
  targetId: zod.uuid(),
});

export type TargetsEntry = zod.input<typeof TargetsEntry>;
export type TargetsEntryOutput = zod.output<typeof TargetsEntry>;

export const targetsEstimateBytesMin = 0;

export const targetsEstimateMibPerMinuteMin = 0;

export const TargetsEstimate = zod.object({
  bytes: zod
    .int()
    .min(targetsEstimateBytesMin)
    .nullable()
    .describe("That rate over the runtime of the Profile's Works, null with no estimate yet"),
  mibPerMinute: zod
    .number()
    .min(targetsEstimateMibPerMinuteMin)
    .nullable()
    .describe("What the files filling the Target average, null with no estimate yet"),
  targetId: zod.uuid(),
});

export type TargetsEstimate = zod.input<typeof TargetsEstimate>;
export type TargetsEstimateOutput = zod.output<typeof TargetsEstimate>;

export const TargetsFilter = zod.object({
  attribute: zod.enum(["hdr", "video_codec", "audio_codec", "channels", "language"]),
  mode: zod
    .enum(["only", "not"])
    .describe(
      "only passes a fact that has one of the values, and not passes a fact that has none of them; an unknown fact passes either mode",
    ),
  values: zod
    .array(zod.string())
    .min(1)
    .describe("The attribute's values by name; a language is an ISO 639 code or original"),
});

export type TargetsFilter = zod.input<typeof TargetsFilter>;
export type TargetsFilterOutput = zod.output<typeof TargetsFilter>;

export const TargetsFormatScore = zod.object({
  formatId: zod.uuid(),
  score: zod.int().describe("Added to a Release's score when it matches the Custom Format"),
});

export type TargetsFormatScore = zod.input<typeof TargetsFormatScore>;
export type TargetsFormatScoreOutput = zod.output<typeof TargetsFormatScore>;

export const TargetsMkvmergeMissing = zod.object({
  name: zod.string(),
  nodeId: zod.uuid(),
  os: zod
    .string()
    .describe(
      "The Node's operating system as Go names it, such as linux, darwin or windows; empty while its link is down",
    ),
});

export type TargetsMkvmergeMissing = zod.input<typeof TargetsMkvmergeMissing>;
export type TargetsMkvmergeMissingOutput = zod.output<typeof TargetsMkvmergeMissing>;

export const targetsNewCutAliasesMax = 20;

export const targetsNewCutNameMax = 100;

export const TargetsNewCut = zod.object({
  aliases: zod
    .array(zod.string())
    .max(targetsNewCutAliasesMax)
    .exactOptional()
    .describe("Other phrases that name it in a title; its name always does"),
  name: zod
    .string()
    .min(1)
    .max(targetsNewCutNameMax)
    .describe("Its key is the name's words in lower case joined by hyphens, fixed once made"),
});

export type TargetsNewCut = zod.input<typeof TargetsNewCut>;
export type TargetsNewCutOutput = zod.output<typeof TargetsNewCut>;

export const targetsNewProfileContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const targetsNewProfileNameMax = 100;

export const TargetsNewProfile = zod.object({
  backfill: TargetsBackfill.exactOptional().describe(
    "A replace that adds a made-from Target only: which Works to convert, where the rest go, and the default for new Works",
  ),
  contentType: zod.string().regex(targetsNewProfileContentTypeRegExp),
  editions: TargetsEditions,
  languages: zod
    .array(TargetsWantedLanguage)
    .describe(
      "In the Admin's order, each language once as full and once as forced only at most; none for a Content Type without subtitles",
    ),
  name: zod.string().min(1).max(targetsNewProfileNameMax),
  targets: zod
    .array(TargetsEntry)
    .describe("In Profile order; none is a Profile whose Works need no files"),
});

export type TargetsNewProfile = zod.input<typeof TargetsNewProfile>;
export type TargetsNewProfileOutput = zod.output<typeof TargetsNewProfile>;

export const targetsNewScoresIncrementDefault = 1;

export const TargetsNewScores = zod.object({
  formats: zod.array(TargetsFormatScore).nullish().describe("A Custom Format left out scores 0"),
  increment: zod
    .int()
    .min(1)
    .default(targetsNewScoresIncrementDefault)
    .describe("How far a Release's score must pass the file's to replace it in the same tier"),
  minimum: zod.int().exactOptional().describe("A Release scoring below it isn't grabbed"),
  upgradeUntil: zod
    .int()
    .exactOptional()
    .describe(
      "A file at or past the cutoff upgrades to better-scored Releases until it scores this",
    ),
});

export type TargetsNewScores = zod.input<typeof TargetsNewScores>;
export type TargetsNewScoresOutput = zod.output<typeof TargetsNewScores>;

export const targetsSizeMaxMin = 0;

export const targetsSizeMinMin = 0;

export const TargetsSize = zod.object({
  max: zod.number().min(targetsSizeMaxMin).nullable().describe("MiB per minute; null is no limit"),
  min: zod
    .number()
    .min(targetsSizeMinMin)
    .describe("MiB per minute of the runtime the file covers"),
  quality: zod.enum([
    "sdtv",
    "dvd",
    "webrip-480p",
    "hdtv-720p",
    "webrip-720p",
    "webdl-720p",
    "bluray-720p",
    "hdtv-1080p",
    "webrip-1080p",
    "webdl-1080p",
    "bluray-1080p",
    "remux-1080p",
    "hdtv-2160p",
    "webrip-2160p",
    "webdl-2160p",
    "bluray-2160p",
    "remux-2160p",
    "cam",
  ]),
});

export type TargetsSize = zod.input<typeof TargetsSize>;
export type TargetsSizeOutput = zod.output<typeof TargetsSize>;

export const targetsStepsAc3KbpsMin = 192;
export const targetsStepsAc3KbpsMax = 640;

export const targetsStepsLoudnessLufsMin = -70;
export const targetsStepsLoudnessLufsMax = -5;

export const targetsStepsLoudnessRangeMax = 50;

export const targetsStepsStereoKbpsMin = 96;
export const targetsStepsStereoKbpsMax = 320;

export const targetsStepsTruePeakDbMin = -9;
export const targetsStepsTruePeakDbMax = 0;

export const TargetsSteps = zod.object({
  ac3Kbps: zod.int().min(targetsStepsAc3KbpsMin).max(targetsStepsAc3KbpsMax),
  addAc3: zod
    .boolean()
    .describe(
      "Add a 5.1 Dolby Digital track when the main track is surround and its language has no Dolby Digital surround track",
    ),
  addStereo: zod.boolean().describe("Add a stereo track at an even loudness"),
  container: zod
    .enum(["keep", "mkv", "mp4"])
    .describe(
      "keep leaves the container as downloaded, except one that can't hold the added tracks",
    ),
  dolbyVision7To81: zod.boolean().describe("Convert Dolby Vision Profile 7 to Profile 8.1"),
  dropCommentary: zod.boolean(),
  dropLanguages: zod
    .boolean()
    .describe("Drop audio in languages the Target's Audio language filter refuses"),
  loudnessLufs: zod
    .number()
    .min(targetsStepsLoudnessLufsMin)
    .max(targetsStepsLoudnessLufsMax)
    .describe("The stereo track's loudness target, in LUFS"),
  loudnessRange: zod
    .number()
    .min(1)
    .max(targetsStepsLoudnessRangeMax)
    .describe("The stereo track's loudness range, in LU"),
  runOnNodeId: zod
    .uuid()
    .nullable()
    .describe("The one Node its files are adjusted on; null for any Node that can"),
  stereoKbps: zod.int().min(targetsStepsStereoKbpsMin).max(targetsStepsStereoKbpsMax),
  truePeakDb: zod
    .number()
    .min(targetsStepsTruePeakDbMin)
    .max(targetsStepsTruePeakDbMax)
    .describe("The stereo track's true peak limit, in dBTP"),
});

export type TargetsSteps = zod.input<typeof TargetsSteps>;
export type TargetsStepsOutput = zod.output<typeof TargetsSteps>;

export const targetsNewTargetHoldSecondsMin = 0;
export const targetsNewTargetHoldSecondsMax = 604800;
export const targetsNewTargetHoldSecondsMultipleOf = 60;

export const targetsNewTargetNameMax = 100;

export const targetsNewTargetPropersDefault = `prefer_and_upgrade`;

export const TargetsNewTarget = zod.object({
  adjust: zod
    .array(zod.uuid())
    .nullish()
    .describe("A replace only: the Works whose downloaded files to adjust by the choices"),
  conversion: TargetsConversionSpec.exactOptional().describe(
    "Its Conversion settings; null or left out for none",
  ),
  cutoff: zod
    .enum([
      "sdtv",
      "dvd",
      "webrip-480p",
      "hdtv-720p",
      "webrip-720p",
      "webdl-720p",
      "bluray-720p",
      "hdtv-1080p",
      "webrip-1080p",
      "webdl-1080p",
      "bluray-1080p",
      "remux-1080p",
      "hdtv-2160p",
      "webrip-2160p",
      "webdl-2160p",
      "bluray-2160p",
      "remux-2160p",
      "cam",
    ])
    .describe("Any quality of the tier at which a file is final"),
  filters: zod.array(TargetsFilter).nullish().describe("An attribute left out is Any"),
  holdSeconds: zod
    .int()
    .min(targetsNewTargetHoldSecondsMin)
    .max(targetsNewTargetHoldSecondsMax)
    .multipleOf(targetsNewTargetHoldSecondsMultipleOf)
    .exactOptional()
    .describe(
      "How long an automatic grab waits after a Release's publish time for a better one, in whole minutes; left out, 0 grabs at once. Changing only the Hold changes no Work",
    ),
  name: zod.string().min(1).max(targetsNewTargetNameMax),
  propers: zod
    .enum(["prefer_and_upgrade", "prefer_no_upgrade", "dont_prefer"])
    .default(targetsNewTargetPropersDefault)
    .describe(
      "prefer_and_upgrade ranks propers and repacks higher and has one replace a file of its Quality even past the cutoff. prefer_no_upgrade only ranks them higher. dont_prefer leaves them to the scores",
    ),
  remake: zod
    .array(zod.uuid())
    .nullish()
    .describe(
      "A replace only: the Works whose files the Target's older Conversion settings made, to make again",
    ),
  scores: TargetsNewScores.exactOptional().describe(
    "Left out, every score is 0 and the increment is 1",
  ),
  sizes: zod
    .array(TargetsSize)
    .nullish()
    .describe("An accepted quality left out takes its floor and no maximum"),
  steps: TargetsSteps.exactOptional().describe(
    "Its After download choices; null or left out for none",
  ),
  tiers: zod
    .array(zod.array(zod.string()).nullable())
    .min(1)
    .describe("Quality keys, best tier first; a tier's qualities rank as equal"),
});

export type TargetsNewTarget = zod.input<typeof TargetsNewTarget>;
export type TargetsNewTargetOutput = zod.output<typeof TargetsNewTarget>;

export const TargetsNewWants = zod.object({
  editions: zod
    .union([TargetsEditions, zod.null()])
    .describe("The Work's own Edition list, or null for its Profile's"),
});

export type TargetsNewWants = zod.input<typeof TargetsNewWants>;
export type TargetsNewWantsOutput = zod.output<typeof TargetsNewWants>;

export const TargetsPreset = zod.object({
  key: zod.enum(["disc-or-resolution", "anything-better", "resolution-only"]),
  name: zod.string(),
  tiers: zod
    .array(zod.array(zod.string()).nullable())
    .describe(
      "Every quality, best tier first. To apply the preset to chosen qualities, keep only those qualities in these tiers. For no upgrades, put the cutoff at the bottom tier",
    ),
});

export type TargetsPreset = zod.input<typeof TargetsPreset>;
export type TargetsPresetOutput = zod.output<typeof TargetsPreset>;

export const TargetsProblem = zod.object({
  code: zod.enum([
    "codec_filtered",
    "range_from_sdr",
    "outside_size",
    "container_audio",
    "quality_unranked",
    "steps_audio_filtered",
  ]),
  facts: zod.record(zod.string(), zod.string()).describe("What its words name, by key"),
  field: zod
    .string()
    .describe(
      "The setting it is about, such as codec, or steps.addStereo for an After download choice",
    ),
});

export type TargetsProblem = zod.input<typeof TargetsProblem>;
export type TargetsProblemOutput = zod.output<typeof TargetsProblem>;

export const targetsProfileContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const targetsProfileWorksMin = 0;

export const TargetsProfile = zod.object({
  contentType: zod.string().regex(targetsProfileContentTypeRegExp),
  default: zod.boolean().describe("Whether a Work added with no Profile uses it"),
  editions: TargetsEditions,
  id: zod.uuid(),
  languages: zod
    .array(TargetsWantedLanguage)
    .describe("The subtitle languages its Works' files want, in the Admin's order"),
  name: zod.string(),
  targets: zod
    .array(TargetsEntry)
    .describe("In Profile order: a file is named after the first Target it is the file for"),
  works: zod.int().min(targetsProfileWorksMin).describe("The Works that use it"),
});

export type TargetsProfile = zod.input<typeof TargetsProfile>;
export type TargetsProfileOutput = zod.output<typeof TargetsProfile>;

export const TargetsProfileChange = zod.object({
  impact: TargetsImpact,
  profile: TargetsProfile,
});

export type TargetsProfileChange = zod.input<typeof TargetsProfileChange>;
export type TargetsProfileChangeOutput = zod.output<typeof TargetsProfileChange>;

export const targetsProfileDetailContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const targetsProfileDetailWorksMin = 0;

export const TargetsProfileDetail = zod.object({
  contentType: zod.string().regex(targetsProfileDetailContentTypeRegExp),
  default: zod.boolean().describe("Whether a Work added with no Profile uses it"),
  editions: TargetsEditions,
  estimates: zod
    .array(TargetsEstimate)
    .describe(
      "One per Target, in Profile order. A Target no file of known runtime fills yet has no estimate",
    ),
  id: zod.uuid(),
  languages: zod
    .array(TargetsWantedLanguage)
    .describe("The subtitle languages its Works' files want, in the Admin's order"),
  name: zod.string(),
  targets: zod
    .array(TargetsEntry)
    .describe("In Profile order: a file is named after the first Target it is the file for"),
  works: zod.int().min(targetsProfileDetailWorksMin).describe("The Works that use it"),
});

export type TargetsProfileDetail = zod.input<typeof TargetsProfileDetail>;
export type TargetsProfileDetailOutput = zod.output<typeof TargetsProfileDetail>;

export const TargetsProfileList = zod.object({
  profiles: zod.array(TargetsProfile).describe("By Content Type, then name"),
});

export type TargetsProfileList = zod.input<typeof TargetsProfileList>;
export type TargetsProfileListOutput = zod.output<typeof TargetsProfileList>;

export const TargetsProfileRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type TargetsProfileRef = zod.input<typeof TargetsProfileRef>;
export type TargetsProfileRefOutput = zod.output<typeof TargetsProfileRef>;

export const targetsQualityFloorMin = 0;

export const TargetsQuality = zod.object({
  cinema: zod
    .boolean()
    .describe("A cinema recording: kept out of a Target unless an Admin adds it"),
  floor: zod
    .number()
    .min(targetsQualityFloorMin)
    .describe("A new Target's minimum size, in MiB per minute"),
  key: zod.enum([
    "sdtv",
    "dvd",
    "webrip-480p",
    "hdtv-720p",
    "webrip-720p",
    "webdl-720p",
    "bluray-720p",
    "hdtv-1080p",
    "webrip-1080p",
    "webdl-1080p",
    "bluray-1080p",
    "remux-1080p",
    "hdtv-2160p",
    "webrip-2160p",
    "webdl-2160p",
    "bluray-2160p",
    "remux-2160p",
    "cam",
  ]),
  name: zod.string(),
  resolution: zod
    .union([
      zod.literal("2160p"),
      zod.literal("1080p"),
      zod.literal("720p"),
      zod.literal("480p"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Null for cinema sources"),
  source: zod.enum(["tv", "hdtv", "dvd", "webrip", "webdl", "bluray", "remux", "cinema"]),
});

export type TargetsQuality = zod.input<typeof TargetsQuality>;
export type TargetsQualityOutput = zod.output<typeof TargetsQuality>;

export const TargetsQualityList = zod.object({
  presets: zod.array(TargetsPreset).describe("The default first"),
  qualities: zod.array(TargetsQuality).describe("Low to high, the presets' default order"),
});

export type TargetsQualityList = zod.input<typeof TargetsQualityList>;
export type TargetsQualityListOutput = zod.output<typeof TargetsQualityList>;

export const TargetsScores = zod.object({
  formats: zod
    .array(TargetsFormatScore)
    .describe("Every Custom Format the Target scores; a format left out scores 0"),
  increment: zod
    .int()
    .min(1)
    .describe("How far a Release's score must pass the file's to replace it in the same tier"),
  minimum: zod.int().describe("A Release scoring below it isn't grabbed"),
  upgradeUntil: zod
    .int()
    .describe(
      "A file at or past the cutoff upgrades to better-scored Releases until it scores this",
    ),
});

export type TargetsScores = zod.input<typeof TargetsScores>;
export type TargetsScoresOutput = zod.output<typeof TargetsScores>;

export const targetsStepsViewAdjustedFilesMin = 0;

export const targetsStepsViewNotAdjustedMin = 0;

export const targetsStepsViewOlderFilesMin = 0;

export const targetsStepsViewStaysMkvMin = 0;

export const TargetsStepsView = zod.object({
  adjustedFiles: zod
    .int()
    .min(targetsStepsViewAdjustedFilesMin)
    .describe("Files SlipStream adjusted"),
  advice: TargetsAdvice,
  dolbyVision7Proved: zod
    .boolean()
    .describe(
      "An online Node with the Converting Role has proved converting Dolby Vision Profile 7 to Profile 8.1",
    ),
  mkvmergeMissing: zod
    .array(TargetsMkvmergeMissing)
    .describe(
      "Online Nodes with the Converting Role whose Dolby Vision Profile 7 test run found no MKVToolNix",
    ),
  noNode: zod.boolean().describe("No online Node has the Converting Role"),
  notAdjusted: zod
    .int()
    .min(targetsStepsViewNotAdjustedMin)
    .describe("Works whose files the choices would change and that aren't adjusted"),
  olderFiles: zod
    .int()
    .min(targetsStepsViewOlderFilesMin)
    .describe("Files adjusted by older choices"),
  staysMkv: zod
    .int()
    .min(targetsStepsViewStaysMkvMin)
    .describe("Works whose files stay MKV when MP4 is chosen"),
});

export type TargetsStepsView = zod.input<typeof TargetsStepsView>;
export type TargetsStepsViewOutput = zod.output<typeof TargetsStepsView>;

export const targetsTargetDefaultKbpsMin = 100;

export const targetsTargetHoldSecondsMin = 0;
export const targetsTargetHoldSecondsMax = 604800;

export const TargetsTarget = zod.object({
  contains: zod
    .array(zod.uuid())
    .describe("The other Targets every file of which also meets this one"),
  conversion: zod
    .union([TargetsConversionView, zod.null()])
    .describe(
      "Its Conversion settings, which make its files from another Target's; null while it has none",
    ),
  createdAt: zod.iso.datetime({ offset: true }),
  cutoff: zod.string().describe("The first quality of the tier at which a file is final"),
  defaultKbps: zod
    .int()
    .min(targetsTargetDefaultKbpsMin)
    .describe("The bitrate Conversion settings turned on at 1080p start at"),
  filters: zod.array(TargetsFilter).describe("Every attribute that isn't Any, in attribute order"),
  holdSeconds: zod
    .int()
    .min(targetsTargetHoldSecondsMin)
    .max(targetsTargetHoldSecondsMax)
    .describe(
      "How long an automatic grab waits after a Release's publish time for a better one, in whole minutes. 0 grabs at once",
    ),
  id: zod.uuid(),
  name: zod.string(),
  profiles: zod.array(TargetsProfileRef).describe("The Profiles holding it, by name"),
  propers: zod
    .enum(["prefer_and_upgrade", "prefer_no_upgrade", "dont_prefer"])
    .describe(
      "prefer_and_upgrade ranks propers and repacks higher and has one replace a file of its Quality even past the cutoff. prefer_no_upgrade only ranks them higher. dont_prefer leaves them to the scores",
    ),
  scores: TargetsScores,
  sizes: zod.array(TargetsSize).describe("Every accepted quality's size, in tier order"),
  steps: zod
    .union([TargetsSteps, zod.null()])
    .describe("Its After download choices for its downloaded files; null while it has none"),
  stepsVersion: zod
    .int()
    .min(1)
    .nullable()
    .describe("Rises with each change of the choices, not of Run on; null while it has none"),
  stepsView: TargetsStepsView.describe("What the choices do to the files filling it"),
  tiers: zod
    .array(zod.array(zod.string()).nullable())
    .describe("Quality keys, best tier first; a tier's qualities rank as equal"),
});

export type TargetsTarget = zod.input<typeof TargetsTarget>;
export type TargetsTargetOutput = zod.output<typeof TargetsTarget>;

export const TargetsTargetChange = zod.object({
  impact: TargetsImpact,
  target: TargetsTarget,
});

export type TargetsTargetChange = zod.input<typeof TargetsTargetChange>;
export type TargetsTargetChangeOutput = zod.output<typeof TargetsTargetChange>;

export const TargetsTargetList = zod.object({
  targets: zod.array(TargetsTarget).describe("By name"),
});

export type TargetsTargetList = zod.input<typeof TargetsTargetList>;
export type TargetsTargetListOutput = zod.output<typeof TargetsTargetList>;

export const TargetsWants = zod.object({
  editions: TargetsEditions.describe("The effective Edition list"),
  from: zod
    .enum(["profile", "work"])
    .describe("Whether the Edition list is the Profile's or the Work's own"),
  profileId: zod.uuid(),
  profileName: zod.string(),
});

export type TargetsWants = zod.input<typeof TargetsWants>;
export type TargetsWantsOutput = zod.output<typeof TargetsWants>;

export const TargetsWantsChange = zod.object({
  impact: TargetsImpact,
  wants: TargetsWants,
});

export type TargetsWantsChange = zod.input<typeof TargetsWantsChange>;
export type TargetsWantsChangeOutput = zod.output<typeof TargetsWantsChange>;

export const TasksCadence = zod.object({
  field: SettingDurationField,
  inWindow: zod
    .boolean()
    .describe("The task starts in the Maintenance window, every field.value seconds in whole days"),
  words: zod.string().describe("The cadence as the Tasks page says it, such as Every 8 h"),
});

export type TasksCadence = zod.input<typeof TasksCadence>;
export type TasksCadenceOutput = zod.output<typeof TasksCadence>;

export const TasksChanged = zod.object({
  taskId: zod.string(),
});

export type TasksChanged = zod.input<typeof TasksChanged>;
export type TasksChangedOutput = zod.output<typeof TasksChanged>;

export const TasksRunUnit = zod.object({
  cause: zod.string().nullable().describe("Why it failed or was skipped, null when it succeeded"),
  key: zod.string(),
  label: zod.string(),
  node: zod
    .string()
    .describe("The Node it ran on, still named once removed; empty when no Node has its id"),
  nodeId: zod.uuid().describe("The Node it ran on"),
  nodeRemoved: zod.boolean().describe("The Node it ran on was removed since"),
  note: zod
    .string()
    .nullable()
    .describe(
      "How it ended, such as Queued 212 searches.; null when it didn't succeed or has none",
    ),
  outcome: zod.enum(["succeeded", "failed", "skipped", "canceled"]),
});

export type TasksRunUnit = zod.input<typeof TasksRunUnit>;
export type TasksRunUnitOutput = zod.output<typeof TasksRunUnit>;

export const TasksRun = zod.object({
  cause: zod.string().nullable().describe("The first failure's cause, null when none"),
  endedAt: zod.iso.datetime({ offset: true }).nullable().describe("Null while it runs"),
  id: zod.int(),
  nodes: zod.array(zod.string()).describe("The Nodes its units ran on"),
  result: zod
    .union([
      zod.literal("succeeded"),
      zod.literal("partial"),
      zod.literal("failed"),
      zod.literal("skipped"),
      zod.literal("canceled"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Null while it runs"),
  startedAt: zod.iso.datetime({ offset: true }),
  summary: zod.string().describe("Such as 5 of 6 steps, seedbox offline; empty while it runs"),
  trigger: zod.enum(["schedule", "catch-up", "run-now", "returned", "event"]),
  units: zod
    .array(TasksRunUnit)
    .describe(
      "Each unit's outcome as the run ended, kept after the unit is gone; empty while it runs",
    ),
});

export type TasksRun = zod.input<typeof TasksRun>;
export type TasksRunOutput = zod.output<typeof TasksRun>;

export const TasksRunNow = zod.object({
  available: zod.boolean(),
  reason: zod
    .enum(["running", "waiting"])
    .exactOptional()
    .describe("Why Run now is unavailable; absent when it is available"),
});

export type TasksRunNow = zod.input<typeof TasksRunNow>;
export type TasksRunNowOutput = zod.output<typeof TasksRunNow>;

export const TasksIdleState = zod.object({
  kind: zod.enum(["idle"]),
  next: zod.iso
    .datetime({ offset: true })
    .describe("When the next run is due; now when it is due already"),
  off: zod.boolean().describe("A setting has each run skip, so the task is off until it changes"),
});

export type TasksIdleState = zod.input<typeof TasksIdleState>;
export type TasksIdleStateOutput = zod.output<typeof TasksIdleState>;

export const tasksRunningStateDoneMin = 0;

export const tasksRunningStateTotalMin = 0;

export const TasksRunningState = zod.object({
  done: zod.int().min(tasksRunningStateDoneMin),
  kind: zod.enum(["running"]),
  runId: zod.int(),
  since: zod.iso.datetime({ offset: true }),
  total: zod.int().min(tasksRunningStateTotalMin),
  trigger: zod.enum(["schedule", "catch-up", "run-now", "returned", "event"]),
});

export type TasksRunningState = zod.input<typeof TasksRunningState>;
export type TasksRunningStateOutput = zod.output<typeof TasksRunningState>;

export const TasksWaitingState = zod.object({
  kind: zod.enum(["waiting"]),
  node: zod.string().describe("The Node every unit waits for"),
  since: zod.iso
    .datetime({ offset: true })
    .describe(
      "When the Controller last heard from the Node, or when the Controller started if it hasn't heard from it since",
    ),
  standing: zod.enum(["reconnecting", "offline", "lapsed", "mismatched"]),
});

export type TasksWaitingState = zod.input<typeof TasksWaitingState>;
export type TasksWaitingStateOutput = zod.output<typeof TasksWaitingState>;

export const TasksState = zod.discriminatedUnion("kind", [
  TasksIdleState,
  TasksRunningState,
  TasksWaitingState,
]);

export type TasksState = zod.input<typeof TasksState>;
export type TasksStateOutput = zod.output<typeof TasksState>;

export const TasksTask = zod.object({
  about: zod.string(),
  cadence: TasksCadence,
  group: zod.enum(["controller", "acquire", "store", "process", "connect", "reach"]),
  id: zod.string(),
  lastRun: TasksRun.exactOptional().describe("The latest finished run, absent before one has"),
  name: zod.string(),
  nodes: zod.array(zod.string()).describe("The Nodes its units run on"),
  noun: SettingNoun.describe("What its progress counts: 3 of 12 steps"),
  overdue: SettingChoiceField.exactOptional().describe(
    "The task's overdue rule; absent when the task fixes it",
  ),
  runNow: TasksRunNow,
  state: TasksState,
});

export type TasksTask = zod.input<typeof TasksTask>;
export type TasksTaskOutput = zod.output<typeof TasksTask>;

export const TasksUnit = zod.object({
  cause: zod.string().nullable().describe("Why it last failed or was skipped, null otherwise"),
  dueOnReturn: zod.boolean().describe("It runs once when its Node returns"),
  endedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it last ended, null before it has run"),
  key: zod.string(),
  label: zod.string(),
  lastSuccessAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("Null before it has succeeded"),
  node: zod.string().describe("The Node it runs on"),
  nodeId: zod
    .uuid()
    .describe("The Node it runs on now, which can change when Roles move between Nodes"),
  nodeRemoved: zod.boolean().describe("The Node it runs on was removed"),
  outcome: zod
    .union([
      zod.literal("succeeded"),
      zod.literal("failed"),
      zod.literal("skipped"),
      zod.literal("canceled"),
      zod.literal(null),
    ])
    .nullable()
    .describe("Its last outcome, null before it has run"),
});

export type TasksUnit = zod.input<typeof TasksUnit>;
export type TasksUnitOutput = zod.output<typeof TasksUnit>;

export const TasksDetail = zod.object({
  runs: zod.array(TasksRun).describe("Its runs, newest first, up to the runs kept"),
  task: TasksTask,
  tuning: zod
    .array(SettingField)
    .describe(
      "Settings its owner stores that tune what it does; PATCH sets them under tuning by key",
    ),
  units: zod.array(TasksUnit).describe("Each unit it lists now, in run order"),
});

export type TasksDetail = zod.input<typeof TasksDetail>;
export type TasksDetailOutput = zod.output<typeof TasksDetail>;

export const TasksFailurePart = zod.object({
  href: zod.string().describe("The task's page"),
  kind: zod.enum(["failure"]),
  text: zod.string(),
});

export type TasksFailurePart = zod.input<typeof TasksFailurePart>;
export type TasksFailurePartOutput = zod.output<typeof TasksFailurePart>;

export const TasksGroup = zod.object({
  group: zod.enum(["controller", "acquire", "store", "process", "connect", "reach"]),
  tasks: zod.array(TasksTask).min(1),
});

export type TasksGroup = zod.input<typeof TasksGroup>;
export type TasksGroupOutput = zod.output<typeof TasksGroup>;

export const tasksOpenRunDoneMin = 0;

export const tasksOpenRunTotalMin = 0;

export const TasksOpenRun = zod.object({
  done: zod.int().min(tasksOpenRunDoneMin),
  name: zod.string().describe("The task's name"),
  nodes: zod.array(zod.string()).describe("The Nodes its units run on"),
  noun: SettingNoun.describe("What its progress counts: 3 of 12 steps"),
  runId: zod.int(),
  startedAt: zod.iso.datetime({ offset: true }),
  taskId: zod.string(),
  total: zod.int().min(tasksOpenRunTotalMin),
  trigger: zod.enum(["schedule", "catch-up", "run-now", "returned", "event"]),
});

export type TasksOpenRun = zod.input<typeof TasksOpenRun>;
export type TasksOpenRunOutput = zod.output<typeof TasksOpenRun>;

export const TasksOpenRuns = zod.object({
  headerDelaySeconds: zod
    .int()
    .describe(
      "How long a scheduled run is open before the header shows it; a run-now run shows at once",
    ),
  runs: zod.array(TasksOpenRun).describe("Oldest first"),
});

export type TasksOpenRuns = zod.input<typeof TasksOpenRuns>;
export type TasksOpenRunsOutput = zod.output<typeof TasksOpenRuns>;

export const TasksPlainPart = zod.object({
  kind: zod.enum(["plain"]),
  text: zod.string(),
});

export type TasksPlainPart = zod.input<typeof TasksPlainPart>;
export type TasksPlainPartOutput = zod.output<typeof TasksPlainPart>;

export const TasksWarningPart = zod.object({
  href: zod.string().describe("The task's page"),
  kind: zod.enum(["warning"]),
  text: zod.string(),
});

export type TasksWarningPart = zod.input<typeof TasksWarningPart>;
export type TasksWarningPartOutput = zod.output<typeof TasksWarningPart>;

export const TasksPart = zod.discriminatedUnion("kind", [
  TasksPlainPart,
  TasksWarningPart,
  TasksFailurePart,
]);

export type TasksPart = zod.input<typeof TasksPart>;
export type TasksPartOutput = zod.output<typeof TasksPart>;

export const TasksSchedule = zod.object({
  headerDelay: SettingDurationField,
  jitterCap: SettingDurationField,
  jitterPercent: SettingCountField,
  overdue: SettingChoiceField,
  partialWarnIntervals: SettingCountField,
  runsKept: SettingCountField,
  window: SettingWindowField,
});

export type TasksSchedule = zod.input<typeof TasksSchedule>;
export type TasksScheduleOutput = zod.output<typeof TasksSchedule>;

export const TasksOverview = zod.object({
  groups: zod.array(TasksGroup).describe("Each group with a shown task, in the page's fixed order"),
  multinode: zod
    .boolean()
    .describe("The install has more than one Node, so the Tasks page shows a Node column"),
  sentence: zod.array(TasksPart).min(1).describe("The status sentence's parts, in order"),
  settings: TasksSchedule,
});

export type TasksOverview = zod.input<typeof TasksOverview>;
export type TasksOverviewOutput = zod.output<typeof TasksOverview>;

export const tasksUnitStepDoneMin = 0;

export const tasksUnitStepTotalMin = 0;

export const TasksUnitStep = zod.object({
  done: zod.int().min(tasksUnitStepDoneMin),
  key: zod.string(),
  phase: zod.string(),
  total: zod.int().min(tasksUnitStepTotalMin).nullable(),
});

export type TasksUnitStep = zod.input<typeof TasksUnitStep>;
export type TasksUnitStepOutput = zod.output<typeof TasksUnitStep>;

export const TasksProgressed = zod.object({
  done: zod.int(),
  runId: zod.int(),
  taskId: zod.string(),
  total: zod.int(),
  unit: TasksUnitStep.exactOptional().describe(
    "The unit whose step moved; absent when a unit ended",
  ),
});

export type TasksProgressed = zod.input<typeof TasksProgressed>;
export type TasksProgressedOutput = zod.output<typeof TasksProgressed>;

export const TasksRunStarted = zod.object({
  runId: zod.int(),
});

export type TasksRunStarted = zod.input<typeof TasksRunStarted>;
export type TasksRunStartedOutput = zod.output<typeof TasksRunStarted>;

export const TasksSchedulePatch = zod.object({
  headerDelay: zod.int().nullish().describe("Seconds; null resets it to its default"),
  jitterCap: zod.int().nullish().describe("Seconds; null resets it to its default"),
  jitterPercent: zod.int().nullish().describe("null resets it to its default"),
  overdue: zod.string().nullish().describe("catch-up or wait; null resets it to its default"),
  partialWarnIntervals: zod.int().nullish().describe("null resets it to its default"),
  runsKept: zod.int().nullish().describe("null resets it to its default"),
  window: zod
    .union([SettingTimes, zod.null()])
    .exactOptional()
    .describe("null resets it to its default"),
});

export type TasksSchedulePatch = zod.input<typeof TasksSchedulePatch>;
export type TasksSchedulePatchOutput = zod.output<typeof TasksSchedulePatch>;

export const TasksTaskPatch = zod.object({
  cadence: zod.int().nullish().describe("Seconds; null resets it to its default"),
  overdue: zod.string().nullish().describe("catch-up or wait; null resets it to its default"),
  tuning: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe(
      "Each tuning setting's new value by key, all or none; null resets one to its default",
    ),
});

export type TasksTaskPatch = zod.input<typeof TasksTaskPatch>;
export type TasksTaskPatchOutput = zod.output<typeof TasksTaskPatch>;

export const TermsInputBody = zod.object({
  directory: zod.string().describe("The ACME directory whose terms these are"),
  url: zod.string().describe("The terms' URL as the directory lists it"),
});

export type TermsInputBody = zod.input<typeof TermsInputBody>;
export type TermsInputBodyOutput = zod.output<typeof TermsInputBody>;

export const TrackersTrackerRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type TrackersTrackerRef = zod.input<typeof TrackersTrackerRef>;
export type TrackersTrackerRefOutput = zod.output<typeof TrackersTrackerRef>;

export const TrackersPlannedTorrent = zod.object({
  id: zod.uuid(),
  name: zod.string(),
  tracker: zod
    .union([TrackersTrackerRef, zod.null()])
    .describe("null for a torrent with no known Tracker"),
});

export type TrackersPlannedTorrent = zod.input<typeof TrackersPlannedTorrent>;
export type TrackersPlannedTorrentOutput = zod.output<typeof TrackersPlannedTorrent>;

export const TrackersAct = zod.object({
  action: zod.enum(["pause", "remove", "remove-delete"]),
  torrent: TrackersPlannedTorrent,
});

export type TrackersAct = zod.input<typeof TrackersAct>;
export type TrackersActOutput = zod.output<typeof TrackersAct>;

export const TrackersAttention = zod.object({
  level: zod.enum(["warn", "info"]),
  text: zod.string().describe("One sentence"),
});

export type TrackersAttention = zod.input<typeof TrackersAttention>;
export type TrackersAttentionOutput = zod.output<typeof TrackersAttention>;

export const TrackersChoice = zod.object({
  builtInOn: zod
    .uuid()
    .exactOptional()
    .describe("A Node, for its built-in client; set this or clientId"),
  clientId: zod.uuid().exactOptional().describe("An external client; set this or builtInOn"),
});

export type TrackersChoice = zod.input<typeof TrackersChoice>;
export type TrackersChoiceOutput = zod.output<typeof TrackersChoice>;

export const trackersCountsAtRiskMin = 0;

export const trackersCountsGoalMetMin = 0;

export const trackersCountsOwingMin = 0;

export const trackersCountsSeedingMin = 0;

export const trackersCountsTorrentsMin = 0;

export const TrackersCounts = zod.object({
  atRisk: zod
    .int()
    .min(trackersCountsAtRiskMin)
    .describe("The ones that haven't met its seeding rule and aren't seeding"),
  goalMet: zod.int().min(trackersCountsGoalMetMin).describe("The ones whose seeding goal is met"),
  owing: zod
    .int()
    .min(trackersCountsOwingMin)
    .describe("The ones that haven't met its seeding rule yet"),
  seeding: zod.int().min(trackersCountsSeedingMin),
  torrents: zod.int().min(trackersCountsTorrentsMin),
});

export type TrackersCounts = zod.input<typeof TrackersCounts>;
export type TrackersCountsOutput = zod.output<typeof TrackersCounts>;

export const TrackersGoal = zod.object({
  action: zod
    .union([
      zod.literal("pause"),
      zod.literal("remove"),
      zod.literal("remove-delete"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "What happens to the torrent once the goal is met, where remove-delete also deletes its download copy; null when combine is forever",
    ),
  combine: zod
    .enum(["first", "both", "forever"])
    .describe(
      "first is whichever of the ratio and seeding time is reached first; both needs both of them; forever seeds until an Admin removes the torrent. A goal that isn't forever sets a ratio, a seeding time or both. With only one of them set, first and both wait for that one",
    ),
  ratio: zod
    .number()
    .nullable()
    .describe("At most two decimals; null when combine is forever or the goal doesn't count ratio"),
  seedSeconds: zod
    .int()
    .nullable()
    .describe("Seconds; null when combine is forever or the goal doesn't count seeding time"),
});

export type TrackersGoal = zod.input<typeof TrackersGoal>;
export type TrackersGoalOutput = zod.output<typeof TrackersGoal>;

export const TrackersKept = zod.object({
  torrent: TrackersPlannedTorrent,
  why: zod
    .enum(["not-imported", "draining"])
    .describe(
      "not-imported: a Grab on it didn't import, so removing it keeps the download copy; draining: its Node is draining Downloading, so it is removed keeping its download copy in place of a pause",
    ),
});

export type TrackersKept = zod.input<typeof TrackersKept>;
export type TrackersKeptOutput = zod.output<typeof TrackersKept>;

export const TrackersWait = zod.object({
  torrent: TrackersPlannedTorrent,
  why: zod
    .enum([
      "removing",
      "resumed",
      "ran",
      "incomplete",
      "grab-downloading",
      "grab-importing",
      "import-waiting",
      "reconciling",
    ])
    .describe(
      "What holds its met goal back: removing, it is being removed; resumed, an Admin resumed it after its goal paused it, so it seeds with no end; ran, its goal already acted on it; incomplete, its selected files aren't all there; grab-downloading or grab-importing, a Grab on it is still downloading or importing; import-waiting, a file of its Import waits for the Admin; reconciling, SlipStream is reconciling the library after a restore",
    ),
});

export type TrackersWait = zod.input<typeof TrackersWait>;
export type TrackersWaitOutput = zod.output<typeof TrackersWait>;

export const TrackersGoalsPreview = zod.object({
  acts: zod.array(TrackersAct).describe("The torrents whose goal acts, in added order"),
  kept: zod
    .array(TrackersKept)
    .describe("The torrents removed keeping their download copy, in added order"),
  waits: zod
    .array(TrackersWait)
    .describe("The torrents whose goal is met and waits, in added order"),
});

export type TrackersGoalsPreview = zod.input<typeof TrackersGoalsPreview>;
export type TrackersGoalsPreviewOutput = zod.output<typeof TrackersGoalsPreview>;

export const trackersOwedBytesMin = 0;

export const trackersOwedSecondsMin = 0;

export const TrackersOwed = zod.object({
  bytes: zod
    .int()
    .min(trackersOwedBytesMin)
    .describe("Upload still needed, 0 when the rule doesn't count ratio or it is reached"),
  seconds: zod
    .int()
    .min(trackersOwedSecondsMin)
    .describe("Seeding time still needed, 0 when the rule doesn't count it or it is reached"),
});

export type TrackersOwed = zod.input<typeof TrackersOwed>;
export type TrackersOwedOutput = zod.output<typeof TrackersOwed>;

export const TrackersTarget = zod.object({
  clientId: zod
    .uuid()
    .exactOptional()
    .describe("The external client; absent for the Node's built-in client"),
  nodeId: zod.uuid(),
});

export type TrackersTarget = zod.input<typeof TrackersTarget>;
export type TrackersTargetOutput = zod.output<typeof TrackersTarget>;

export const TrackersRoute = zod.object({
  default: zod
    .union([TrackersTarget, zod.null()])
    .describe(
      "The home Node's built-in client; null while the home Node doesn't have the Downloading Role",
    ),
  homeNodeId: zod.uuid().describe("The home Node of the Indexers that find the Grabs"),
  skipped: zod
    .boolean()
    .describe(
      "True while the stored client can't take a Grab because it is off or deleted, or its Node doesn't have the Downloading Role",
    ),
  stored: zod
    .union([TrackersChoice, zod.null()])
    .describe("The client an Admin picked; null for none"),
  to: zod
    .union([TrackersTarget, zod.null()])
    .describe(
      "Where the Grabs download now: the stored client while it can take them, else the default; null while each goes to the client set for its Work's library root",
    ),
});

export type TrackersRoute = zod.input<typeof TrackersRoute>;
export type TrackersRouteOutput = zod.output<typeof TrackersRoute>;

export const TrackersRouteList = zod.object({
  routes: zod
    .array(TrackersRoute)
    .describe(
      "One for each home Node of the Tracker's Indexers, by Node name; empty unless the Tracker is private",
    ),
});

export type TrackersRouteList = zod.input<typeof TrackersRouteList>;
export type TrackersRouteListOutput = zod.output<typeof TrackersRouteList>;

export const TrackersRule = zod.object({
  clears: zod
    .enum(["time", "ratio", "either", "both"])
    .describe("What meets the rule: its seeding time, its ratio, either of them or both"),
  ratio: zod
    .number()
    .nullable()
    .describe("At most two decimals; null when the rule doesn't count ratio"),
  seedSeconds: zod
    .int()
    .nullable()
    .describe("Seconds; null when the rule doesn't count seeding time"),
  source: zod
    .enum(["releases", "admin"])
    .describe(
      "releases is the latest rule the Tracker's Releases stated; admin is the rule an Admin set, which Releases never replace",
    ),
});

export type TrackersRule = zod.input<typeof TrackersRule>;
export type TrackersRuleOutput = zod.output<typeof TrackersRule>;

export const TrackersRuleBody = zod.object({
  clears: zod
    .enum(["time", "ratio", "either", "both"])
    .describe("What meets the rule: its seeding time, its ratio, either of them or both"),
  ratio: zod
    .number()
    .nullable()
    .describe("At most two decimals; null when the rule doesn't count ratio"),
  seedSeconds: zod
    .int()
    .nullable()
    .describe("Seconds; null when the rule doesn't count seeding time"),
});

export type TrackersRuleBody = zod.input<typeof TrackersRuleBody>;
export type TrackersRuleBodyOutput = zod.output<typeof TrackersRuleBody>;

export const TrackersRuleShape = zod.object({
  clears: zod.enum(["time", "ratio", "either", "both"]),
  ratio: zod.number().nullable().describe("null when the rule doesn't count ratio"),
  seedSeconds: zod
    .int()
    .nullable()
    .describe("Seconds; null when the rule doesn't count seeding time"),
});

export type TrackersRuleShape = zod.input<typeof TrackersRuleShape>;
export type TrackersRuleShapeOutput = zod.output<typeof TrackersRuleShape>;

export const TrackersSeedingChanged = zod.object({
  trackerId: zod
    .uuid()
    .nullable()
    .describe(
      "The Tracker whose seeding changed; null for the default goal, the seeding settings and torrents with no known Tracker",
    ),
});

export type TrackersSeedingChanged = zod.input<typeof TrackersSeedingChanged>;
export type TrackersSeedingChangedOutput = zod.output<typeof TrackersSeedingChanged>;

export const TrackersSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "The extra seeding time added to every rule's seeding time, and how long a torrent at hit and run risk may go without announcing before Health warns",
    ),
});

export type TrackersSettings = zod.input<typeof TrackersSettings>;
export type TrackersSettingsOutput = zod.output<typeof TrackersSettings>;

export const TrackersSettingsChange = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type TrackersSettingsChange = zod.input<typeof TrackersSettingsChange>;
export type TrackersSettingsChangeOutput = zod.output<typeof TrackersSettingsChange>;

export const trackersStatsDownloadedMin = 0;

export const trackersStatsGrabs30dMin = 0;

export const trackersStatsOwingMin = 0;

export const trackersStatsRatioMin = 0;

export const trackersStatsSeedingBytesMin = 0;

export const trackersStatsTorrentsMin = 0;

export const trackersStatsUploadedMin = 0;

export const TrackersStats = zod.object({
  downloaded: zod
    .int()
    .min(trackersStatsDownloadedMin)
    .describe("Bytes, counting each torrent once, live or removed"),
  grabs30d: zod.int().min(trackersStatsGrabs30dMin).describe("Its Grabs in the last 30 days"),
  owing: zod
    .int()
    .min(trackersStatsOwingMin)
    .describe("Its torrents that haven't met its seeding rule yet"),
  ratio: zod
    .number()
    .min(trackersStatsRatioMin)
    .describe("Uploaded over downloaded, or over size where a torrent's size is larger"),
  seedingBytes: zod
    .int()
    .min(trackersStatsSeedingBytesMin)
    .describe("The size of its torrents that are seeding"),
  torrents: zod.int().min(trackersStatsTorrentsMin).describe("Its torrents, live or being removed"),
  uploaded: zod
    .int()
    .min(trackersStatsUploadedMin)
    .describe("Bytes, counting each torrent once, live or removed"),
});

export type TrackersStats = zod.input<typeof TrackersStats>;
export type TrackersStatsOutput = zod.output<typeof TrackersStats>;

export const TrackersTracker = zod.object({
  goal: zod
    .union([TrackersGoal, zod.null()])
    .describe("Its own seeding goal; null while it follows the default goal"),
  hosts: zod.array(zod.string()).describe("The announce hosts of its private torrents"),
  id: zod.uuid(),
  indexerIds: zod.array(zod.string()).describe("The Indexers that reach it, by name"),
  keys: zod
    .array(zod.string())
    .describe(
      "How a Release finds it: definition:<id>, prowlarr:<feed Indexer>:<source id> or named:<Indexer>",
    ),
  name: zod.string(),
  privacy: zod.enum(["private", "semi-private", "public", "unknown"]),
  rule: zod
    .union([TrackersRule, zod.null()])
    .describe(
      "Its seeding rule in force; null while none is known, and always for a public Tracker",
    ),
});

export type TrackersTracker = zod.input<typeof TrackersTracker>;
export type TrackersTrackerOutput = zod.output<typeof TrackersTracker>;

export const TrackersTrackerItem = zod.object({
  counts: TrackersCounts.describe(
    "Its torrents, live or being removed, as Activity > Torrents counts them",
  ),
  goal: zod
    .union([TrackersGoal, zod.null()])
    .describe("Its own seeding goal; null while it follows the default goal"),
  hosts: zod.array(zod.string()).describe("The announce hosts of its private torrents"),
  id: zod.uuid(),
  indexerIds: zod.array(zod.string()).describe("The Indexers that reach it, by name"),
  keys: zod
    .array(zod.string())
    .describe(
      "How a Release finds it: definition:<id>, prowlarr:<feed Indexer>:<source id> or named:<Indexer>",
    ),
  name: zod.string(),
  privacy: zod.enum(["private", "semi-private", "public", "unknown"]),
  rule: zod
    .union([TrackersRule, zod.null()])
    .describe(
      "Its seeding rule in force; null while none is known, and always for a public Tracker",
    ),
});

export type TrackersTrackerItem = zod.input<typeof TrackersTrackerItem>;
export type TrackersTrackerItemOutput = zod.output<typeof TrackersTrackerItem>;

export const TrackersTrackerList = zod.object({
  trackers: zod.array(TrackersTrackerItem).describe("By name"),
});

export type TrackersTrackerList = zod.input<typeof TrackersTrackerList>;
export type TrackersTrackerListOutput = zod.output<typeof TrackersTrackerList>;

export const TrackersTrackerPage = zod.object({
  attention: zod.array(TrackersAttention).describe("What needs a look on its page, worst first"),
  goal: zod
    .union([TrackersGoal, zod.null()])
    .describe("Its own seeding goal; null while it follows the default goal"),
  hosts: zod.array(zod.string()).describe("The announce hosts of its private torrents"),
  id: zod.uuid(),
  indexerIds: zod.array(zod.string()).describe("The Indexers that reach it, by name"),
  keys: zod
    .array(zod.string())
    .describe(
      "How a Release finds it: definition:<id>, prowlarr:<feed Indexer>:<source id> or named:<Indexer>",
    ),
  name: zod.string(),
  privacy: zod.enum(["private", "semi-private", "public", "unknown"]),
  rule: zod
    .union([TrackersRule, zod.null()])
    .describe(
      "Its seeding rule in force; null while none is known, and always for a public Tracker",
    ),
  stats: TrackersStats.describe("SlipStream's own sums over its torrents"),
});

export type TrackersTrackerPage = zod.input<typeof TrackersTrackerPage>;
export type TrackersTrackerPageOutput = zod.output<typeof TrackersTrackerPage>;

export const trackersWindowInfoHashRegExp = new RegExp("^[0-9a-f]{40}$");

export const TrackersWindow = zod.object({
  atRisk: zod
    .enum(["no", "yes", "unknown"])
    .describe(
      "Whether it is at risk of a hit and run: yes while no copy of it announces as a seeder, unknown while every copy's Node is offline",
    ),
  closedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it was last missed or released; grabbing it again doesn't clear this"),
  infoHash: zod.string().regex(trackersWindowInfoHashRegExp),
  metAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When its Tracker's rule and the extra seeding time were met; null unless met"),
  name: zod.string().describe("Its latest torrent's name"),
  openedAt: zod.iso.datetime({ offset: true }).describe("Its torrent's first downloaded byte"),
  owed: zod
    .union([TrackersOwed, zod.null()])
    .describe("What it still needed when it was last missed; null before a miss"),
  owes: zod
    .union([TrackersOwed, zod.null()])
    .describe(
      "What it still needs to meet its Tracker's rule and the extra seeding time; null when it needs nothing or the rule isn't known",
    ),
  quietSince: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When it stopped seeding while it still needed seeding; null while it seeds"),
  regrabbedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When a torrent of it came back after a miss"),
  rule: zod
    .union([TrackersRuleShape, zod.null()])
    .describe("The rule recorded when the window opened; null while none is known"),
  state: zod.enum(["owing", "met", "missed", "released"]),
  torrents: zod
    .array(zod.string())
    .describe("Its live Torrents' ids, in added order; empty once none is live"),
});

export type TrackersWindow = zod.input<typeof TrackersWindow>;
export type TrackersWindowOutput = zod.output<typeof TrackersWindow>;

export const TrackersWindowList = zod.object({
  nextOffset: zod.int().nullable().describe("The offset of the next page; null on the last"),
  windows: zod.array(TrackersWindow).describe("Newest opened first, each as it reads now"),
});

export type TrackersWindowList = zod.input<typeof TrackersWindowList>;
export type TrackersWindowListOutput = zod.output<typeof TrackersWindowList>;

export const TransfersChanged = zod.object({
  nodeIds: zod.array(zod.string()),
  transferIds: zod.array(zod.string()),
});

export type TransfersChanged = zod.input<typeof TransfersChanged>;
export type TransfersChangedOutput = zod.output<typeof TransfersChanged>;

export const transfersDestinationBackupDestinationIdRegExp = new RegExp("^[0-9a-f]{32}$");

export const TransfersDestination = zod.object({
  backupDestinationId: zod
    .string()
    .regex(transfersDestinationBackupDestinationIdRegExp)
    .exactOptional()
    .describe("The Backup destination, for backup"),
  folder: zod
    .string()
    .exactOptional()
    .describe("The folder on its Node, for backup and backups_folder"),
  kind: zod
    .enum(["root", "backup", "backups_folder", "download_folder", "scratch"])
    .describe(
      "root is a library root, backup a Backup destination, backups_folder the Controller's Backups folder, download_folder a Download Client's folder, and scratch a Node's scratch folder for Conversions",
    ),
  nodeId: zod.uuid().describe("The Node that holds it now"),
  nodeName: zod.string(),
  rootId: zod.uuid().exactOptional().describe("The root, for root"),
});

export type TransfersDestination = zod.input<typeof TransfersDestination>;
export type TransfersDestinationOutput = zod.output<typeof TransfersDestination>;

export const transfersDetailsLanesMin = 0;

export const transfersDetailsRetriedMin = 0;

export const transfersDetailsRttMsMin = 0;

export const TransfersDetails = zod.object({
  lanes: zod.int().min(transfersDetailsLanesMin).describe("Connections that carry its chunks now"),
  retried: zod
    .int()
    .min(transfersDetailsRetriedMin)
    .describe("Chunks asked for again since the receiving Node last started it"),
  rttMs: zod.int().min(transfersDetailsRttMsMin).describe("The lanes' round trip"),
});

export type TransfersDetails = zod.input<typeof TransfersDetails>;
export type TransfersDetailsOutput = zod.output<typeof TransfersDetails>;

export const TransfersEnd = zod.object({
  nodeId: zod.uuid(),
  nodeName: zod.string(),
});

export type TransfersEnd = zod.input<typeof TransfersEnd>;
export type TransfersEndOutput = zod.output<typeof TransfersEnd>;

export const transfersFilePositionMin = 0;

export const transfersFileSizeMin = 0;

export const TransfersFile = zod.object({
  name: zod.string(),
  placed: zod.boolean().describe("Its job moved it to where it belongs"),
  position: zod.int().min(transfersFilePositionMin),
  size: zod.int().min(transfersFileSizeMin).describe("Bytes"),
  verified: zod.boolean().describe("Every byte is verified at the destination"),
});

export type TransfersFile = zod.input<typeof TransfersFile>;
export type TransfersFileOutput = zod.output<typeof TransfersFile>;

export const TransfersSettings = zod.object({
  sendLimit: SettingRateField,
});

export type TransfersSettings = zod.input<typeof TransfersSettings>;
export type TransfersSettingsOutput = zod.output<typeof TransfersSettings>;

export const TransfersSettingsPatch = zod.object({
  sendLimit: zod
    .int()
    .nullish()
    .describe("Bytes a second, 0 for no limit; null resets it to its default"),
});

export type TransfersSettingsPatch = zod.input<typeof TransfersSettingsPatch>;
export type TransfersSettingsPatchOutput = zod.output<typeof TransfersSettingsPatch>;

export const transfersSpeedRateMin = 0;

export const TransfersSpeed = zod.object({
  destinationNodeId: zod.uuid(),
  rate: zod
    .int()
    .min(transfersSpeedRateMin)
    .describe("Bytes a second, the speed of the last Transfer from the source to the destination"),
  rateAt: zod.iso.datetime({ offset: true }),
  route: zod
    .enum(["receiver_dials", "sender_dials", "node_link", "relay"])
    .exactOptional()
    .describe("The last route that moved bytes; absent while none has"),
  routeAt: zod.iso.datetime({ offset: true }).exactOptional(),
  sourceNodeId: zod.uuid(),
});

export type TransfersSpeed = zod.input<typeof TransfersSpeed>;
export type TransfersSpeedOutput = zod.output<typeof TransfersSpeed>;

export const TransfersSpeedList = zod.object({
  speeds: zod
    .array(TransfersSpeed)
    .describe("One for each source and destination that a Transfer moved bytes between"),
});

export type TransfersSpeedList = zod.input<typeof TransfersSpeedList>;
export type TransfersSpeedListOutput = zod.output<typeof TransfersSpeedList>;

export const TransfersWait = zod.object({
  kind: zod.enum([
    "node_away",
    "node_other_build",
    "connecting",
    "no_route",
    "root_not_ready",
    "storage_draining",
    "source_checking",
    "source_not_ready",
    "folder_not_ready",
    "reconciling",
    "updating",
  ]),
  nodeId: zod.uuid().describe("The Node it waits for"),
});

export type TransfersWait = zod.input<typeof TransfersWait>;
export type TransfersWaitOutput = zod.output<typeof TransfersWait>;

export const transfersTransferEstimateSecondsMin = 0;

export const transfersTransferRateMin = 0;

export const transfersTransferTotalMin = 0;

export const transfersTransferVerifiedMin = 0;

export const TransfersTransfer = zod.object({
  destination: TransfersDestination,
  details: TransfersDetails,
  estimateSeconds: zod
    .int()
    .min(transfersTransferEstimateSecondsMin)
    .describe("Seconds until its files are verified; 0 while unknown"),
  files: zod.array(TransfersFile).describe("In the order they copy"),
  id: zod.uuid(),
  job: zod.string().describe("The id of the job that asked for it, such as its Grab's"),
  jobName: zod.string().describe("The job's name, such as a Work's title and year"),
  purpose: zod
    .enum(["import", "backup", "move", "conversion"])
    .describe(
      "The kind of job that asked for it. backup copies a Backup to a Backup destination, or back to the Controller, move copies a library file or a torrent's payload to another Node, and conversion copies a Conversion's source to the Node that converts it, or its made file back to its root",
    ),
  rate: zod
    .int()
    .min(transfersTransferRateMin)
    .describe(
      "Bytes a second it copies at, else the last speed between its two Nodes; 0 while unknown",
    ),
  reason: zod
    .string()
    .exactOptional()
    .describe("Why it isn't copying, as a sentence; absent while it copies"),
  route: zod
    .enum(["receiver_dials", "sender_dials", "node_link", "relay"])
    .exactOptional()
    .describe(
      "Which Node opens its lanes, node_link when they run over the Node link, or relay when they run through the Relay Node; absent unless it's first in line",
    ),
  source: TransfersEnd.describe("The Node it copies from"),
  state: zod
    .enum(["queued", "waiting", "needs_space", "copying", "failed"])
    .describe(
      "copying also covers files that are all verified and wait for their job to place them",
    ),
  total: zod.int().min(transfersTransferTotalMin).describe("Bytes"),
  verified: zod
    .int()
    .min(transfersTransferVerifiedMin)
    .describe("Bytes verified at the destination"),
  wait: TransfersWait.exactOptional().describe(
    "What it waits for; absent unless its state is waiting",
  ),
});

export type TransfersTransfer = zod.input<typeof TransfersTransfer>;
export type TransfersTransferOutput = zod.output<typeof TransfersTransfer>;

export const TransfersTransferList = zod.object({
  transfers: zod.array(TransfersTransfer).describe("Oldest first"),
});

export type TransfersTransferList = zod.input<typeof TransfersTransferList>;
export type TransfersTransferListOutput = zod.output<typeof TransfersTransferList>;

export const TrashChanged = zod.object({});

export type TrashChanged = zod.input<typeof TrashChanged>;
export type TrashChangedOutput = zod.output<typeof TrashChanged>;

export const TrashCheckStarted = zod.object({
  runId: zod.int().describe("The TRaSH Guides check run that started"),
});

export type TrashCheckStarted = zod.input<typeof TrashCheckStarted>;
export type TrashCheckStartedOutput = zod.output<typeof TrashCheckStarted>;

export const TrashChosen = zod.object({
  impact: TargetsImpact,
});

export type TrashChosen = zod.input<typeof TrashChosen>;
export type TrashChosenOutput = zod.output<typeof TrashChosen>;

export const TrashFileName = zod.object({
  field: zod.string().describe("The naming field, such as folder or file.standard"),
  template: zod.string(),
});

export type TrashFileName = zod.input<typeof TrashFileName>;
export type TrashFileNameOutput = zod.output<typeof TrashFileName>;

export const TrashFileNamesSet = zod.object({
  fileNames: zod.array(TrashFileName).describe("Each template set, by field"),
  impact: TargetsImpact,
});

export type TrashFileNamesSet = zod.input<typeof TrashFileNamesSet>;
export type TrashFileNamesSetOutput = zod.output<typeof TrashFileNamesSet>;

export const TrashTargetRef = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type TrashTargetRef = zod.input<typeof TrashTargetRef>;
export type TrashTargetRefOutput = zod.output<typeof TrashTargetRef>;

export const TrashFirstRunSaved = zod.object({
  impact: TargetsImpact,
  targets: zod.array(TrashTargetRef).describe("The Targets added, in the rows' order"),
});

export type TrashFirstRunSaved = zod.input<typeof TrashFirstRunSaved>;
export type TrashFirstRunSavedOutput = zod.output<typeof TrashFirstRunSaved>;

export const TrashGroupFormat = zod.object({
  default: zod.boolean().describe("TRaSH Guides picks it"),
  name: zod.string(),
  required: zod.boolean().describe("Comes with the group; any other is picked one at a time"),
  trashId: zod.string(),
});

export type TrashGroupFormat = zod.input<typeof TrashGroupFormat>;
export type TrashGroupFormatOutput = zod.output<typeof TrashGroupFormat>;

export const TrashFormatGroup = zod.object({
  default: zod.boolean().describe("TRaSH Guides picks the group"),
  formats: zod.array(TrashGroupFormat),
  name: zod.string(),
  trashId: zod.string(),
});

export type TrashFormatGroup = zod.input<typeof TrashFormatGroup>;
export type TrashFormatGroupOutput = zod.output<typeof TrashFormatGroup>;

export const TrashNewChoice = zod.object({
  name: zod.string(),
  trashId: zod.string(),
});

export type TrashNewChoice = zod.input<typeof TrashNewChoice>;
export type TrashNewChoiceOutput = zod.output<typeof TrashNewChoice>;

export const trashMarkWaitingMin = 0;

export const TrashMark = zod.object({
  app: zod.enum(["radarr", "sonarr"]),
  changedHere: zod
    .array(zod.string())
    .describe(
      "The fields the Admin changed, such as name, score:<trash_id> or size:webdl-1080p.min",
    ),
  conflictSets: zod
    .array(zod.array(zod.string()).nullable())
    .describe(
      "For a Target, each set of Custom Formats TRaSH Guides says to score only one of that it scores two or more of, by name",
    ),
  contentType: zod
    .string()
    .exactOptional()
    .describe("The Content Type whose template it is, for kind naming"),
  formatId: zod.uuid().exactOptional().describe("The Custom Format, for kind format"),
  id: zod.uuid(),
  kind: zod.enum(["format", "target", "naming"]),
  name: zod
    .string()
    .describe(
      "The Custom Format's or Target's name, or the template's field, such as file.standard",
    ),
  newChoices: zod
    .array(TrashNewChoice)
    .describe(
      "For a Target, the Custom Formats its picked groups newly offer that TRaSH Guides doesn't tick, in TRaSH Guides' order",
    ),
  removed: zod.boolean().describe("TRaSH Guides no longer has it"),
  scoreSet: zod
    .string()
    .exactOptional()
    .describe(
      "For a Target, the score set its quality profile reads Custom Formats' scores from, such as default; left out while the library is behind every snapshot held",
    ),
  targetId: zod.uuid().exactOptional().describe("The Target, for kind target"),
  trashId: zod
    .string()
    .describe("TRaSH Guides' trash_id, or for a template its naming key, such as file.plex-tmdb"),
  waiting: zod
    .int()
    .min(trashMarkWaitingMin)
    .describe("Its changes from TRaSH Guides waiting for the Admin"),
});

export type TrashMark = zod.input<typeof TrashMark>;
export type TrashMarkOutput = zod.output<typeof TrashMark>;

export const TrashUnrefused = zod.object({
  name: zod.string().describe("TRaSH Guides' quality, such as BR-DISK"),
  quality: zod.string().describe("The quality SlipStream reads it as, which the Target accepts"),
});

export type TrashUnrefused = zod.input<typeof TrashUnrefused>;
export type TrashUnrefusedOutput = zod.output<typeof TrashUnrefused>;

export const trashOfferedFormatsMin = 0;

export const TrashOffered = zod.object({
  cutoff: zod.string(),
  formats: zod
    .int()
    .min(trashOfferedFormatsMin)
    .describe("The Custom Formats its Target needs under TRaSH Guides' picks"),
  groups: zod.array(TrashFormatGroup).describe("The Custom Format groups that apply to it"),
  leftOut: zod
    .array(zod.string())
    .describe("TRaSH Guides' qualities SlipStream has no quality for"),
  name: zod.string().describe("TRaSH Guides' name for it"),
  recommended: zod.boolean().describe("The quality profile first-run setup picks for the app"),
  scoreSet: zod
    .string()
    .describe(
      "The score set its Target reads each Custom Format's score from, such as default or sqp-1-1080p",
    ),
  targetName: zod.string().describe("The name its Target takes among the Targets there are"),
  tiers: zod
    .array(zod.array(zod.string()).nullable())
    .describe("Its Target's qualities, best tier first"),
  tracked: zod
    .union([TrashTargetRef, zod.null()])
    .describe("The Target it already is; null when it isn't one"),
  trashId: zod.string(),
  unrefused: zod
    .array(TrashUnrefused)
    .describe(
      "Qualities it refuses that read as one its Target accepts, so a tier can't refuse them",
    ),
  upgradeUntil: zod.int().describe("The score its Target stops upgrading at, 0 for none"),
});

export type TrashOffered = zod.input<typeof TrashOffered>;
export type TrashOfferedOutput = zod.output<typeof TrashOffered>;

export const TrashOfferedGroup = zod.object({
  group: zod.string(),
  qualityProfiles: zod.array(TrashOffered).describe("By name"),
});

export type TrashOfferedGroup = zod.input<typeof TrashOfferedGroup>;
export type TrashOfferedGroupOutput = zod.output<typeof TrashOfferedGroup>;

export const TrashQualityProfiles = zod.object({
  commit: zod.string().describe("The TRaSH Guides commit they come from"),
  date: zod.iso.datetime({ offset: true }),
  groups: zod.array(TrashOfferedGroup).describe("In TRaSH Guides' order"),
});

export type TrashQualityProfiles = zod.input<typeof TrashQualityProfiles>;
export type TrashQualityProfilesOutput = zod.output<typeof TrashQualityProfiles>;

export const TrashWaitingField = zod.object({
  commit: zod.string().describe("The TRaSH Guides commit its value comes from"),
  conflict: zod
    .boolean()
    .describe(
      "Changed both here and in TRaSH Guides; false for a change that waits only because it is held",
    ),
  field: zod.string().describe("The field; empty for a whole thing TRaSH Guides removed"),
  reason: zod
    .string()
    .exactOptional()
    .describe("Why a check refused TRaSH Guides' value, when one did"),
  theirs: zod
    .unknown()
    .exactOptional()
    .describe("TRaSH Guides' value; left out when TRaSH Guides removed it"),
  yours: zod.unknown().exactOptional().describe("Its value here; left out when it has none"),
});

export type TrashWaitingField = zod.input<typeof TrashWaitingField>;
export type TrashWaitingFieldOutput = zod.output<typeof TrashWaitingField>;

export const TrashWaitingThing = zod.object({
  fields: zod.array(TrashWaitingField).describe("By field"),
  tracking: TrashMark,
});

export type TrashWaitingThing = zod.input<typeof TrashWaitingThing>;
export type TrashWaitingThingOutput = zod.output<typeof TrashWaitingThing>;

export const TrashReviewList = zod.object({
  reviews: zod.array(TrashWaitingThing),
});

export type TrashReviewList = zod.input<typeof TrashReviewList>;
export type TrashReviewListOutput = zod.output<typeof TrashReviewList>;

export const TrashTypeApp = zod.object({
  app: zod.enum(["radarr", "sonarr"]),
  contentType: zod.string(),
});

export type TrashTypeApp = zod.input<typeof TrashTypeApp>;
export type TrashTypeAppOutput = zod.output<typeof TrashTypeApp>;

export const trashTrackedFileNamesMin = 0;

export const trashTrackedFormatsMin = 0;

export const trashTrackedTargetsMin = 0;

export const TrashTracked = zod.object({
  fileNames: zod.int().min(trashTrackedFileNamesMin).describe("Folder and file templates"),
  formats: zod.int().min(trashTrackedFormatsMin),
  targets: zod.int().min(trashTrackedTargetsMin),
});

export type TrashTracked = zod.input<typeof TrashTracked>;
export type TrashTrackedOutput = zod.output<typeof TrashTracked>;

export const trashStatusChangedHereMin = 0;

export const trashStatusNewChoicesMin = 0;

export const trashStatusReviewsMin = 0;

export const TrashStatus = zod.object({
  apps: zod
    .array(TrashTypeApp)
    .describe("The app whose TRaSH Guides data each enabled Content Type reads, in id order"),
  behind: zod
    .boolean()
    .describe(
      "The library follows a snapshot this server doesn't hold, as after a restore onto a new machine; nothing is compared until a download reads it",
    ),
  changedHere: zod
    .int()
    .min(trashStatusChangedHereMin)
    .describe("Fields of tracked things the Admin changed"),
  checkedAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the last download from GitHub succeeded; null before one"),
  commit: zod
    .string()
    .describe(
      "The TRaSH Guides commit the library follows; empty before anything came from TRaSH Guides",
    ),
  date: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("The commit's date; null before anything came from TRaSH Guides"),
  failure: zod
    .string()
    .nullable()
    .describe("Why the latest download from GitHub failed, in words; null when it worked"),
  missing: zod
    .array(zod.string())
    .describe(
      "The enabled Content Types that read TRaSH Guides' data with no Target from TRaSH Guides, in id order",
    ),
  newChoices: zod
    .int()
    .min(trashStatusNewChoicesMin)
    .describe(
      "Custom Formats the Targets' picked groups newly offer that TRaSH Guides doesn't tick, which each Target's tracking lists",
    ),
  reviews: zod
    .int()
    .min(trashStatusReviewsMin)
    .describe("Changes from TRaSH Guides waiting for the Admin"),
  settings: zod
    .array(SettingField)
    .describe("Changes from TRaSH Guides, then how often the check runs"),
  tracked: TrashTracked.describe("How many things of each kind follow TRaSH Guides"),
});

export type TrashStatus = zod.input<typeof TrashStatus>;
export type TrashStatusOutput = zod.output<typeof TrashStatus>;

export const TrashTargetAdded = zod.object({
  impact: TargetsImpact,
  target: TrashTargetRef,
});

export type TrashTargetAdded = zod.input<typeof TrashTargetAdded>;
export type TrashTargetAddedOutput = zod.output<typeof TrashTargetAdded>;

export const TrashTrackingList = zod.object({
  tracking: zod.array(TrashMark),
});

export type TrashTrackingList = zod.input<typeof TrashTrackingList>;
export type TrashTrackingListOutput = zod.output<typeof TrashTrackingList>;

export const unblockInputBodyInfoHashesItemRegExp = new RegExp("^[0-9a-f]{40}$");
export const unblockInputBodyInfoHashesMax = 1000;

export const UnblockInputBody = zod.object({
  infoHashes: zod
    .array(zod.string().regex(unblockInputBodyInfoHashesItemRegExp))
    .min(1)
    .max(unblockInputBodyInfoHashesMax),
});

export type UnblockInputBody = zod.input<typeof UnblockInputBody>;
export type UnblockInputBodyOutput = zod.output<typeof UnblockInputBody>;

export const UnmatchedOutputBody = zod.object({
  contentTypes: zod.array(FilesUnmatchedType).describe("Each Content Type with such a file"),
});

export type UnmatchedOutputBody = zod.input<typeof UnmatchedOutputBody>;
export type UnmatchedOutputBodyOutput = zod.output<typeof UnmatchedOutputBody>;

export const UpdatesAvailableRow = zod.object({
  state: zod.enum(["available"]),
  version: zod.string().describe("The newer version Update now installs"),
});

export type UpdatesAvailableRow = zod.input<typeof UpdatesAvailableRow>;
export type UpdatesAvailableRowOutput = zod.output<typeof UpdatesAvailableRow>;

export const UpdatesBackup = zod.object({
  name: zod.string().describe("The Backup's file name"),
  takenAt: zod.iso.datetime({ offset: true }),
});

export type UpdatesBackup = zod.input<typeof UpdatesBackup>;
export type UpdatesBackupOutput = zod.output<typeof UpdatesBackup>;

export const UpdatesBlockKind = zod.enum(["heading", "paragraph", "item"]);

export type UpdatesBlockKind = zod.input<typeof UpdatesBlockKind>;
export type UpdatesBlockKindOutput = zod.output<typeof UpdatesBlockKind>;

export const UpdatesChanged = zod.object({});

export type UpdatesChanged = zod.input<typeof UpdatesChanged>;
export type UpdatesChangedOutput = zod.output<typeof UpdatesChanged>;

export const UpdatesCheckFailingLead = zod.object({
  nodes: zod.int().min(1),
  since: zod.iso.datetime({ offset: true }).describe("When the check last worked, or first failed"),
  state: zod.enum(["checkFailing"]),
  version: zod.string(),
});

export type UpdatesCheckFailingLead = zod.input<typeof UpdatesCheckFailingLead>;
export type UpdatesCheckFailingLeadOutput = zod.output<typeof UpdatesCheckFailingLead>;

export const UpdatesDetails = zod.object({
  checkResult: zod
    .enum(["ok", "failing", "limited"])
    .describe(
      "ok: the last check worked; failing: GitHub isn't responding; limited: GitHub is limiting requests from this network",
    ),
  keyId: zod
    .string()
    .nullable()
    .describe("The key that verified this version's files; null when no update installed it"),
  lastCheck: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the last check that worked ran; null before one has"),
});

export type UpdatesDetails = zod.input<typeof UpdatesDetails>;
export type UpdatesDetailsOutput = zod.output<typeof UpdatesDetails>;

export const UpdatesDevelopmentLead = zod.object({
  state: zod.enum(["development"]),
});

export type UpdatesDevelopmentLead = zod.input<typeof UpdatesDevelopmentLead>;
export type UpdatesDevelopmentLeadOutput = zod.output<typeof UpdatesDevelopmentLead>;

export const UpdatesDevelopmentRow = zod.object({
  state: zod.enum(["development"]),
});

export type UpdatesDevelopmentRow = zod.input<typeof UpdatesDevelopmentRow>;
export type UpdatesDevelopmentRowOutput = zod.output<typeof UpdatesDevelopmentRow>;

export const UpdatesDockerControllerLead = zod.object({
  pull: zod.string().describe("The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"),
  state: zod.enum(["dockerController"]),
  version: zod.string(),
});

export type UpdatesDockerControllerLead = zod.input<typeof UpdatesDockerControllerLead>;
export type UpdatesDockerControllerLeadOutput = zod.output<typeof UpdatesDockerControllerLead>;

export const UpdatesDockerWorker = zod.object({
  name: zod.string(),
  pull: zod.string().describe("The image to pull, such as ghcr.io/jatassi/slipstream:2.5.0"),
});

export type UpdatesDockerWorker = zod.input<typeof UpdatesDockerWorker>;
export type UpdatesDockerWorkerOutput = zod.output<typeof UpdatesDockerWorker>;

export const updatesDownloadingRowPercentMin = 0;
export const updatesDownloadingRowPercentMax = 100;

export const UpdatesDownloadingRow = zod.object({
  forNode: zod.boolean().describe("The Controller downloads this Node's files for it"),
  percent: zod.int().min(updatesDownloadingRowPercentMin).max(updatesDownloadingRowPercentMax),
  state: zod.enum(["downloading"]),
  version: zod.string(),
});

export type UpdatesDownloadingRow = zod.input<typeof UpdatesDownloadingRow>;
export type UpdatesDownloadingRowOutput = zod.output<typeof UpdatesDownloadingRow>;

export const UpdatesDueTonightLead = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When the install starts"),
  state: zod.enum(["dueTonight"]),
  version: zod.string(),
});

export type UpdatesDueTonightLead = zod.input<typeof UpdatesDueTonightLead>;
export type UpdatesDueTonightLeadOutput = zod.output<typeof UpdatesDueTonightLead>;

export const UpdatesFailureWord = zod.enum([
  "noSpace",
  "downloadFailed",
  "verifyFailed",
  "swapFailed",
  "trialFailed",
]);

export type UpdatesFailureWord = zod.input<typeof UpdatesFailureWord>;
export type UpdatesFailureWordOutput = zod.output<typeof UpdatesFailureWord>;

export const UpdatesFailedRow = zod.object({
  failure: UpdatesFailureWord,
  state: zod.enum(["failed"]),
  version: zod.string().describe("The version it couldn't update to. Retry tries again"),
});

export type UpdatesFailedRow = zod.input<typeof UpdatesFailedRow>;
export type UpdatesFailedRowOutput = zod.output<typeof UpdatesFailedRow>;

export const UpdatesJob = zod.object({
  kind: zod.enum([
    "search",
    "import",
    "move",
    "transfer",
    "conversion",
    "subtitle-search",
    "task",
    "intake",
  ]),
  label: zod.string().describe("Such as The Office S02E03"),
  node: zod.string().describe("The Node it runs on"),
});

export type UpdatesJob = zod.input<typeof UpdatesJob>;
export type UpdatesJobOutput = zod.output<typeof UpdatesJob>;

export const UpdatesFinishingJobsRow = zod.object({
  jobs: zod.array(UpdatesJob),
  state: zod.enum(["finishingJobs"]),
});

export type UpdatesFinishingJobsRow = zod.input<typeof UpdatesFinishingJobsRow>;
export type UpdatesFinishingJobsRowOutput = zod.output<typeof UpdatesFinishingJobsRow>;

export const UpdatesFound = zod.object({
  beta: zod.boolean(),
  published: zod.iso.datetime({ offset: true }).describe("When GitHub published it"),
  skipped: zod
    .boolean()
    .describe(
      "Its start-up check failed here, or an Admin rolled back from it. Only Update now installs it",
    ),
  version: zod.string().describe("Such as 2.5.1"),
});

export type UpdatesFound = zod.input<typeof UpdatesFound>;
export type UpdatesFoundOutput = zod.output<typeof UpdatesFound>;

export const UpdatesHeldByConversionLead = zod.object({
  next: zod.iso.datetime({ offset: true }).describe("When the next try starts"),
  node: zod.string().describe("The Node a Conversion runs on"),
  state: zod.enum(["heldByConversion"]),
  version: zod.string(),
});

export type UpdatesHeldByConversionLead = zod.input<typeof UpdatesHeldByConversionLead>;
export type UpdatesHeldByConversionLeadOutput = zod.output<typeof UpdatesHeldByConversionLead>;

export const UpdatesHeldByReconcilingLead = zod.object({
  state: zod.enum(["heldByReconciling"]),
  version: zod.string(),
});

export type UpdatesHeldByReconcilingLead = zod.input<typeof UpdatesHeldByReconcilingLead>;
export type UpdatesHeldByReconcilingLeadOutput = zod.output<typeof UpdatesHeldByReconcilingLead>;

export const updatesHeldByWaitLeadWaitSecondsMin = 0;

export const UpdatesHeldByWaitLead = zod.object({
  installsAt: zod.iso.datetime({ offset: true }),
  state: zod.enum(["heldByWait"]),
  version: zod.string(),
  waitSeconds: zod
    .int()
    .min(updatesHeldByWaitLeadWaitSecondsMin)
    .describe("The wait after a version is published"),
});

export type UpdatesHeldByWaitLead = zod.input<typeof UpdatesHeldByWaitLead>;
export type UpdatesHeldByWaitLeadOutput = zod.output<typeof UpdatesHeldByWaitLead>;

export const updatesUpdatingLeadOthersMin = 0;

export const UpdatesUpdatingLead = zod.object({
  node: zod.string().describe("The Node updating now"),
  others: zod
    .int()
    .min(updatesUpdatingLeadOthersMin)
    .describe("How many other Nodes are already on the new version"),
  state: zod.enum(["updating"]),
  to: zod.string(),
});

export type UpdatesUpdatingLead = zod.input<typeof UpdatesUpdatingLead>;
export type UpdatesUpdatingLeadOutput = zod.output<typeof UpdatesUpdatingLead>;

export const UpdatesRollingBackLead = zod.object({
  state: zod.enum(["rollingBack"]),
  to: zod.string(),
});

export type UpdatesRollingBackLead = zod.input<typeof UpdatesRollingBackLead>;
export type UpdatesRollingBackLeadOutput = zod.output<typeof UpdatesRollingBackLead>;

export const UpdatesRolledBackAutoLead = zod.object({
  back: zod.string().describe("The version SlipStream went back to"),
  failed: zod.string().describe("The version whose start-up check failed"),
  state: zod.enum(["rolledBackAuto"]),
});

export type UpdatesRolledBackAutoLead = zod.input<typeof UpdatesRolledBackAutoLead>;
export type UpdatesRolledBackAutoLeadOutput = zod.output<typeof UpdatesRolledBackAutoLead>;

export const UpdatesNeedsAdminLead = zod.object({
  node: zod.string().describe("The Docker Node to update by hand"),
  pull: zod.string().describe("The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"),
  state: zod.enum(["needsAdmin"]),
  version: zod.string(),
});

export type UpdatesNeedsAdminLead = zod.input<typeof UpdatesNeedsAdminLead>;
export type UpdatesNeedsAdminLeadOutput = zod.output<typeof UpdatesNeedsAdminLead>;

export const UpdatesSpaceShortLead = zod.object({
  bytes: zod.int().min(1).describe("The space still needed"),
  next: zod.iso.datetime({ offset: true }).describe("When the next try starts"),
  state: zod.enum(["spaceShort"]),
  version: zod.string(),
});

export type UpdatesSpaceShortLead = zod.input<typeof UpdatesSpaceShortLead>;
export type UpdatesSpaceShortLeadOutput = zod.output<typeof UpdatesSpaceShortLead>;

export const UpdatesSkippedLead = zod.object({
  state: zod.enum(["skipped"]),
  version: zod
    .string()
    .describe("The version an Admin rolled back from, which installs only by Update now"),
});

export type UpdatesSkippedLead = zod.input<typeof UpdatesSkippedLead>;
export type UpdatesSkippedLeadOutput = zod.output<typeof UpdatesSkippedLead>;

export const UpdatesOnlyTellMeLead = zod.object({
  state: zod.enum(["onlyTellMe"]),
  version: zod.string(),
});

export type UpdatesOnlyTellMeLead = zod.input<typeof UpdatesOnlyTellMeLead>;
export type UpdatesOnlyTellMeLeadOutput = zod.output<typeof UpdatesOnlyTellMeLead>;

export const UpdatesUpdatedTodayLead = zod.object({
  at: zod.iso.datetime({ offset: true }),
  back: zod
    .string()
    .nullable()
    .describe("The version Roll back returns to; null while it isn't offered"),
  state: zod.enum(["updatedToday"]),
  to: zod.string(),
});

export type UpdatesUpdatedTodayLead = zod.input<typeof UpdatesUpdatedTodayLead>;
export type UpdatesUpdatedTodayLeadOutput = zod.output<typeof UpdatesUpdatedTodayLead>;

export const UpdatesUpToDateLead = zod.object({
  nodes: zod.int().min(1),
  state: zod.enum(["upToDate"]),
  version: zod.string(),
});

export type UpdatesUpToDateLead = zod.input<typeof UpdatesUpToDateLead>;
export type UpdatesUpToDateLeadOutput = zod.output<typeof UpdatesUpToDateLead>;

export const UpdatesLead = zod.discriminatedUnion("state", [
  UpdatesDevelopmentLead,
  UpdatesUpdatingLead,
  UpdatesRollingBackLead,
  UpdatesRolledBackAutoLead,
  UpdatesNeedsAdminLead,
  UpdatesDockerControllerLead,
  UpdatesSpaceShortLead,
  UpdatesHeldByReconcilingLead,
  UpdatesHeldByConversionLead,
  UpdatesHeldByWaitLead,
  UpdatesDueTonightLead,
  UpdatesSkippedLead,
  UpdatesOnlyTellMeLead,
  UpdatesUpdatedTodayLead,
  UpdatesCheckFailingLead,
  UpdatesUpToDateLead,
]);

export type UpdatesLead = zod.input<typeof UpdatesLead>;
export type UpdatesLeadOutput = zod.output<typeof UpdatesLead>;

export const updatesLostGrabsMin = 0;

export const updatesLostImportsMin = 0;

export const UpdatesLost = zod.object({
  grabs: zod.int().min(updatesLostGrabsMin),
  imports: zod.int().min(updatesLostImportsMin),
});

export type UpdatesLost = zod.input<typeof UpdatesLost>;
export type UpdatesLostOutput = zod.output<typeof UpdatesLost>;

export const UpdatesManualRow = zod.object({
  pull: zod.string().describe("The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"),
  state: zod.enum(["manual"]),
});

export type UpdatesManualRow = zod.input<typeof UpdatesManualRow>;
export type UpdatesManualRowOutput = zod.output<typeof UpdatesManualRow>;

export const UpdatesUpToDateRow = zod.object({
  state: zod.enum(["upToDate"]),
});

export type UpdatesUpToDateRow = zod.input<typeof UpdatesUpToDateRow>;
export type UpdatesUpToDateRowOutput = zod.output<typeof UpdatesUpToDateRow>;

export const UpdatesRestartingRow = zod.object({
  state: zod.enum(["restarting"]),
});

export type UpdatesRestartingRow = zod.input<typeof UpdatesRestartingRow>;
export type UpdatesRestartingRowOutput = zod.output<typeof UpdatesRestartingRow>;

export const UpdatesStartupCheckRow = zod.object({
  state: zod.enum(["startupCheck"]),
});

export type UpdatesStartupCheckRow = zod.input<typeof UpdatesStartupCheckRow>;
export type UpdatesStartupCheckRowOutput = zod.output<typeof UpdatesStartupCheckRow>;

export const UpdatesOfflineRow = zod.object({
  state: zod.enum(["offline"]),
});

export type UpdatesOfflineRow = zod.input<typeof UpdatesOfflineRow>;
export type UpdatesOfflineRowOutput = zod.output<typeof UpdatesOfflineRow>;

export const UpdatesNodeRow = zod.discriminatedUnion("state", [
  UpdatesUpToDateRow,
  UpdatesAvailableRow,
  UpdatesDownloadingRow,
  UpdatesFinishingJobsRow,
  UpdatesRestartingRow,
  UpdatesStartupCheckRow,
  UpdatesFailedRow,
  UpdatesManualRow,
  UpdatesOfflineRow,
  UpdatesDevelopmentRow,
]);

export type UpdatesNodeRow = zod.input<typeof UpdatesNodeRow>;
export type UpdatesNodeRowOutput = zod.output<typeof UpdatesNodeRow>;

export const UpdatesNode = zod.object({
  arch: zod.string().exactOptional().describe("Such as amd64; left out before it first connects"),
  id: zod.uuid(),
  install: zod
    .enum(["dev", "msi", "zip", "app", "deb", "rpm", "appimage", "tarball", "docker"])
    .exactOptional()
    .describe("How it was installed; left out before it first connects"),
  name: zod.string(),
  os: zod.string().exactOptional().describe("Such as windows; left out before it first connects"),
  row: UpdatesNodeRow.describe("Where its update stands"),
  version: zod.string().nullable().describe("Its version; null before it first connects"),
});

export type UpdatesNode = zod.input<typeof UpdatesNode>;
export type UpdatesNodeOutput = zod.output<typeof UpdatesNode>;

export const UpdatesSpanKind = zod.enum(["text", "code", "link"]);

export type UpdatesSpanKind = zod.input<typeof UpdatesSpanKind>;
export type UpdatesSpanKindOutput = zod.output<typeof UpdatesSpanKind>;

export const UpdatesNoteSpan = zod.object({
  href: zod.string().exactOptional().describe("A link's https address"),
  kind: UpdatesSpanKind,
  text: zod.string(),
});

export type UpdatesNoteSpan = zod.input<typeof UpdatesNoteSpan>;
export type UpdatesNoteSpanOutput = zod.output<typeof UpdatesNoteSpan>;

export const updatesNoteBlockLevelMin = 0;
export const updatesNoteBlockLevelMax = 3;

export const UpdatesNoteBlock = zod.object({
  kind: UpdatesBlockKind,
  level: zod
    .int()
    .min(updatesNoteBlockLevelMin)
    .max(updatesNoteBlockLevelMax)
    .describe("A heading's level, 1 to 3; 0 for any other block"),
  spans: zod.array(UpdatesNoteSpan),
});

export type UpdatesNoteBlock = zod.input<typeof UpdatesNoteBlock>;
export type UpdatesNoteBlockOutput = zod.output<typeof UpdatesNoteBlock>;

export const UpdatesOffered = zod.object({
  state: zod.enum(["offered"]),
  version: zod.string().describe("The version Roll back returns to"),
});

export type UpdatesOffered = zod.input<typeof UpdatesOffered>;
export type UpdatesOfferedOutput = zod.output<typeof UpdatesOffered>;

export const UpdatesStream = zod.object({
  node: zod.string().describe("The Node's name"),
  playing: zod.int().min(1).describe("How many streams play through it now"),
});

export type UpdatesStream = zod.input<typeof UpdatesStream>;
export type UpdatesStreamOutput = zod.output<typeof UpdatesStream>;

export const UpdatesPreview = zod.object({
  dockerWorkers: zod.array(UpdatesDockerWorker).describe("Each Docker Worker to update by hand"),
  stops: zod
    .array(UpdatesJob)
    .describe("The jobs running now, which finish or stop before the restart"),
  streams: zod.array(UpdatesStream).describe("Each restarting Node that streams play through"),
  version: zod.string().describe("The version Update now installs"),
});

export type UpdatesPreview = zod.input<typeof UpdatesPreview>;
export type UpdatesPreviewOutput = zod.output<typeof UpdatesPreview>;

export const UpdatesRelease = zod.object({
  notes: zod.array(UpdatesNoteBlock).describe("Its release notes, in order"),
  published: zod.iso.datetime({ offset: true }),
  version: zod.string(),
});

export type UpdatesRelease = zod.input<typeof UpdatesRelease>;
export type UpdatesReleaseOutput = zod.output<typeof UpdatesRelease>;

export const UpdatesRollbackReason = zod.enum([
  "noPrevious",
  "backupDeleted",
  "filesMissing",
  "docker",
  "development",
  "controllerChanged",
]);

export type UpdatesRollbackReason = zod.input<typeof UpdatesRollbackReason>;
export type UpdatesRollbackReasonOutput = zod.output<typeof UpdatesRollbackReason>;

export const UpdatesUnavailable = zod.object({
  reason: UpdatesRollbackReason,
  state: zod.enum(["unavailable"]),
});

export type UpdatesUnavailable = zod.input<typeof UpdatesUnavailable>;
export type UpdatesUnavailableOutput = zod.output<typeof UpdatesUnavailable>;

export const UpdatesRollback = zod.discriminatedUnion("state", [
  UpdatesOffered,
  UpdatesUnavailable,
]);

export type UpdatesRollback = zod.input<typeof UpdatesRollback>;
export type UpdatesRollbackOutput = zod.output<typeof UpdatesRollback>;

export const UpdatesRollbackPreview = zod.object({
  backup: UpdatesBackup.describe("The Backup it restores"),
  dockerWorkers: zod.array(UpdatesDockerWorker).describe("Each Docker Worker to go back by hand"),
  lost: UpdatesLost.describe("The Grabs and Imports since the Backup, which the rollback undoes"),
  version: zod.string().describe("The version Roll back returns to"),
});

export type UpdatesRollbackPreview = zod.input<typeof UpdatesRollbackPreview>;
export type UpdatesRollbackPreviewOutput = zod.output<typeof UpdatesRollbackPreview>;

export const UpdatesRunStep = zod.object({
  at: zod.iso.datetime({ offset: true }).describe("When the step started"),
  step: zod.enum(["preflight", "download", "finishingJobs", "restart", "startupCheck", "passed"]),
});

export type UpdatesRunStep = zod.input<typeof UpdatesRunStep>;
export type UpdatesRunStepOutput = zod.output<typeof UpdatesRunStep>;

export const UpdatesRun = zod.object({
  cause: zod
    .enum(["window", "now", "rollback"])
    .describe("window: the automatic install; now: Update now; rollback: Roll back"),
  from: zod.string(),
  steps: zod.array(UpdatesRunStep).describe("Each step reached so far, in order"),
  to: zod.string(),
});

export type UpdatesRun = zod.input<typeof UpdatesRun>;
export type UpdatesRunOutput = zod.output<typeof UpdatesRun>;

export const UpdatesUpdateSettings = zod.object({
  settings: zod
    .array(SettingField)
    .describe(
      "Whether SlipStream installs updates itself, which versions it installs and how long it waits after one is published",
    ),
});

export type UpdatesUpdateSettings = zod.input<typeof UpdatesUpdateSettings>;
export type UpdatesUpdateSettingsOutput = zod.output<typeof UpdatesUpdateSettings>;

export const UpdatesView = zod.object({
  actions: zod
    .array(zod.enum(["check", "install", "cancel", "rollBack"]))
    .describe("What the Admin may do now"),
  candidate: zod
    .union([UpdatesFound, zod.null()])
    .describe("The version an update would install; null when there is none"),
  current: zod
    .string()
    .nullable()
    .describe("This Node's version, such as 2.5.0; null for a development build"),
  details: UpdatesDetails,
  lead: UpdatesLead.describe(
    "The state the page leads with and its facts. The web client writes the sentence",
  ),
  nodes: zod.array(UpdatesNode).describe("This Node first, then every other"),
  rollback: UpdatesRollback.describe("Whether Roll back is offered, and why not"),
  run: zod
    .union([UpdatesRun, zod.null()])
    .describe("The update or rollback running now; null while none runs"),
  whatsNew: zod
    .array(UpdatesRelease)
    .describe(
      "Every version after this one up to the candidate, newest first; with no candidate, the versions an update in the last day installed",
    ),
});

export type UpdatesView = zod.input<typeof UpdatesView>;
export type UpdatesViewOutput = zod.output<typeof UpdatesView>;

export const wipeInputBodyJoinCodeMax = 1024;

export const WipeInputBody = zod.object({
  joinCode: zod.string().min(1).max(wipeInputBodyJoinCodeMax),
});

export type WipeInputBody = zod.input<typeof WipeInputBody>;
export type WipeInputBodyOutput = zod.output<typeof WipeInputBody>;

export const WorkPlanInputBody = zod.object({
  draft: FilesRenameDraft.exactOptional().describe(
    "Unsaved naming settings to plan under instead of the stored ones",
  ),
});

export type WorkPlanInputBody = zod.input<typeof WorkPlanInputBody>;
export type WorkPlanInputBodyOutput = zod.output<typeof WorkPlanInputBody>;

export const WorksSearchChoice = zod.object({
  label: zod.string(),
  value: zod.enum(["monitored", "first_level", "latest_level", "first_item", "none"]),
});

export type WorksSearchChoice = zod.input<typeof WorksSearchChoice>;
export type WorksSearchChoiceOutput = zod.output<typeof WorksSearchChoice>;

export const WorksAddSearch = zod.object({
  choices: zod.array(WorksSearchChoice).describe("In the order the add sheet lists them"),
  kind: zod
    .enum(["switch", "choice"])
    .describe("switch for a type of one Item, whose first choice is on and second off"),
});

export type WorksAddSearch = zod.input<typeof WorksAddSearch>;
export type WorksAddSearchOutput = zod.output<typeof WorksAddSearch>;

export const WorksArt = zod.object({
  kind: zod.string().describe("An artwork kind of the Content Type"),
  url: zod.string().describe("The artwork route for the image, without a size"),
});

export type WorksArt = zod.input<typeof WorksArt>;
export type WorksArtOutput = zod.output<typeof WorksArt>;

export const worksAvailabilityDateRegExp = new RegExp("^[0-9]{4}(-[0-9]{2}(-[0-9]{2})?)?$");

export const WorksAvailability = zod.object({
  basis: zod
    .string()
    .describe(
      "The rule that chose the date, in words, such as Digital release in United States; empty when the Content Type names none",
    ),
  date: zod.string().regex(worksAvailabilityDateRegExp).describe("YYYY, YYYY-MM or YYYY-MM-DD"),
});

export type WorksAvailability = zod.input<typeof WorksAvailability>;
export type WorksAvailabilityOutput = zod.output<typeof WorksAvailability>;

export const WorksItem = zod.object({
  artwork: zod.array(WorksArt).describe("By kind"),
  aside: zod.boolean().describe("It sits in an aside level"),
  availability: zod
    .union([WorksAvailability, zod.null()])
    .describe(
      "The day the Item counts as released and the rule that chose it; null while no date is known",
    ),
  fields: zod.array(WorksFieldValue),
  id: zod.uuid(),
  key: zod.string(),
  label: zod.string(),
  levelId: zod.uuid().nullable().describe("Null when the Content Type declares no levels"),
  monitored: zod.boolean(),
  position: zod.int().min(1),
  ratings: zod.array(WorksRating).describe("By source"),
  withdrawnAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the source stopped listing it; null while it lists it"),
});

export type WorksItem = zod.input<typeof WorksItem>;
export type WorksItemOutput = zod.output<typeof WorksItem>;

export const WorksLevel = zod.object({
  artwork: zod.array(WorksArt).describe("By kind"),
  aside: zod.boolean().describe("An outermost level outside the Work's main run, such as Specials"),
  depth: zod.int().min(1),
  fields: zod.array(WorksFieldValue),
  id: zod.uuid(),
  key: zod.string(),
  label: zod.string(),
  parentId: zod.uuid().nullable().describe("Null under the Work"),
  position: zod.int().min(1),
  withdrawnAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe("When the source stopped listing it; null while it lists it"),
});

export type WorksLevel = zod.input<typeof WorksLevel>;
export type WorksLevelOutput = zod.output<typeof WorksLevel>;

export const WorksWebLink = zod.object({
  key: zod.string().describe("The link's key, such as imdb"),
  kind: zod.enum(["page", "trailer"]),
  label: zod.string().describe("The site's name as a person reads it"),
  url: zod.url(),
});

export type WorksWebLink = zod.input<typeof WorksWebLink>;
export type WorksWebLinkOutput = zod.output<typeof WorksWebLink>;

export const WorksWorkMove = zod.object({
  batchId: zod.uuid(),
  phase: zod.enum(["queued", "transfer", "place", "switch", "cleanup", "failed", "canceled"]),
  toNodeId: zod.uuid(),
  toNodeName: zod.string(),
  unitId: zod.uuid(),
  waiting: zod
    .enum([
      "pair_busy",
      "low_priority",
      "node_offline",
      "no_route",
      "space",
      "renames",
      "downloading",
      "importing",
      "open_files",
      "playing",
      "media_servers",
      "guard",
      "linked_torrent",
      "reconciling",
    ])
    .exactOptional()
    .describe("What it waits for; absent while it waits for nothing"),
  words: zod.string().describe("What it does now, such as Copying to den"),
});

export type WorksWorkMove = zod.input<typeof WorksWorkMove>;
export type WorksWorkMoveOutput = zod.output<typeof WorksWorkMove>;

export const WorksOpenIn = zod.object({
  kind: MediaserversKind,
  label: zod.string().describe("The kind's name, such as Plex"),
  name: zod.string().describe("The Media Server's name, such as Living room Plex"),
  serverId: zod.uuid(),
  url: zod.url(),
});

export type WorksOpenIn = zod.input<typeof WorksOpenIn>;
export type WorksOpenInOutput = zod.output<typeof WorksOpenIn>;

export const WorksWorkProfile = zod.object({
  id: zod.uuid(),
  name: zod.string(),
});

export type WorksWorkProfile = zod.input<typeof WorksWorkProfile>;
export type WorksWorkProfileOutput = zod.output<typeof WorksWorkProfile>;

export const WorksWorkRoot = zod.object({
  id: zod.uuid(),
  nodeId: zod.uuid().describe("The Storage Node whose disk holds it"),
  path: zod.string().describe("The folder's path on that Node, in that Node's format"),
});

export type WorksWorkRoot = zod.input<typeof WorksWorkRoot>;
export type WorksWorkRootOutput = zod.output<typeof WorksWorkRoot>;

export const worksWorkViewContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const WorksWorkView = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  artwork: zod.array(WorksArt).describe("The Work's own images, by kind"),
  contentType: zod.string().regex(worksWorkViewContentTypeRegExp),
  fields: zod.array(WorksFieldValue),
  goneUpstreamAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When the metadata source last reported that it no longer has this Work; null while it has it",
    ),
  id: zod.uuid(),
  items: zod
    .array(WorksItem)
    .describe("By their level's order, live before withdrawn, then position"),
  key: zod.string(),
  label: zod.string(),
  levelFolders: zod
    .boolean()
    .describe("New files sit in a folder per level; unread for a Content Type with no levels"),
  levels: zod
    .array(WorksLevel)
    .describe("By depth, then their parent's order, live before withdrawn, then position"),
  links: zod
    .array(WorksWebLink)
    .describe("Pages about the Work on other sites, in its Content Type's order"),
  monitorAsides: zod
    .boolean()
    .describe("The Items of aside levels are part of the Work's monitoring choice"),
  monitorNew: zod
    .boolean()
    .describe(
      "Items a refresh adds arrive monitored, unless they sit in an aside level and monitorAsides is off",
    ),
  move: zod
    .union([WorksWorkMove, zod.null()])
    .describe("Its Move in flight, or failed; null for none"),
  openIn: zod.array(WorksOpenIn).describe("A link to the Work on each Media Server that holds it"),
  options: zod
    .array(SettingField)
    .describe(
      "The Content Type's own options for the Work, in Edit's order; empty when it has none",
    ),
  profile: WorksWorkProfile.describe("The Profile the Work wants from"),
  ratings: zod.array(WorksRating).describe("The Work's own, by source"),
  refreshedAt: zod.iso.datetime({ offset: true }),
  requestedBy: zod
    .string()
    .nullable()
    .describe(
      "The display name of whoever made the earliest Request naming the Work; null for none",
    ),
  root: zod
    .union([WorksWorkRoot, zod.null()])
    .describe("The root the Work lives in; null while it has none"),
  sortLabel: zod.string(),
});

export type WorksWorkView = zod.input<typeof WorksWorkView>;
export type WorksWorkViewOutput = zod.output<typeof WorksWorkView>;

export const WorksAdded = zod.object({
  created: zod.boolean().describe("False when the Work was already in the library"),
  work: WorksWorkView,
});

export type WorksAdded = zod.input<typeof WorksAdded>;
export type WorksAddedOutput = zod.output<typeof WorksAdded>;

export const WorksArtRoles = zod.object({
  backdrop: zod
    .string()
    .nullable()
    .describe("The kind shown behind the Work page's header; null when none"),
  poster: zod
    .string()
    .nullable()
    .describe("The kind the Library and the Work page show as its poster; null when none"),
  title: zod
    .string()
    .nullable()
    .describe("The kind of logo shown as the Work's title; null when none"),
});

export type WorksArtRoles = zod.input<typeof WorksArtRoles>;
export type WorksArtRolesOutput = zod.output<typeof WorksArtRoles>;

export const WorksArtworkKind = zod.object({
  depth: zod
    .int()
    .min(1)
    .exactOptional()
    .describe("The level's depth, 1 for the outermost; present only on tier level"),
  key: zod.string(),
  label: zod.string(),
  shape: zod.enum(["poster", "backdrop", "logo", "photo", "cover"]),
  tier: zod.enum(["work", "level", "item"]),
});

export type WorksArtworkKind = zod.input<typeof WorksArtworkKind>;
export type WorksArtworkKindOutput = zod.output<typeof WorksArtworkKind>;

export const WorksCandidate = zod.object({
  fields: zod.array(WorksFieldValue).describe("The Work's fields"),
  key: zod.string(),
  label: zod.string(),
  original: zod.string().describe("The label in its original language; empty when it is the label"),
  overview: zod.string().describe("One line; empty when the source has none"),
  posterUrl: zod
    .string()
    .nullable()
    .describe(
      "The artwork route for the result's poster, without a size; null when the source has none",
    ),
  unlisted: zod
    .boolean()
    .describe(
      "Another source found it and the Content Type's source doesn't list it, so it can't be added",
    ),
  workId: zod.uuid().nullable().describe("The Work, once it is in the library"),
});

export type WorksCandidate = zod.input<typeof WorksCandidate>;
export type WorksCandidateOutput = zod.output<typeof WorksCandidate>;

export const WorksCandidateList = zod.object({
  candidates: zod.array(WorksCandidate).describe("Best first"),
});

export type WorksCandidateList = zod.input<typeof WorksCandidateList>;
export type WorksCandidateListOutput = zod.output<typeof WorksCandidateList>;

export const WorksChanged = zod.object({
  workIds: zod.array(zod.string()),
});

export type WorksChanged = zod.input<typeof WorksChanged>;
export type WorksChangedOutput = zod.output<typeof WorksChanged>;

export const WorksNoun = zod.object({
  many: zod.string(),
  one: zod.string(),
});

export type WorksNoun = zod.input<typeof WorksNoun>;
export type WorksNounOutput = zod.output<typeof WorksNoun>;

export const WorksDatedKind = zod.object({
  key: zod.string().describe("Unique across Content Types"),
  label: zod.string(),
});

export type WorksDatedKind = zod.input<typeof WorksDatedKind>;
export type WorksDatedKindOutput = zod.output<typeof WorksDatedKind>;

export const WorksListing = zod.object({
  column: zod.boolean().describe("A column of the Library's table"),
  filter: zod
    .boolean()
    .describe("A filter: picked values for text and texts, a range for number, date and duration"),
  sort: zod.boolean().describe("A sort, with sections by its value"),
});

export type WorksListing = zod.input<typeof WorksListing>;
export type WorksListingOutput = zod.output<typeof WorksListing>;

export const WorksFieldSpec = zod.object({
  art: zod
    .string()
    .nullable()
    .describe(
      "The key of a Work artwork kind shown beside it, such as a studio's logo; null when none",
    ),
  depth: zod
    .int()
    .min(1)
    .exactOptional()
    .describe("The level's depth, 1 for the outermost; present only on tier level"),
  in: zod
    .array(zod.enum(["facts", "tagline", "overview", "about", "credits", "details", "code"]))
    .describe(
      "Every place the Work page shows it. Code is the short identifier the many-Items layout shows before an Item's label",
    ),
  key: zod.string(),
  kind: zod.enum(["text", "number", "date", "duration", "texts", "people", "link"]),
  label: zod.string(),
  list: WorksListing.describe(
    "Where the Library uses it; all false for a field of a level or an Item",
  ),
  tier: zod.enum(["work", "level", "item"]),
  with: zod
    .string()
    .nullable()
    .describe(
      "The key of a text field of the same tier shown in brackets after it; null when none",
    ),
});

export type WorksFieldSpec = zod.input<typeof WorksFieldSpec>;
export type WorksFieldSpecOutput = zod.output<typeof WorksFieldSpec>;

export const worksContentTypeIdRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const WorksContentType = zod.object({
  addSearch: WorksAddSearch.describe("What the add sheet's Search after adding offers"),
  art: WorksArtRoles,
  artwork: zod.array(WorksArtworkKind).describe("The kinds of image its Works and Items carry"),
  aside: zod
    .union([WorksNoun, zod.null()])
    .describe(
      "What the type calls its outermost levels outside a Work's main run, such as Specials; null when it marks none",
    ),
  availability: zod
    .string()
    .describe(
      "The label of the Library's availability column and sort, such as Next airing; empty reads Available",
    ),
  dated: zod
    .array(WorksDatedKind)
    .describe("The kinds of release date its Works put on the Calendar, in its order"),
  enabled: zod.boolean(),
  fields: zod.array(WorksFieldSpec),
  icon: zod.enum(["film", "tv", "note", "open-book", "headphones", "panels", "image", "shapes"]),
  id: zod.string().regex(worksContentTypeIdRegExp),
  item: WorksNoun,
  items: zod
    .enum(["one", "many"])
    .describe("How many Items a Work holds, which sets the Work page's layout"),
  levels: zod.array(WorksNoun).describe("Outermost first; empty when Items hang off the Work"),
  name: zod.string(),
  ratings: zod
    .array(zod.string())
    .describe(
      "The ratings sources its Works show, in order. The first a Work holds is its hero rating",
    ),
  releases: zod
    .string()
    .describe(
      "The verb for unreleased Items coming out, as in Episodes 4 to 7 air 12 October; empty reads come out",
    ),
  source: zod.string().describe("Its metadata source's name, such as TMDB"),
  work: WorksNoun,
});

export type WorksContentType = zod.input<typeof WorksContentType>;
export type WorksContentTypeOutput = zod.output<typeof WorksContentType>;

export const WorksContentTypeList = zod.object({
  contentTypes: zod.array(WorksContentType),
});

export type WorksContentTypeList = zod.input<typeof WorksContentTypeList>;
export type WorksContentTypeListOutput = zod.output<typeof WorksContentTypeList>;

export const worksContentTypesChangedContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const WorksContentTypesChanged = zod.object({
  contentType: zod.string().regex(worksContentTypesChangedContentTypeRegExp),
});

export type WorksContentTypesChanged = zod.input<typeof WorksContentTypesChanged>;
export type WorksContentTypesChangedOutput = zod.output<typeof WorksContentTypesChanged>;

export const worksDeletePlanBytesMin = 0;

export const worksDeletePlanDownloadingMin = 0;

export const worksDeletePlanFilesMin = 0;

export const worksDeletePlanKeptMin = 0;

export const worksDeletePlanWorksMin = 0;

export const WorksDeletePlan = zod.object({
  bytes: zod.int().min(worksDeletePlanBytesMin).describe("The size of their library files"),
  downloading: zod
    .int()
    .min(worksDeletePlanDownloadingMin)
    .describe(
      "Their unfinished downloads, whose torrents keep downloading and seeding in the client",
    ),
  files: zod
    .int()
    .min(worksDeletePlanFilesMin)
    .describe("Their library files, Kept files included"),
  kept: zod.int().min(worksDeletePlanKeptMin).describe("Their Kept files"),
  works: zod.int().min(worksDeletePlanWorksMin).describe("The Works it removes"),
});

export type WorksDeletePlan = zod.input<typeof WorksDeletePlan>;
export type WorksDeletePlanOutput = zod.output<typeof WorksDeletePlan>;

export const WorksDoneOutcome = zod.object({
  outcome: zod.enum(["done"]),
  workId: zod.uuid(),
});

export type WorksDoneOutcome = zod.input<typeof WorksDoneOutcome>;
export type WorksDoneOutcomeOutput = zod.output<typeof WorksDoneOutcome>;

export const WorksSkippedOutcome = zod.object({
  outcome: zod.enum(["skipped"]),
  reason: zod
    .enum(["already", "work_has_files", "work_gone_upstream", "work_not_found"])
    .describe("Why the action left the Work as it was"),
  workId: zod.uuid(),
});

export type WorksSkippedOutcome = zod.input<typeof WorksSkippedOutcome>;
export type WorksSkippedOutcomeOutput = zod.output<typeof WorksSkippedOutcome>;

export const WorksOutcomeProblem = zod.object({
  code: zod
    .string()
    .describe("The code a request for this Work alone would have been refused with"),
  detail: zod.string().exactOptional(),
  title: zod.string(),
});

export type WorksOutcomeProblem = zod.input<typeof WorksOutcomeProblem>;
export type WorksOutcomeProblemOutput = zod.output<typeof WorksOutcomeProblem>;

export const WorksFailedOutcome = zod.object({
  outcome: zod.enum(["failed"]),
  problem: WorksOutcomeProblem,
  workId: zod.uuid(),
});

export type WorksFailedOutcome = zod.input<typeof WorksFailedOutcome>;
export type WorksFailedOutcomeOutput = zod.output<typeof WorksFailedOutcome>;

export const WorksOutcome = zod.discriminatedUnion("outcome", [
  WorksDoneOutcome,
  WorksSkippedOutcome,
  WorksFailedOutcome,
]);

export type WorksOutcome = zod.input<typeof WorksOutcome>;
export type WorksOutcomeOutput = zod.output<typeof WorksOutcome>;

export const WorksDeleted = zod.object({
  outcomes: zod.array(WorksOutcome).describe("One per Work, in request order"),
  plan: WorksDeletePlan,
});

export type WorksDeleted = zod.input<typeof WorksDeleted>;
export type WorksDeletedOutput = zod.output<typeof WorksDeleted>;

export const worksDeletingWorkIdsMax = 20000;

export const WorksDeleting = zod.object({
  files: zod
    .enum(["delete", "leave"])
    .describe("Delete the Works' library files from disk, or leave them where they are"),
  preview: zod
    .boolean()
    .exactOptional()
    .describe("Return the plan and the outcomes it predicts, and delete nothing"),
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksDeletingWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksDeleting = zod.input<typeof WorksDeleting>;
export type WorksDeletingOutput = zod.output<typeof WorksDeleting>;

export const WorksEnabled = zod.object({
  enabled: zod.boolean(),
});

export type WorksEnabled = zod.input<typeof WorksEnabled>;
export type WorksEnabledOutput = zod.output<typeof WorksEnabled>;

export const worksRowRatingScaleExclusiveMin = 0;

export const worksRowRatingValueMin = 0;

export const WorksRowRating = zod.object({
  scale: zod.number().gt(worksRowRatingScaleExclusiveMin).describe("The value's maximum"),
  source: zod.string().describe("The ratings source, such as imdb"),
  value: zod.number().min(worksRowRatingValueMin),
});

export type WorksRowRating = zod.input<typeof WorksRowRating>;
export type WorksRowRatingOutput = zod.output<typeof WorksRowRating>;

export const worksLibraryRowAvailableOnRegExp = new RegExp("^[0-9]{4}(-[0-9]{2}(-[0-9]{2})?)?$");
export const worksLibraryRowBytesMin = 0;

export const worksLibraryRowContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const worksLibraryRowFilesMin = 0;

export const worksLibraryRowGoneFilesMin = 0;

export const worksLibraryRowItemsMin = 0;

export const worksLibraryRowKeptMin = 0;

export const worksLibraryRowNeedsYouMin = 0;

export const WorksLibraryRow = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  addedBy: zod
    .enum(["admin", "scan"])
    .describe("Who added it: an Admin, or a library scan that matched a folder on disk"),
  availableOn: zod
    .string()
    .regex(worksLibraryRowAvailableOnRegExp)
    .nullable()
    .describe(
      "Its one Item's availability date, or for many Items the earliest not yet out, else the latest out, read over its monitored Items, or over every Item while none is monitored; null while none of those has a date",
    ),
  bytes: zod
    .int()
    .min(worksLibraryRowBytesMin)
    .describe("The size of its library files, Kept files included"),
  cells: FilesStateCounts.describe(
    "Its monitored Items' Editions at each Target, counted by state",
  ),
  contentType: zod.string().regex(worksLibraryRowContentTypeRegExp),
  files: zod.int().min(worksLibraryRowFilesMin).describe("Its library files, Kept files included"),
  goneFiles: zod
    .int()
    .min(worksLibraryRowGoneFilesMin)
    .describe(
      "Its files a library scan found missing from its root, which the other counts leave out",
    ),
  goneUpstreamAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When the metadata source last reported that it no longer has this Work; null while it has it",
    ),
  id: zod.uuid(),
  itemStatus: FilesStateCounts.describe(
    "Its monitored Items by status; an Item with no Target isn't counted",
  ),
  items: zod
    .int()
    .min(worksLibraryRowItemsMin)
    .describe(
      "Its monitored Items that its source still lists, the only Items the status and counts read",
    ),
  kept: zod.int().min(worksLibraryRowKeptMin).describe("Its Kept files"),
  key: zod.string(),
  label: zod.string(),
  monitored: zod
    .enum(["all", "some", "none"])
    .describe("How many of the Items its source still lists are monitored"),
  needsYou: zod
    .int()
    .min(worksLibraryRowNeedsYouMin)
    .describe(
      "The entries of its Needs you, leaving out not_found ones, which show on the Work page only",
    ),
  posterUrl: zod
    .string()
    .nullable()
    .describe("The artwork route for its poster, without a size; null when it has none"),
  profileId: zod.uuid(),
  rating: zod
    .union([WorksRowRating, zod.null()])
    .describe(
      "The first of its Content Type's ratings sources that it holds; null when it holds none",
    ),
  refreshedAt: zod.iso.datetime({ offset: true }),
  rootId: zod.uuid().nullable().describe("Null while the Work has no root"),
  sortLabel: zod.string(),
  status: zod
    .union([FilesState, zod.null()])
    .describe(
      "The most urgent status among its monitored Items, in the order failed, missing, downloading, upgradable, unreleased, met; null while none of them has a Target",
    ),
  subtitleReport: zod.boolean().describe("An open subtitle report on the Work is in Needs you"),
  subtitles: zod
    .union([zod.literal("missing"), zod.literal("none_passed"), zod.literal(null)])
    .nullable()
    .describe(
      "missing while a wanted subtitle of one of its files has nothing that meets it, none_passed when the last search for one found subtitles and none matched the timing; null while every wanted subtitle is met",
    ),
  values: zod
    .record(zod.string(), Bare)
    .describe(
      "Its listed fields by key: a string for text and date, a number for number and duration in ms, a list of strings for texts; a field it lacks is left out",
    ),
  wanted: zod
    .union([
      zod.literal("failed"),
      zod.literal("missing"),
      zod.literal("upgrade"),
      zod.literal("gone"),
      zod.literal(null),
    ])
    .nullable()
    .describe(
      "The first reason Wanted lists it for, in this order; null while Wanted doesn't list it",
    ),
});

export type WorksLibraryRow = zod.input<typeof WorksLibraryRow>;
export type WorksLibraryRowOutput = zod.output<typeof WorksLibraryRow>;

export const WorksLibraryRows = zod.object({
  rows: zod.array(WorksLibraryRow).describe("By sort label, then id"),
});

export type WorksLibraryRows = zod.input<typeof WorksLibraryRows>;
export type WorksLibraryRowsOutput = zod.output<typeof WorksLibraryRows>;

export const worksMonitoredChangeWorkIdsMax = 20000;

export const WorksMonitoredChange = zod.object({
  on: zod
    .boolean()
    .describe(
      "Apply the All preset to each Work, keeping its own aside choice, or None with asides off",
    ),
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksMonitoredChangeWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksMonitoredChange = zod.input<typeof WorksMonitoredChange>;
export type WorksMonitoredChangeOutput = zod.output<typeof WorksMonitoredChange>;

export const worksMonitoringChangeWorkIdsMax = 20000;

export const WorksMonitoringChange = zod.object({
  includeAsides: zod
    .boolean()
    .describe("Monitor the aside Items the preset picks, and new ones when it monitors new Items"),
  monitorNew: zod
    .boolean()
    .exactOptional()
    .describe("Whether to monitor Items a refresh adds; left out, the preset decides"),
  preset: zod.enum(["all", "future", "missing", "existing", "first", "latest", "none"]),
  preview: zod
    .boolean()
    .describe("Return what the change would start and stop monitoring, and save nothing"),
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksMonitoringChangeWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksMonitoringChange = zod.input<typeof WorksMonitoringChange>;
export type WorksMonitoringChangeOutput = zod.output<typeof WorksMonitoringChange>;

export const worksScopeCountItemsMin = 0;

export const WorksScopeCount = zod.object({
  items: zod.int().min(worksScopeCountItemsMin),
  scope: zod.enum(["monitored", "first_level", "latest_level", "first_item", "none"]),
});

export type WorksScopeCount = zod.input<typeof WorksScopeCount>;
export type WorksScopeCountOutput = zod.output<typeof WorksScopeCount>;

export const WorksPresetCount = zod.object({
  monitors: zod.int().describe("Live Items the preset monitors, asides left out"),
  monitorsNew: zod.boolean().describe("Whether the preset monitors Items a refresh adds"),
  preset: zod.enum(["all", "future", "missing", "existing", "first", "latest", "none"]),
  searches: zod
    .array(WorksScopeCount)
    .describe("How many of the Items the preset monitors each add search scope searches"),
});

export type WorksPresetCount = zod.input<typeof WorksPresetCount>;
export type WorksPresetCountOutput = zod.output<typeof WorksPresetCount>;

export const WorksPresetCounts = zod.object({
  asides: zod.int().describe("Items in aside levels, which Include adds to a preset"),
  choices: zod.array(WorksPresetCount).describe("One per preset, in the order the presets show"),
});

export type WorksPresetCounts = zod.input<typeof WorksPresetCounts>;
export type WorksPresetCountsOutput = zod.output<typeof WorksPresetCounts>;

export const WorksMonitoringDoneOutcome = zod.object({
  counts: zod
    .union([WorksPresetCounts, zod.null()])
    .describe("What each preset would monitor of the Work; null unless a preview"),
  outcome: zod.enum(["done"]),
  start: zod.int().describe("Items the change starts monitoring"),
  stop: zod.int().describe("Items the change stops monitoring"),
  workId: zod.uuid(),
});

export type WorksMonitoringDoneOutcome = zod.input<typeof WorksMonitoringDoneOutcome>;
export type WorksMonitoringDoneOutcomeOutput = zod.output<typeof WorksMonitoringDoneOutcome>;

export const WorksMonitoringSkippedOutcome = zod.object({
  counts: zod
    .union([WorksPresetCounts, zod.null()])
    .describe("What each preset would monitor of the Work; null unless a preview"),
  outcome: zod.enum(["skipped"]),
  reason: zod.enum(["already"]).describe("Why the change left the Work as it was"),
  workId: zod.uuid(),
});

export type WorksMonitoringSkippedOutcome = zod.input<typeof WorksMonitoringSkippedOutcome>;
export type WorksMonitoringSkippedOutcomeOutput = zod.output<typeof WorksMonitoringSkippedOutcome>;

export const WorksMonitoringOutcome = zod.discriminatedUnion("outcome", [
  WorksMonitoringDoneOutcome,
  WorksMonitoringSkippedOutcome,
  WorksFailedOutcome,
]);

export type WorksMonitoringOutcome = zod.input<typeof WorksMonitoringOutcome>;
export type WorksMonitoringOutcomeOutput = zod.output<typeof WorksMonitoringOutcome>;

export const WorksMonitoringList = zod.object({
  outcomes: zod.array(WorksMonitoringOutcome).describe("One per Work, in request order"),
});

export type WorksMonitoringList = zod.input<typeof WorksMonitoringList>;
export type WorksMonitoringListOutput = zod.output<typeof WorksMonitoringList>;

export const worksNewWorkContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");
export const worksNewWorkKeyMax = 200;

export const WorksNewWork = zod.object({
  contentType: zod.string().regex(worksNewWorkContentTypeRegExp),
  includeAsides: zod
    .boolean()
    .exactOptional()
    .describe(
      "Add every Item of the aside levels, such as Specials, to what the preset monitors, now and as new ones arrive; left out, the type's add default",
    ),
  key: zod
    .string()
    .min(1)
    .max(worksNewWorkKeyMax)
    .describe("The Work's key at its metadata source"),
  levelFolders: zod
    .boolean()
    .exactOptional()
    .describe(
      "Put a new Work's files in a folder per level; left out, the type's add default. Ignored for a Content Type with no levels",
    ),
  preset: zod
    .enum(["all", "future", "missing", "existing", "first", "latest", "none"])
    .exactOptional()
    .describe(
      "The monitoring preset a new Work's Items follow; left out, the type's add default. Adding a Work already in the library changes nothing",
    ),
  profileId: zod
    .uuid()
    .exactOptional()
    .describe("The Profile the new Work gets; left out, the type's default"),
  remember: zod
    .boolean()
    .exactOptional()
    .describe(
      "Make each choice given here its type's default for the next add. Adding a Work already in the library changes no default",
    ),
  rootId: zod
    .uuid()
    .exactOptional()
    .describe(
      "The root of the Content Type a new Work lives in; left out, the type's default, or none while the type has no root",
    ),
  search: zod
    .enum(["monitored", "first_level", "latest_level", "first_item", "none"])
    .exactOptional()
    .describe(
      "What to search once the Work is added, one of its Content Type's addSearch choices; left out, nothing",
    ),
});

export type WorksNewWork = zod.input<typeof WorksNewWork>;
export type WorksNewWorkOutput = zod.output<typeof WorksNewWork>;

export const WorksOptionsChange = zod.object({
  levelFolders: zod
    .boolean()
    .exactOptional()
    .describe("Whether the Work's files go in a folder per level; left out, it keeps its own"),
  preview: zod.boolean().describe("Answer what the change would withdraw and write nothing"),
  type: zod
    .record(zod.string(), zod.unknown())
    .exactOptional()
    .describe("The Content Type's own options to change, by key"),
});

export type WorksOptionsChange = zod.input<typeof WorksOptionsChange>;
export type WorksOptionsChangeOutput = zod.output<typeof WorksOptionsChange>;

export const WorksOptionsChanged = zod.object({
  levelFolders: zod.boolean(),
  moves: zod
    .boolean()
    .describe("The change fetches the Work again, so its Items may move between levels"),
  options: zod.array(SettingField).describe("The Content Type's own options for the Work"),
  withdraws: zod
    .int()
    .describe("Items the source no longer lists under the new options; they keep their files"),
});

export type WorksOptionsChanged = zod.input<typeof WorksOptionsChanged>;
export type WorksOptionsChangedOutput = zod.output<typeof WorksOptionsChanged>;

export const WorksOutcomeList = zod.object({
  outcomes: zod.array(WorksOutcome).describe("One per Work, in request order"),
});

export type WorksOutcomeList = zod.input<typeof WorksOutcomeList>;
export type WorksOutcomeListOutput = zod.output<typeof WorksOutcomeList>;

export const worksTreeContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const WorksTree = zod.object({
  addedAt: zod.iso.datetime({ offset: true }),
  artwork: zod.array(WorksArt).describe("The Work's own images, by kind"),
  contentType: zod.string().regex(worksTreeContentTypeRegExp),
  fields: zod.array(WorksFieldValue),
  goneUpstreamAt: zod.iso
    .datetime({ offset: true })
    .nullable()
    .describe(
      "When the metadata source last reported that it no longer has this Work; null while it has it",
    ),
  id: zod.uuid(),
  items: zod
    .array(WorksItem)
    .describe("By their level's order, live before withdrawn, then position"),
  key: zod.string(),
  label: zod.string(),
  levels: zod
    .array(WorksLevel)
    .describe("By depth, then their parent's order, live before withdrawn, then position"),
  ratings: zod.array(WorksRating).describe("The Work's own, by source"),
  refreshedAt: zod.iso.datetime({ offset: true }),
  sortLabel: zod.string(),
});

export type WorksTree = zod.input<typeof WorksTree>;
export type WorksTreeOutput = zod.output<typeof WorksTree>;

export const WorksPreviewed = zod.object({
  inLibrary: zod
    .boolean()
    .describe("Whether the Work is in the library; while it isn't, the ids in work name nothing"),
  presets: zod
    .union([WorksPresetCounts, zod.null()])
    .describe(
      "What each monitoring preset would monitor of the Work; null while it is in the library",
    ),
  work: WorksTree,
});

export type WorksPreviewed = zod.input<typeof WorksPreviewed>;
export type WorksPreviewedOutput = zod.output<typeof WorksPreviewed>;

export const worksProfileChangeWorkIdsMax = 20000;

export const WorksProfileChange = zod.object({
  profileId: zod
    .uuid()
    .describe("The Profile to give each Work; a Work with its own Edition list keeps it"),
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksProfileChangeWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksProfileChange = zod.input<typeof WorksProfileChange>;
export type WorksProfileChangeOutput = zod.output<typeof WorksProfileChange>;

export const WorksProfileChanged = zod.object({
  impact: TargetsImpact,
  outcomes: zod.array(WorksOutcome).describe("One per Work, in request order"),
});

export type WorksProfileChanged = zod.input<typeof WorksProfileChanged>;
export type WorksProfileChangedOutput = zod.output<typeof WorksProfileChanged>;

export const worksRefreshingWorkIdsMax = 20000;

export const WorksRefreshing = zod.object({
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksRefreshingWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksRefreshing = zod.input<typeof WorksRefreshing>;
export type WorksRefreshingOutput = zod.output<typeof WorksRefreshing>;

export const WorksRemoved = zod.object({
  workIds: zod.array(zod.string()),
});

export type WorksRemoved = zod.input<typeof WorksRemoved>;
export type WorksRemovedOutput = zod.output<typeof WorksRemoved>;

export const worksRootChangeWorkIdsMax = 20000;

export const WorksRootChange = zod.object({
  rootId: zod.uuid().describe("The root each Work moves to; a Work with files stays where it is"),
  workIds: zod
    .array(zod.uuid())
    .min(1)
    .max(worksRootChangeWorkIdsMax)
    .describe("A repeated id counts once"),
});

export type WorksRootChange = zod.input<typeof WorksRootChange>;
export type WorksRootChangeOutput = zod.output<typeof WorksRootChange>;

export const WorksSearchResult = zod.object({
  rows: zod
    .array(WorksLibraryRow)
    .describe("The rows of the first limit of them, in the same order"),
  workIds: zod.array(zod.string()).describe("Every matching Work, best first"),
});

export type WorksSearchResult = zod.input<typeof WorksSearchResult>;
export type WorksSearchResultOutput = zod.output<typeof WorksSearchResult>;

export const WorksSettingsChange = zod.object({
  values: zod
    .record(zod.string(), zod.unknown())
    .describe("Each setting's new value by key, all or none; null resets one to its default"),
});

export type WorksSettingsChange = zod.input<typeof WorksSettingsChange>;
export type WorksSettingsChangeOutput = zod.output<typeof WorksSettingsChange>;

export const worksTypeChangedContentTypeRegExp = new RegExp("^[a-z][a-z0-9]{1,15}$");

export const WorksTypeChanged = zod.object({
  contentType: zod.string().regex(worksTypeChangedContentTypeRegExp),
});

export type WorksTypeChanged = zod.input<typeof WorksTypeChanged>;
export type WorksTypeChangedOutput = zod.output<typeof WorksTypeChanged>;

export const WorksTypeSettings = zod.object({
  settings: zod.array(SettingField).describe("In the Content Type's order; empty when it has none"),
});

export type WorksTypeSettings = zod.input<typeof WorksTypeSettings>;
export type WorksTypeSettingsOutput = zod.output<typeof WorksTypeSettings>;

export const worksWorkMonitoredItemIdsMax = 20000;

export const worksWorkMonitoredLevelIdsMax = 20000;

export const WorksWorkMonitored = zod.object({
  itemIds: zod.array(zod.uuid()).max(worksWorkMonitoredItemIdsMax),
  levelIds: zod
    .array(zod.uuid())
    .max(worksWorkMonitoredLevelIdsMax)
    .describe("Each level stands for every Item under it"),
  on: zod.boolean().describe("Monitor the levels and Items, or stop"),
});

export type WorksWorkMonitored = zod.input<typeof WorksWorkMonitored>;
export type WorksWorkMonitoredOutput = zod.output<typeof WorksWorkMonitored>;

export const LiveEventBackupsChanged = zod.object({
  event: zod.enum(["backups.changed"]),
  data: BackupsChanged,
});

export type LiveEventBackupsChanged = zod.input<typeof LiveEventBackupsChanged>;
export type LiveEventBackupsChangedOutput = zod.output<typeof LiveEventBackupsChanged>;

export const LiveEventCertificatesChanged = zod.object({
  event: zod.enum(["certificates.changed"]),
  data: CertificatesChanged,
});

export type LiveEventCertificatesChanged = zod.input<typeof LiveEventCertificatesChanged>;
export type LiveEventCertificatesChangedOutput = zod.output<typeof LiveEventCertificatesChanged>;

export const LiveEventConversionsChanged = zod.object({
  event: zod.enum(["conversions.changed"]),
  data: ConversionsChanged,
});

export type LiveEventConversionsChanged = zod.input<typeof LiveEventConversionsChanged>;
export type LiveEventConversionsChangedOutput = zod.output<typeof LiveEventConversionsChanged>;

export const LiveEventConversionsLive = zod.object({
  event: zod.enum(["conversions.live"]),
  data: ConversionsLiveSample,
});

export type LiveEventConversionsLive = zod.input<typeof LiveEventConversionsLive>;
export type LiveEventConversionsLiveOutput = zod.output<typeof LiveEventConversionsLive>;

export const LiveEventDownloadClientsChanged = zod.object({
  event: zod.enum(["download-clients.changed"]),
  data: DownloadclientsClientsChanged,
});

export type LiveEventDownloadClientsChanged = zod.input<typeof LiveEventDownloadClientsChanged>;
export type LiveEventDownloadClientsChangedOutput = zod.output<
  typeof LiveEventDownloadClientsChanged
>;

export const LiveEventFilesChanged = zod.object({
  event: zod.enum(["files.changed"]),
  data: FilesChanged,
});

export type LiveEventFilesChanged = zod.input<typeof LiveEventFilesChanged>;
export type LiveEventFilesChangedOutput = zod.output<typeof LiveEventFilesChanged>;

export const LiveEventFilesMoved = zod.object({
  event: zod.enum(["files.moved"]),
  data: FilesMoved,
});

export type LiveEventFilesMoved = zod.input<typeof LiveEventFilesMoved>;
export type LiveEventFilesMovedOutput = zod.output<typeof LiveEventFilesMoved>;

export const LiveEventFilesReadyChanged = zod.object({
  event: zod.enum(["files.ready-changed"]),
  data: FilesReadyChanged,
});

export type LiveEventFilesReadyChanged = zod.input<typeof LiveEventFilesReadyChanged>;
export type LiveEventFilesReadyChangedOutput = zod.output<typeof LiveEventFilesReadyChanged>;

export const LiveEventFirstrunChanged = zod.object({
  event: zod.enum(["firstrun.changed"]),
  data: FirstrunChanged,
});

export type LiveEventFirstrunChanged = zod.input<typeof LiveEventFirstrunChanged>;
export type LiveEventFirstrunChangedOutput = zod.output<typeof LiveEventFirstrunChanged>;

export const LiveEventGrabsBlocklistChanged = zod.object({
  event: zod.enum(["grabs.blocklist-changed"]),
  data: GrabsBlocklistChanged,
});

export type LiveEventGrabsBlocklistChanged = zod.input<typeof LiveEventGrabsBlocklistChanged>;
export type LiveEventGrabsBlocklistChangedOutput = zod.output<
  typeof LiveEventGrabsBlocklistChanged
>;

export const LiveEventGrabsChanged = zod.object({
  event: zod.enum(["grabs.changed"]),
  data: GrabsChanged,
});

export type LiveEventGrabsChanged = zod.input<typeof LiveEventGrabsChanged>;
export type LiveEventGrabsChangedOutput = zod.output<typeof LiveEventGrabsChanged>;

export const LiveEventGrabsQueueChanged = zod.object({
  event: zod.enum(["grabs.queue-changed"]),
  data: GrabsQueueChanged,
});

export type LiveEventGrabsQueueChanged = zod.input<typeof LiveEventGrabsQueueChanged>;
export type LiveEventGrabsQueueChangedOutput = zod.output<typeof LiveEventGrabsQueueChanged>;

export const LiveEventGrabsSearchChanged = zod.object({
  event: zod.enum(["grabs.search-changed"]),
  data: GrabsSearchChanged,
});

export type LiveEventGrabsSearchChanged = zod.input<typeof LiveEventGrabsSearchChanged>;
export type LiveEventGrabsSearchChangedOutput = zod.output<typeof LiveEventGrabsSearchChanged>;

export const LiveEventHealthChanged = zod.object({
  event: zod.enum(["health.changed"]),
  data: HealthChanged,
});

export type LiveEventHealthChanged = zod.input<typeof LiveEventHealthChanged>;
export type LiveEventHealthChangedOutput = zod.output<typeof LiveEventHealthChanged>;

export const LiveEventHistoryChanged = zod.object({
  event: zod.enum(["history.changed"]),
  data: HistoryChanged,
});

export type LiveEventHistoryChanged = zod.input<typeof LiveEventHistoryChanged>;
export type LiveEventHistoryChangedOutput = zod.output<typeof LiveEventHistoryChanged>;

export const LiveEventHistoryCleared = zod.object({
  event: zod.enum(["history.cleared"]),
  data: HistoryCleared,
});

export type LiveEventHistoryCleared = zod.input<typeof LiveEventHistoryCleared>;
export type LiveEventHistoryClearedOutput = zod.output<typeof LiveEventHistoryCleared>;

export const LiveEventHomeSettingsChanged = zod.object({
  event: zod.enum(["home.settings-changed"]),
  data: HomeSettingsChanged,
});

export type LiveEventHomeSettingsChanged = zod.input<typeof LiveEventHomeSettingsChanged>;
export type LiveEventHomeSettingsChangedOutput = zod.output<typeof LiveEventHomeSettingsChanged>;

export const LiveEventIdentityAccountsChanged = zod.object({
  event: zod.enum(["identity.accounts-changed"]),
  data: IdentityAccountsChanged,
});

export type LiveEventIdentityAccountsChanged = zod.input<typeof LiveEventIdentityAccountsChanged>;
export type LiveEventIdentityAccountsChangedOutput = zod.output<
  typeof LiveEventIdentityAccountsChanged
>;

export const LiveEventIdentityAddressChanged = zod.object({
  event: zod.enum(["identity.address-changed"]),
  data: IdentityAddressChanged,
});

export type LiveEventIdentityAddressChanged = zod.input<typeof LiveEventIdentityAddressChanged>;
export type LiveEventIdentityAddressChangedOutput = zod.output<
  typeof LiveEventIdentityAddressChanged
>;

export const LiveEventIdentityLinksChanged = zod.object({
  event: zod.enum(["identity.links-changed"]),
  data: IdentityLinksChanged,
});

export type LiveEventIdentityLinksChanged = zod.input<typeof LiveEventIdentityLinksChanged>;
export type LiveEventIdentityLinksChangedOutput = zod.output<typeof LiveEventIdentityLinksChanged>;

export const LiveEventIdentityPasskeysChanged = zod.object({
  event: zod.enum(["identity.passkeys-changed"]),
  data: IdentityPasskeysChanged,
});

export type LiveEventIdentityPasskeysChanged = zod.input<typeof LiveEventIdentityPasskeysChanged>;
export type LiveEventIdentityPasskeysChangedOutput = zod.output<
  typeof LiveEventIdentityPasskeysChanged
>;

export const LiveEventIdentityResetLinkSent = zod.object({
  event: zod.enum(["identity.reset-link-sent"]),
  data: IdentityResetLinkSent,
});

export type LiveEventIdentityResetLinkSent = zod.input<typeof LiveEventIdentityResetLinkSent>;
export type LiveEventIdentityResetLinkSentOutput = zod.output<
  typeof LiveEventIdentityResetLinkSent
>;

export const LiveEventIdentitySessionsChanged = zod.object({
  event: zod.enum(["identity.sessions-changed"]),
  data: IdentitySessionsChanged,
});

export type LiveEventIdentitySessionsChanged = zod.input<typeof LiveEventIdentitySessionsChanged>;
export type LiveEventIdentitySessionsChangedOutput = zod.output<
  typeof LiveEventIdentitySessionsChanged
>;

export const LiveEventImportsChanged = zod.object({
  event: zod.enum(["imports.changed"]),
  data: ImportsChanged,
});

export type LiveEventImportsChanged = zod.input<typeof LiveEventImportsChanged>;
export type LiveEventImportsChangedOutput = zod.output<typeof LiveEventImportsChanged>;

export const LiveEventIndexersCatalogChanged = zod.object({
  event: zod.enum(["indexers.catalog-changed"]),
  data: IndexersCatalogChanged,
});

export type LiveEventIndexersCatalogChanged = zod.input<typeof LiveEventIndexersCatalogChanged>;
export type LiveEventIndexersCatalogChangedOutput = zod.output<
  typeof LiveEventIndexersCatalogChanged
>;

export const LiveEventIndexersChanged = zod.object({
  event: zod.enum(["indexers.changed"]),
  data: IndexersChanged,
});

export type LiveEventIndexersChanged = zod.input<typeof LiveEventIndexersChanged>;
export type LiveEventIndexersChangedOutput = zod.output<typeof LiveEventIndexersChanged>;

export const LiveEventIndexersRssChanged = zod.object({
  event: zod.enum(["indexers.rss-changed"]),
  data: IndexersRSSChanged,
});

export type LiveEventIndexersRssChanged = zod.input<typeof LiveEventIndexersRssChanged>;
export type LiveEventIndexersRssChangedOutput = zod.output<typeof LiveEventIndexersRssChanged>;

export const LiveEventIndexersSettingsChanged = zod.object({
  event: zod.enum(["indexers.settings-changed"]),
  data: IndexersSettingsChanged,
});

export type LiveEventIndexersSettingsChanged = zod.input<typeof LiveEventIndexersSettingsChanged>;
export type LiveEventIndexersSettingsChangedOutput = zod.output<
  typeof LiveEventIndexersSettingsChanged
>;

export const LiveEventIndexersStatusChanged = zod.object({
  event: zod.enum(["indexers.status-changed"]),
  data: IndexersStatusChanged,
});

export type LiveEventIndexersStatusChanged = zod.input<typeof LiveEventIndexersStatusChanged>;
export type LiveEventIndexersStatusChangedOutput = zod.output<
  typeof LiveEventIndexersStatusChanged
>;

export const LiveEventIntakeChanged = zod.object({
  event: zod.enum(["intake.changed"]),
  data: EngineChanged,
});

export type LiveEventIntakeChanged = zod.input<typeof LiveEventIntakeChanged>;
export type LiveEventIntakeChangedOutput = zod.output<typeof LiveEventIntakeChanged>;

export const LiveEventJobsChanged = zod.object({
  event: zod.enum(["jobs.changed"]),
  data: JobsChanged,
});

export type LiveEventJobsChanged = zod.input<typeof LiveEventJobsChanged>;
export type LiveEventJobsChangedOutput = zod.output<typeof LiveEventJobsChanged>;

export const LiveEventLiveAccessChanged = zod.object({
  event: zod.enum(["live.access-changed"]),
  data: LiveAccessChanged,
});

export type LiveEventLiveAccessChanged = zod.input<typeof LiveEventLiveAccessChanged>;
export type LiveEventLiveAccessChangedOutput = zod.output<typeof LiveEventLiveAccessChanged>;

export const LiveEventLiveResync = zod.object({
  event: zod.enum(["live.resync"]),
  data: LiveResync,
});

export type LiveEventLiveResync = zod.input<typeof LiveEventLiveResync>;
export type LiveEventLiveResyncOutput = zod.output<typeof LiveEventLiveResync>;

export const LiveEventLiveSessionEnded = zod.object({
  event: zod.enum(["live.session-ended"]),
  data: LiveSessionEnded,
});

export type LiveEventLiveSessionEnded = zod.input<typeof LiveEventLiveSessionEnded>;
export type LiveEventLiveSessionEndedOutput = zod.output<typeof LiveEventLiveSessionEnded>;

export const LiveEventMediaServersAccessChanged = zod.object({
  event: zod.enum(["media-servers.access-changed"]),
  data: MediaserversAccessChanged,
});

export type LiveEventMediaServersAccessChanged = zod.input<
  typeof LiveEventMediaServersAccessChanged
>;
export type LiveEventMediaServersAccessChangedOutput = zod.output<
  typeof LiveEventMediaServersAccessChanged
>;

export const LiveEventMediaServersChanged = zod.object({
  event: zod.enum(["media-servers.changed"]),
  data: MediaserversChanged,
});

export type LiveEventMediaServersChanged = zod.input<typeof LiveEventMediaServersChanged>;
export type LiveEventMediaServersChangedOutput = zod.output<typeof LiveEventMediaServersChanged>;

export const LiveEventMediaServersItemsFound = zod.object({
  event: zod.enum(["media-servers.items-found"]),
  data: MediaserversFound,
});

export type LiveEventMediaServersItemsFound = zod.input<typeof LiveEventMediaServersItemsFound>;
export type LiveEventMediaServersItemsFoundOutput = zod.output<
  typeof LiveEventMediaServersItemsFound
>;

export const LiveEventMediaServersMyAccessChanged = zod.object({
  event: zod.enum(["media-servers.my-access-changed"]),
  data: MediaserversMyAccessChanged,
});

export type LiveEventMediaServersMyAccessChanged = zod.input<
  typeof LiveEventMediaServersMyAccessChanged
>;
export type LiveEventMediaServersMyAccessChangedOutput = zod.output<
  typeof LiveEventMediaServersMyAccessChanged
>;

export const LiveEventMediaServersPlaysChanged = zod.object({
  event: zod.enum(["media-servers.plays-changed"]),
  data: MediaserversPlaysChanged,
});

export type LiveEventMediaServersPlaysChanged = zod.input<typeof LiveEventMediaServersPlaysChanged>;
export type LiveEventMediaServersPlaysChangedOutput = zod.output<
  typeof LiveEventMediaServersPlaysChanged
>;

export const LiveEventMediaServersRecovered = zod.object({
  event: zod.enum(["media-servers.recovered"]),
  data: MediaserversRecovered,
});

export type LiveEventMediaServersRecovered = zod.input<typeof LiveEventMediaServersRecovered>;
export type LiveEventMediaServersRecoveredOutput = zod.output<
  typeof LiveEventMediaServersRecovered
>;

export const LiveEventMediaServersSessionsChanged = zod.object({
  event: zod.enum(["media-servers.sessions-changed"]),
  data: MediaserversSessionsChanged,
});

export type LiveEventMediaServersSessionsChanged = zod.input<
  typeof LiveEventMediaServersSessionsChanged
>;
export type LiveEventMediaServersSessionsChangedOutput = zod.output<
  typeof LiveEventMediaServersSessionsChanged
>;

export const LiveEventMediaServersUnhealthy = zod.object({
  event: zod.enum(["media-servers.unhealthy"]),
  data: MediaserversWentUnhealthy,
});

export type LiveEventMediaServersUnhealthy = zod.input<typeof LiveEventMediaServersUnhealthy>;
export type LiveEventMediaServersUnhealthyOutput = zod.output<
  typeof LiveEventMediaServersUnhealthy
>;

export const LiveEventMetadataChanged = zod.object({
  event: zod.enum(["metadata.changed"]),
  data: MetadataChanged,
});

export type LiveEventMetadataChanged = zod.input<typeof LiveEventMetadataChanged>;
export type LiveEventMetadataChangedOutput = zod.output<typeof LiveEventMetadataChanged>;

export const LiveEventMovesChanged = zod.object({
  event: zod.enum(["moves.changed"]),
  data: MovesChanged,
});

export type LiveEventMovesChanged = zod.input<typeof LiveEventMovesChanged>;
export type LiveEventMovesChangedOutput = zod.output<typeof LiveEventMovesChanged>;

export const LiveEventNamingChanged = zod.object({
  event: zod.enum(["naming.changed"]),
  data: NamingChanged,
});

export type LiveEventNamingChanged = zod.input<typeof LiveEventNamingChanged>;
export type LiveEventNamingChangedOutput = zod.output<typeof LiveEventNamingChanged>;

export const LiveEventNodeSettingsChanged = zod.object({
  event: zod.enum(["node.settings-changed"]),
  data: NodesSettingsChanged,
});

export type LiveEventNodeSettingsChanged = zod.input<typeof LiveEventNodeSettingsChanged>;
export type LiveEventNodeSettingsChangedOutput = zod.output<typeof LiveEventNodeSettingsChanged>;

export const LiveEventNodesChanged = zod.object({
  event: zod.enum(["nodes.changed"]),
  data: NodesChanged,
});

export type LiveEventNodesChanged = zod.input<typeof LiveEventNodesChanged>;
export type LiveEventNodesChangedOutput = zod.output<typeof LiveEventNodesChanged>;

export const LiveEventNodesFenced = zod.object({
  event: zod.enum(["nodes.fenced"]),
  data: NodesFenced,
});

export type LiveEventNodesFenced = zod.input<typeof LiveEventNodesFenced>;
export type LiveEventNodesFencedOutput = zod.output<typeof LiveEventNodesFenced>;

export const LiveEventNodesTraffic = zod.object({
  event: zod.enum(["nodes.traffic"]),
  data: NodesTraffic,
});

export type LiveEventNodesTraffic = zod.input<typeof LiveEventNodesTraffic>;
export type LiveEventNodesTrafficOutput = zod.output<typeof LiveEventNodesTraffic>;

export const LiveEventNotificationsChanged = zod.object({
  event: zod.enum(["notifications.changed"]),
  data: NotificationsChanged,
});

export type LiveEventNotificationsChanged = zod.input<typeof LiveEventNotificationsChanged>;
export type LiveEventNotificationsChangedOutput = zod.output<typeof LiveEventNotificationsChanged>;

export const LiveEventNotificationsMyChanged = zod.object({
  event: zod.enum(["notifications.my-changed"]),
  data: NotificationsMyChanged,
});

export type LiveEventNotificationsMyChanged = zod.input<typeof LiveEventNotificationsMyChanged>;
export type LiveEventNotificationsMyChangedOutput = zod.output<
  typeof LiveEventNotificationsMyChanged
>;

export const LiveEventNotificationsSeen = zod.object({
  event: zod.enum(["notifications.seen"]),
  data: NotificationsSeen,
});

export type LiveEventNotificationsSeen = zod.input<typeof LiveEventNotificationsSeen>;
export type LiveEventNotificationsSeenOutput = zod.output<typeof LiveEventNotificationsSeen>;

export const LiveEventReachabilityChanged = zod.object({
  event: zod.enum(["reachability.changed"]),
  data: ReachabilityChanged,
});

export type LiveEventReachabilityChanged = zod.input<typeof LiveEventReachabilityChanged>;
export type LiveEventReachabilityChangedOutput = zod.output<typeof LiveEventReachabilityChanged>;

export const LiveEventReconcilingChanged = zod.object({
  event: zod.enum(["reconciling.changed"]),
  data: ReconcilingChanged,
});

export type LiveEventReconcilingChanged = zod.input<typeof LiveEventReconcilingChanged>;
export type LiveEventReconcilingChangedOutput = zod.output<typeof LiveEventReconcilingChanged>;

export const LiveEventRequestsChanged = zod.object({
  event: zod.enum(["requests.changed"]),
  data: RequestsChanged,
});

export type LiveEventRequestsChanged = zod.input<typeof LiveEventRequestsChanged>;
export type LiveEventRequestsChangedOutput = zod.output<typeof LiveEventRequestsChanged>;

export const LiveEventRequestsListed = zod.object({
  event: zod.enum(["requests.listed"]),
  data: RequestsListed,
});

export type LiveEventRequestsListed = zod.input<typeof LiveEventRequestsListed>;
export type LiveEventRequestsListedOutput = zod.output<typeof LiveEventRequestsListed>;

export const LiveEventRequestsMyChanged = zod.object({
  event: zod.enum(["requests.my-changed"]),
  data: RequestsMyChanged,
});

export type LiveEventRequestsMyChanged = zod.input<typeof LiveEventRequestsMyChanged>;
export type LiveEventRequestsMyChangedOutput = zod.output<typeof LiveEventRequestsMyChanged>;

export const LiveEventRootsChanged = zod.object({
  event: zod.enum(["roots.changed"]),
  data: RootsChanged,
});

export type LiveEventRootsChanged = zod.input<typeof LiveEventRootsChanged>;
export type LiveEventRootsChangedOutput = zod.output<typeof LiveEventRootsChanged>;

export const LiveEventSubtitlesAttempt = zod.object({
  event: zod.enum(["subtitles.attempt"]),
  data: SubtitlesAttempted,
});

export type LiveEventSubtitlesAttempt = zod.input<typeof LiveEventSubtitlesAttempt>;
export type LiveEventSubtitlesAttemptOutput = zod.output<typeof LiveEventSubtitlesAttempt>;

export const LiveEventSubtitlesChanged = zod.object({
  event: zod.enum(["subtitles.changed"]),
  data: SubtitlesChanged,
});

export type LiveEventSubtitlesChanged = zod.input<typeof LiveEventSubtitlesChanged>;
export type LiveEventSubtitlesChangedOutput = zod.output<typeof LiveEventSubtitlesChanged>;

export const LiveEventSubtitlesMyReportsChanged = zod.object({
  event: zod.enum(["subtitles.my-reports-changed"]),
  data: SubtitlesMyReportsChanged,
});

export type LiveEventSubtitlesMyReportsChanged = zod.input<
  typeof LiveEventSubtitlesMyReportsChanged
>;
export type LiveEventSubtitlesMyReportsChangedOutput = zod.output<
  typeof LiveEventSubtitlesMyReportsChanged
>;

export const LiveEventSubtitlesProvidersChanged = zod.object({
  event: zod.enum(["subtitles.providers-changed"]),
  data: SubtitlesProvidersChanged,
});

export type LiveEventSubtitlesProvidersChanged = zod.input<
  typeof LiveEventSubtitlesProvidersChanged
>;
export type LiveEventSubtitlesProvidersChangedOutput = zod.output<
  typeof LiveEventSubtitlesProvidersChanged
>;

export const LiveEventSubtitlesReportsChanged = zod.object({
  event: zod.enum(["subtitles.reports-changed"]),
  data: SubtitlesReportsChanged,
});

export type LiveEventSubtitlesReportsChanged = zod.input<typeof LiveEventSubtitlesReportsChanged>;
export type LiveEventSubtitlesReportsChangedOutput = zod.output<
  typeof LiveEventSubtitlesReportsChanged
>;

export const LiveEventTargetsChanged = zod.object({
  event: zod.enum(["targets.changed"]),
  data: TargetsChanged,
});

export type LiveEventTargetsChanged = zod.input<typeof LiveEventTargetsChanged>;
export type LiveEventTargetsChangedOutput = zod.output<typeof LiveEventTargetsChanged>;

export const LiveEventTasksChanged = zod.object({
  event: zod.enum(["tasks.changed"]),
  data: TasksChanged,
});

export type LiveEventTasksChanged = zod.input<typeof LiveEventTasksChanged>;
export type LiveEventTasksChangedOutput = zod.output<typeof LiveEventTasksChanged>;

export const LiveEventTasksProgress = zod.object({
  event: zod.enum(["tasks.progress"]),
  data: TasksProgressed,
});

export type LiveEventTasksProgress = zod.input<typeof LiveEventTasksProgress>;
export type LiveEventTasksProgressOutput = zod.output<typeof LiveEventTasksProgress>;

export const LiveEventTorrentsChanged = zod.object({
  event: zod.enum(["torrents.changed"]),
  data: DownloadclientsChanged,
});

export type LiveEventTorrentsChanged = zod.input<typeof LiveEventTorrentsChanged>;
export type LiveEventTorrentsChangedOutput = zod.output<typeof LiveEventTorrentsChanged>;

export const LiveEventTorrentsLive = zod.object({
  event: zod.enum(["torrents.live"]),
  data: DownloadclientsLiveTick,
});

export type LiveEventTorrentsLive = zod.input<typeof LiveEventTorrentsLive>;
export type LiveEventTorrentsLiveOutput = zod.output<typeof LiveEventTorrentsLive>;

export const LiveEventTrackersChanged = zod.object({
  event: zod.enum(["trackers.changed"]),
  data: IndexersTrackerChanged,
});

export type LiveEventTrackersChanged = zod.input<typeof LiveEventTrackersChanged>;
export type LiveEventTrackersChangedOutput = zod.output<typeof LiveEventTrackersChanged>;

export const LiveEventTrackersSeedingChanged = zod.object({
  event: zod.enum(["trackers.seeding-changed"]),
  data: TrackersSeedingChanged,
});

export type LiveEventTrackersSeedingChanged = zod.input<typeof LiveEventTrackersSeedingChanged>;
export type LiveEventTrackersSeedingChangedOutput = zod.output<
  typeof LiveEventTrackersSeedingChanged
>;

export const LiveEventTransfersChanged = zod.object({
  event: zod.enum(["transfers.changed"]),
  data: TransfersChanged,
});

export type LiveEventTransfersChanged = zod.input<typeof LiveEventTransfersChanged>;
export type LiveEventTransfersChangedOutput = zod.output<typeof LiveEventTransfersChanged>;

export const LiveEventTrashChanged = zod.object({
  event: zod.enum(["trash.changed"]),
  data: TrashChanged,
});

export type LiveEventTrashChanged = zod.input<typeof LiveEventTrashChanged>;
export type LiveEventTrashChangedOutput = zod.output<typeof LiveEventTrashChanged>;

export const LiveEventUpdatesChanged = zod.object({
  event: zod.enum(["updates.changed"]),
  data: UpdatesChanged,
});

export type LiveEventUpdatesChanged = zod.input<typeof LiveEventUpdatesChanged>;
export type LiveEventUpdatesChangedOutput = zod.output<typeof LiveEventUpdatesChanged>;

export const LiveEventVolumesChanged = zod.object({
  event: zod.enum(["volumes.changed"]),
  data: RootsVolumesChanged,
});

export type LiveEventVolumesChanged = zod.input<typeof LiveEventVolumesChanged>;
export type LiveEventVolumesChangedOutput = zod.output<typeof LiveEventVolumesChanged>;

export const LiveEventWorksChanged = zod.object({
  event: zod.enum(["works.changed"]),
  data: WorksChanged,
});

export type LiveEventWorksChanged = zod.input<typeof LiveEventWorksChanged>;
export type LiveEventWorksChangedOutput = zod.output<typeof LiveEventWorksChanged>;

export const LiveEventWorksContentTypesChanged = zod.object({
  event: zod.enum(["works.content-types-changed"]),
  data: WorksContentTypesChanged,
});

export type LiveEventWorksContentTypesChanged = zod.input<typeof LiveEventWorksContentTypesChanged>;
export type LiveEventWorksContentTypesChangedOutput = zod.output<
  typeof LiveEventWorksContentTypesChanged
>;

export const LiveEventWorksRemoved = zod.object({
  event: zod.enum(["works.removed"]),
  data: WorksRemoved,
});

export type LiveEventWorksRemoved = zod.input<typeof LiveEventWorksRemoved>;
export type LiveEventWorksRemovedOutput = zod.output<typeof LiveEventWorksRemoved>;

export const LiveEventWorksTypeChanged = zod.object({
  event: zod.enum(["works.type-changed"]),
  data: WorksTypeChanged,
});

export type LiveEventWorksTypeChanged = zod.input<typeof LiveEventWorksTypeChanged>;
export type LiveEventWorksTypeChangedOutput = zod.output<typeof LiveEventWorksTypeChanged>;

export const LiveEvent = zod.discriminatedUnion("event", [
  LiveEventBackupsChanged,
  LiveEventCertificatesChanged,
  LiveEventConversionsChanged,
  LiveEventConversionsLive,
  LiveEventDownloadClientsChanged,
  LiveEventFilesChanged,
  LiveEventFilesMoved,
  LiveEventFilesReadyChanged,
  LiveEventFirstrunChanged,
  LiveEventGrabsBlocklistChanged,
  LiveEventGrabsChanged,
  LiveEventGrabsQueueChanged,
  LiveEventGrabsSearchChanged,
  LiveEventHealthChanged,
  LiveEventHistoryChanged,
  LiveEventHistoryCleared,
  LiveEventHomeSettingsChanged,
  LiveEventIdentityAccountsChanged,
  LiveEventIdentityAddressChanged,
  LiveEventIdentityLinksChanged,
  LiveEventIdentityPasskeysChanged,
  LiveEventIdentityResetLinkSent,
  LiveEventIdentitySessionsChanged,
  LiveEventImportsChanged,
  LiveEventIndexersCatalogChanged,
  LiveEventIndexersChanged,
  LiveEventIndexersRssChanged,
  LiveEventIndexersSettingsChanged,
  LiveEventIndexersStatusChanged,
  LiveEventIntakeChanged,
  LiveEventJobsChanged,
  LiveEventLiveAccessChanged,
  LiveEventLiveResync,
  LiveEventLiveSessionEnded,
  LiveEventMediaServersAccessChanged,
  LiveEventMediaServersChanged,
  LiveEventMediaServersItemsFound,
  LiveEventMediaServersMyAccessChanged,
  LiveEventMediaServersPlaysChanged,
  LiveEventMediaServersRecovered,
  LiveEventMediaServersSessionsChanged,
  LiveEventMediaServersUnhealthy,
  LiveEventMetadataChanged,
  LiveEventMovesChanged,
  LiveEventNamingChanged,
  LiveEventNodeSettingsChanged,
  LiveEventNodesChanged,
  LiveEventNodesFenced,
  LiveEventNodesTraffic,
  LiveEventNotificationsChanged,
  LiveEventNotificationsMyChanged,
  LiveEventNotificationsSeen,
  LiveEventReachabilityChanged,
  LiveEventReconcilingChanged,
  LiveEventRequestsChanged,
  LiveEventRequestsListed,
  LiveEventRequestsMyChanged,
  LiveEventRootsChanged,
  LiveEventSubtitlesAttempt,
  LiveEventSubtitlesChanged,
  LiveEventSubtitlesMyReportsChanged,
  LiveEventSubtitlesProvidersChanged,
  LiveEventSubtitlesReportsChanged,
  LiveEventTargetsChanged,
  LiveEventTasksChanged,
  LiveEventTasksProgress,
  LiveEventTorrentsChanged,
  LiveEventTorrentsLive,
  LiveEventTrackersChanged,
  LiveEventTrackersSeedingChanged,
  LiveEventTransfersChanged,
  LiveEventTrashChanged,
  LiveEventUpdatesChanged,
  LiveEventVolumesChanged,
  LiveEventWorksChanged,
  LiveEventWorksContentTypesChanged,
  LiveEventWorksRemoved,
  LiveEventWorksTypeChanged,
]);

export type LiveEvent = zod.input<typeof LiveEvent>;
export type LiveEventOutput = zod.output<typeof LiveEvent>;

export const LogEventLogRecord = zod.object({
  event: zod.enum(["log.record"]),
  data: SystemLogRecord,
});

export type LogEventLogRecord = zod.input<typeof LogEventLogRecord>;
export type LogEventLogRecordOutput = zod.output<typeof LogEventLogRecord>;

export const LogEventLogReset = zod.object({
  event: zod.enum(["log.reset"]),
  data: SystemLogReset,
});

export type LogEventLogReset = zod.input<typeof LogEventLogReset>;
export type LogEventLogResetOutput = zod.output<typeof LogEventLogReset>;

export const LogEvent = zod.discriminatedUnion("event", [LogEventLogRecord, LogEventLogReset]);

export type LogEvent = zod.input<typeof LogEvent>;
export type LogEventOutput = zod.output<typeof LogEvent>;
