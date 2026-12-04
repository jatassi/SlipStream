import * as zod from "zod";

import {
  ApproveInputBody,
  DenyInputBody,
  DenyManyInputBody,
  EmailsInputBody,
  MakeRequestInputBody,
  MemberRequestsInputBody,
  RequestsAdminPage,
  RequestsApproved,
  RequestsDetail,
  RequestsIdsBody,
  RequestsLibraryPage,
  RequestsMade,
  RequestsMemberPage,
  RequestsMemberRequest,
  RequestsMemberRequests,
  RequestsMemberStatus,
  RequestsMemberWork,
  RequestsOutcomes,
  RequestsRequestSettings,
  RequestsSearchResults,
  RequestsUsage,
  SettingsInputBody,
} from "../slipStream.schemas.zod.ts";

/**
 * @summary List the Works ready to watch
 */
export const listMemberLibraryQueryContentTypeMax = 64;

export const listMemberLibraryQueryQMax = 200;

export const listMemberLibraryQuerySortDefault = `added`;
export const listMemberLibraryQueryLimitDefault = 50;
export const listMemberLibraryQueryLimitMax = 50;

export const listMemberLibraryQueryCursorMax = 200;

export const ListMemberLibraryQueryParams = zod.object({
  contentType: zod
    .string()
    .max(listMemberLibraryQueryContentTypeMax)
    .exactOptional()
    .describe("Leave out for every Content Type Members can request"),
  q: zod.string().max(listMemberLibraryQueryQMax).exactOptional().describe("Words of the title"),
  sort: zod.enum(["added", "title"]).default(listMemberLibraryQuerySortDefault),
  limit: zod
    .int()
    .min(1)
    .max(listMemberLibraryQueryLimitMax)
    .default(listMemberLibraryQueryLimitDefault),
  cursor: zod.string().max(listMemberLibraryQueryCursorMax).exactOptional(),
});

export const ListMemberLibraryResponse = RequestsLibraryPage;

/**
 * @summary List your Requests and the ones you follow, or every Member's
 */
export const listMyRequestsQueryScopeDefault = `mine`;
export const listMyRequestsQueryViewDefault = `pending`;
export const listMyRequestsQuerySortDefault = `newest`;
export const listMyRequestsQueryContentTypeMax = 64;

export const listMyRequestsQueryCursorMax = 200;

export const ListMyRequestsQueryParams = zod.object({
  scope: zod.enum(["mine", "all"]).default(listMyRequestsQueryScopeDefault),
  view: zod
    .enum(["pending", "in-progress", "available", "denied"])
    .default(listMyRequestsQueryViewDefault),
  sort: zod.enum(["newest", "recently-available", "title"]).default(listMyRequestsQuerySortDefault),
  contentType: zod
    .string()
    .max(listMyRequestsQueryContentTypeMax)
    .exactOptional()
    .describe("Leave out for every Content Type"),
  cursor: zod.string().max(listMyRequestsQueryCursorMax).exactOptional(),
});

export const ListMyRequestsResponse = RequestsMemberPage;

/**
 * @summary Request a Work, or some of its levels and Items
 */
export const MakeRequestBody = MakeRequestInputBody;

export const MakeRequestResponse = RequestsMade;

/**
 * @summary Choose whether you get an email when something is ready to watch
 */
export const SetMyRequestEmailsBody = EmailsInputBody;

export const SetMyRequestEmailsResponse = zod.void();

/**
 * @summary Search the catalog for something to request
 */
export const searchRequestableQueryContentTypeMax = 64;

export const searchRequestableQueryQueryMax = 200;

export const SearchRequestableQueryParams = zod.object({
  contentType: zod
    .string()
    .max(searchRequestableQueryContentTypeMax)
    .exactOptional()
    .describe("Leave out to search every Content Type Members can request"),
  query: zod.string().min(1).max(searchRequestableQueryQueryMax),
});

export const SearchRequestableResponse = RequestsSearchResults;

/**
 * @summary Get whether you can request anything, and this week's Requests against your limit for each Content Type
 */
export const GetMyRequestsStatusResponse = RequestsMemberStatus;

/**
 * @summary Cancel your Pending Request. An Account that follows it takes it over
 */
export const CancelRequestParams = zod.object({
  id: zod.uuid(),
});

export const CancelRequestResponse = zod.void();

