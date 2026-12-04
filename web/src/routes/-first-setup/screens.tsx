import type { QueryClient } from "@tanstack/react-query";
import type { ComponentType } from "react";

import type { FirstrunStepID, FirstrunStepState } from "../../api/gen/model";
import { getListDownloadClientsSuspenseQueryOptions } from "../../api/gen/query/downloadclients/downloadclients";
import { getGetAddressSuspenseQueryOptions } from "../../api/gen/query/identity/identity";
import { getGetMetadataSettingsSuspenseQueryOptions } from "../../api/gen/query/metadata/metadata";
import { getListNodesSuspenseQueryOptions } from "../../api/gen/query/nodes/nodes";
import {
  getListRootsSuspenseQueryOptions,
  getListVolumesSuspenseQueryOptions,
} from "../../api/gen/query/roots/roots";
import {
  getListProfilesSuspenseQueryOptions,
  getListQualitiesSuspenseQueryOptions,
  getListTargetsSuspenseQueryOptions,
} from "../../api/gen/query/targets/targets";
import { getGetNodeConfigSuspenseQueryOptions } from "../../api/gen/query/system/system";
// oxlint-disable-next-line import/max-dependencies -- the table names every step's screen and what it reads
import { getListContentTypesSuspenseQueryOptions } from "../../api/gen/query/works/works";
import { getListCustomFormatsSuspenseQueryOptions } from "../../api/gen/query/formats/formats";
import { ensureQuery, freshQuery } from "../../api/query-client";
import { AddressStep } from "./address-step";
import { BackupStep } from "./backup-step";
import { DownloadsStep } from "./downloads-step";
import type { StepNav } from "./frame";
import { LanguageStep } from "./language-step";
import { MediaStep } from "./media-step";
import { PasskeyStep } from "./passkey-step";
import { RemoteAccessStep } from "./remote-access-step";
import { RootsStep } from "./roots-step";
import { TargetsStep } from "./targets-step";
import { qualityProfilesOptions } from "../../trash/api";
import { trashApps } from "../../trash/words";
import { TrashStep } from "./trash-step";

export type StepBodyProps = { readonly step: FirstrunStepState; readonly nav: StepNav };

export type StepScreen = {
  readonly name: string;
  readonly title: string;
  readonly why: string;
  /** Where Settings keeps what the step sets, for the done screen's link from a skipped step. */
  readonly settings: string;
  readonly load: (queryClient: QueryClient) => Promise<void>;
  readonly Body: ComponentType<StepBodyProps>;
};

const nothing = () => Promise.resolve();

// Each in-step Node's settings hold its downloads folder, read live from the
// Node. Its row shows a failed read, so the step loads without it.
async function loadDownloadClients(queryClient: QueryClient) {
  const { cards } = await freshQuery(queryClient, getListDownloadClientsSuspenseQueryOptions());
  await Promise.allSettled(
    cards
      .filter((card) => card.inStep)
      .map((card) => freshQuery(queryClient, getGetNodeConfigSuspenseQueryOptions(card.nodeId))),
  );
}

// Each enabled kind of media that reads TRaSH Guides offers its app's quality profiles.
async function loadTrash(queryClient: QueryClient) {
  const [{ contentTypes }] = await Promise.all([
    freshQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
    freshQuery(queryClient, getListProfilesSuspenseQueryOptions()),
    freshQuery(queryClient, getListTargetsSuspenseQueryOptions()),
    ensureQuery(queryClient, getListQualitiesSuspenseQueryOptions()),
  ]);
  await Promise.all(
    contentTypes.flatMap((type) => {
      const app = trashApps[type.id];
      return type.enabled && app !== undefined
        ? [freshQuery(queryClient, qualityProfilesOptions(app))]
        : [];
    }),
  );
}

/** A screen for every step the server can list, so a step without one fails the build. */
export const screens = {
  address: {
    name: "Address",
    title: "Where people reach SlipStream",
    why: "Pick an address everyone in your household can reach, because Signup and Reset links use it.",
    settings: "/settings/address",
    load: async (queryClient) => {
      await freshQuery(queryClient, getGetAddressSuspenseQueryOptions());
    },
    Body: AddressStep,
  },
  passkey: {
    name: "Passkey",
    title: "Add a passkey",
    why: "Sign in on this device with its fingerprint, face or screen lock. Your PIN still works on any device.",
    settings: "/account?add=passkey",
    load: nothing,
    Body: PasskeyStep,
  },
  backup: {
    name: "Backup passphrase",
    title: "Save your Backup passphrase",
    why: "Every Backup is encrypted with this passphrase. Save it somewhere other than this machine.",
    settings: "/settings/backups",
    load: nothing,
    Body: BackupStep,
  },
  media: {
    name: "Kinds of media",
    title: "Kinds of media",
    why: "SlipStream shows only the kinds of media you turn on.",
    settings: "/settings/library-roots",
    load: async (queryClient) => {
      await freshQuery(queryClient, getListContentTypesSuspenseQueryOptions());
    },
    Body: MediaStep,
  },
  language: {
    name: "Language and region",
    title: "Language and region",
    why: "Titles and overviews use this language. The region sets the certification and the release date SlipStream uses for each movie.",
    settings: "/settings/metadata",
    load: async (queryClient) => {
      await freshQuery(queryClient, getGetMetadataSettingsSuspenseQueryOptions());
    },
    Body: LanguageStep,
  },
  roots: {
    name: "Library roots",
    title: "Library roots",
    why: "A library root is the folder where SlipStream keeps one kind of media's files.",
    settings: "/settings/library-roots",
    load: async (queryClient) => {
      await Promise.all([
        ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListRootsSuspenseQueryOptions()),
        ensureQuery(queryClient, getListNodesSuspenseQueryOptions()),
      ]);
    },
    Body: RootsStep,
  },
  downloads: {
    name: "Downloads",
    title: "Downloads",
    why: "Check where each Node saves downloads before the first one fills a drive you didn't expect.",
    settings: "/settings/download-clients",
    load: async (queryClient) => {
      await Promise.all([
        loadDownloadClients(queryClient),
        ensureQuery(queryClient, getListVolumesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListNodesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListRootsSuspenseQueryOptions()),
        ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
      ]);
    },
    Body: DownloadsStep,
  },
  trash: {
    name: "TRaSH Guides",
    title: "Start from TRaSH Guides",
    why: "TRaSH Guides is a community guide to which releases to download. SlipStream can start from its recommended Targets and update them when the guide changes.",
    settings: "/settings/trash-guides",
    load: loadTrash,
    Body: TrashStep,
  },
  targets: {
    name: "What SlipStream grabs",
    title: "What SlipStream grabs",
    why: "SlipStream downloads what each kind of media's default Profile accepts. Change that Profile's Targets here or later in Settings.",
    settings: "/settings/targets",
    load: async (queryClient) => {
      await Promise.all([
        ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListProfilesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListTargetsSuspenseQueryOptions()),
        ensureQuery(queryClient, getListQualitiesSuspenseQueryOptions()),
        ensureQuery(queryClient, getListCustomFormatsSuspenseQueryOptions()),
      ]);
    },
    Body: TargetsStep,
  },
  "remote-access": {
    name: "Remote access",
    title: "Remote access",
    why: "Choose what you want to use away from home. SlipStream then checks whether players outside your home can connect to it.",
    settings: "/nodes/remote-access",
    load: nothing,
    Body: RemoteAccessStep,
  },
} satisfies { readonly [S in FirstrunStepID]: StepScreen };
