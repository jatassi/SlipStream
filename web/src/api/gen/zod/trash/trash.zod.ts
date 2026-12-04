import * as zod from "zod";

import {
  AddTargetInputBody,
  ChooseInputBody,
  FileNamesInputBody,
  FirstRunInputBody,
  SettingsInputBody,
  TrashCheckStarted,
  TrashChosen,
  TrashFileNamesSet,
  TrashFirstRunSaved,
  TrashQualityProfiles,
  TrashReviewList,
  TrashStatus,
  TrashTargetAdded,
  TrashTrackingList,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary Read where the library stands against TRaSH Guides: the snapshot it follows, the latest check, what it tracks, what waits for the Admin and the section's settings
 */
export const GetTrashGuidesResponse = TrashStatus;

/**
 * @summary Run the TRaSH Guides check now
 */
export const CheckTrashGuidesResponse = TrashCheckStarted;

/**
 * @summary Set a Content Type's folder and file templates to TRaSH Guides' and follow them
 */
export const setTrashFileNamesQueryUnwantedDefault = `delete`;
export const setTrashFileNamesQueryConfirmMin = 0;

export const setTrashFileNamesQueryConfirmMadeMin = 0;

export const SetTrashFileNamesQueryParams = zod.object({
  preview: zod
    .boolean()
    .exactOptional()
    .describe("Return what the change would do and save nothing"),
  unwanted: zod
    .enum(["delete", "keep"])
    .default(setTrashFileNamesQueryUnwantedDefault)
    .describe("What happens to the files no Target uses after the change"),
  confirm: zod
    .int()
    .min(setTrashFileNamesQueryConfirmMin)
    .exactOptional()
    .describe(
      "The unwanted file count the Admin confirmed from the preview: a save that would delete more is refused with impact_changed",
    ),
  confirmMade: zod
    .int()
    .min(setTrashFileNamesQueryConfirmMadeMin)
    .exactOptional()
    .describe(
      "The made file count the Admin confirmed from the preview: a save that would make more is refused with impact_changed",
    ),
});

export const SetTrashFileNamesBody = FileNamesInputBody;

export const SetTrashFileNamesResponse = TrashFileNamesSet;

/**
 * @summary Save first-run setup's TRaSH Guides step: replace the starter Target in each row's default Profile and set the file names, as one save
 */
export const saveTrashFirstRunQueryUnwantedDefault = `delete`;
export const saveTrashFirstRunQueryConfirmMin = 0;

export const saveTrashFirstRunQueryConfirmMadeMin = 0;

export const SaveTrashFirstRunQueryParams = zod.object({
  preview: zod
    .boolean()
    .exactOptional()
    .describe("Return what the change would do and save nothing"),
  unwanted: zod
    .enum(["delete", "keep"])
    .default(saveTrashFirstRunQueryUnwantedDefault)
    .describe("What happens to the files no Target uses after the change"),
  confirm: zod
    .int()
    .min(saveTrashFirstRunQueryConfirmMin)
    .exactOptional()
    .describe(
      "The unwanted file count the Admin confirmed from the preview: a save that would delete more is refused with impact_changed",
    ),
  confirmMade: zod
    .int()
    .min(saveTrashFirstRunQueryConfirmMadeMin)
    .exactOptional()
    .describe(
      "The made file count the Admin confirmed from the preview: a save that would make more is refused with impact_changed",
    ),
});

export const SaveTrashFirstRunBody = FirstRunInputBody;

export const SaveTrashFirstRunResponse = TrashFirstRunSaved;

/**
 * @summary List the quality profiles TRaSH Guides offers for an app, each as the Target it adds
 */
export const ListTrashQualityProfilesQueryParams = zod.object({
  app: zod.enum(["radarr", "sonarr"]).describe("The app whose quality profiles to list"),
});

export const ListTrashQualityProfilesResponse = TrashQualityProfiles;

/**
 * @summary List each tracked thing with changes from TRaSH Guides waiting for the Admin
 */
export const ListTrashReviewsResponse = TrashReviewList;

/**
 * @summary Save the Admin's choices for waiting changes and tracked things as one save
 */
export const chooseTrashReviewsQueryUnwantedDefault = `delete`;
export const chooseTrashReviewsQueryConfirmMin = 0;

export const chooseTrashReviewsQueryConfirmMadeMin = 0;

export const ChooseTrashReviewsQueryParams = zod.object({
  preview: zod
    .boolean()
    .exactOptional()
    .describe("Return what the change would do and save nothing"),
  unwanted: zod
    .enum(["delete", "keep"])
    .default(chooseTrashReviewsQueryUnwantedDefault)
    .describe("What happens to the files no Target uses after the change"),
  confirm: zod
    .int()
    .min(chooseTrashReviewsQueryConfirmMin)
    .exactOptional()
    .describe(
      "The unwanted file count the Admin confirmed from the preview: a save that would delete more is refused with impact_changed",
    ),
  confirmMade: zod
    .int()
    .min(chooseTrashReviewsQueryConfirmMadeMin)
    .exactOptional()
    .describe(
      "The made file count the Admin confirmed from the preview: a save that would make more is refused with impact_changed",
    ),
});

export const ChooseTrashReviewsBody = ChooseInputBody;

export const ChooseTrashReviewsResponse = TrashChosen;

/**
 * @summary Change the TRaSH Guides settings by key, all or none
 */
export const UpdateTrashSettingsBody = SettingsInputBody;

export const UpdateTrashSettingsResponse = TrashStatus;

/**
 * @summary Add a TRaSH Guides quality profile as a Target, with the Custom Formats it needs, and follow it
 */
export const addTrashTargetQueryUnwantedDefault = `delete`;
export const addTrashTargetQueryConfirmMin = 0;

export const addTrashTargetQueryConfirmMadeMin = 0;

export const AddTrashTargetQueryParams = zod.object({
  preview: zod
    .boolean()
    .exactOptional()
    .describe("Return what the change would do and save nothing"),
  unwanted: zod
    .enum(["delete", "keep"])
    .default(addTrashTargetQueryUnwantedDefault)
    .describe("What happens to the files no Target uses after the change"),
  confirm: zod
    .int()
    .min(addTrashTargetQueryConfirmMin)
    .exactOptional()
    .describe(
      "The unwanted file count the Admin confirmed from the preview: a save that would delete more is refused with impact_changed",
    ),
  confirmMade: zod
    .int()
    .min(addTrashTargetQueryConfirmMadeMin)
    .exactOptional()
    .describe(
      "The made file count the Admin confirmed from the preview: a save that would make more is refused with impact_changed",
    ),
});

export const AddTrashTargetBody = AddTargetInputBody;

export const AddTrashTargetResponse = TrashTargetAdded;

/**
 * @summary List what follows TRaSH Guides, with each thing's fields changed here
 */
export const ListTrashTrackingQueryParams = zod.object({
  format: zod.uuid().exactOptional().describe("Only the Custom Format with this id"),
  target: zod.uuid().exactOptional().describe("Only the Target with this id"),
});

export const ListTrashTrackingResponse = TrashTrackingList;

/**
 * @summary Keep a tracked thing as the Admin's own: it stops following TRaSH Guides and stays as it is
 */
export const StopTrashTrackingParams = zod.object({
  trackingId: zod.uuid(),
});

export const StopTrashTrackingResponse = zod.void();