/**
 * @summary Get one Request
 */
export const GetMyRequestParams = zod.object({
  id: zod.uuid(),
});

export const GetMyRequestResponse = RequestsMemberRequest;

/**
 * @summary Stop following a Request
 */
export const UnfollowRequestParams = zod.object({
  id: zod.uuid(),
});

export const UnfollowRequestResponse = zod.void();

/**
 * @summary Follow another Member's Request to hear when it's ready to watch
 */
export const FollowRequestParams = zod.object({
  id: zod.uuid(),
});

export const FollowRequestResponse = zod.void();

/**
 * @summary Get a Work as a Member sees it
 */
export const getMemberWorkPathContentTypeMax = 64;

export const getMemberWorkPathKeyMax = 200;

export const GetMemberWorkParams = zod.object({
  contentType: zod.string().max(getMemberWorkPathContentTypeMax),
  key: zod.string().max(getMemberWorkPathKeyMax),
});

export const GetMemberWorkResponse = RequestsMemberWork;

/**
 * @summary Get a Member's auto-approve and Request limits, with this week's use
 */
export const GetMemberRequestsParams = zod.object({
  id: zod.uuid(),
});

export const GetMemberRequestsResponse = RequestsMemberRequests;

/**
 * @summary Change a Member's auto-approve and Request limits
 */
export const UpdateMemberRequestsParams = zod.object({
  id: zod.uuid(),
});

export const UpdateMemberRequestsBody = MemberRequestsInputBody;

export const UpdateMemberRequestsResponse = RequestsMemberRequests;

/**
 * @summary List one view of the Requests queue, with the count of every view
 */
export const listRequestsQueryViewDefault = `pending`;
export const listRequestsQueryContentTypeMax = 64;

export const listRequestsQueryCursorMax = 200;

export const ListRequestsQueryParams = zod.object({
  view: zod
    .enum(["pending", "in-progress", "available", "denied"])
    .default(listRequestsQueryViewDefault),
  contentType: zod
    .string()
    .max(listRequestsQueryContentTypeMax)
    .exactOptional()
    .describe("Leave out for every Content Type"),
  account: zod.uuid().exactOptional().describe("Leave out for every Account"),
  cursor: zod.string().max(listRequestsQueryCursorMax).exactOptional(),
});

export const ListRequestsResponse = RequestsAdminPage;

/**
 * @summary Approve up to 100 Pending Requests with every pick, answering how each went
 */
export const ApproveRequestsBody = RequestsIdsBody;

export const ApproveRequestsResponse = RequestsOutcomes;

/**
 * @summary Delete up to 100 Requests, answering how each went
 */
export const DeleteRequestsBody = RequestsIdsBody;

export const DeleteRequestsResponse = RequestsOutcomes;

/**
 * @summary Deny up to 100 Pending Requests with one reason, answering how each went
 */
export const DenyRequestsBody = DenyManyInputBody;

export const DenyRequestsResponse = RequestsOutcomes;

/**
 * @summary Get the Requests settings
 */
export const GetRequestSettingsResponse = RequestsRequestSettings;

/**
 * @summary Change the Requests settings, all or none
 */
export const UpdateRequestSettingsBody = SettingsInputBody;

export const UpdateRequestSettingsResponse = RequestsRequestSettings;

/**
 * @summary List each Member's Requests approved automatically this week
 */
export const ListRequestUsageResponse = RequestsUsage;

/**
 * @summary Delete a Request. The Work and its files stay
 */
export const DeleteRequestParams = zod.object({
  id: zod.uuid(),
});

export const DeleteRequestResponse = zod.void();

/**
 * @summary Get one Request with what approving it would do
 */
export const GetRequestParams = zod.object({
  id: zod.uuid(),
});

export const GetRequestResponse = RequestsDetail;

/**
 * @summary Approve a Pending Request, or some of its picks, adding the Work when it isn't in the library
 */
export const ApproveRequestParams = zod.object({
  id: zod.uuid(),
});

export const ApproveRequestBody = ApproveInputBody;

export const ApproveRequestResponse = RequestsApproved;

/**
 * @summary Deny a Pending Request with a reason the requester reads
 */
export const DenyRequestParams = zod.object({
  id: zod.uuid(),
});

export const DenyRequestBody = DenyInputBody;

export const DenyRequestResponse = zod.void();
