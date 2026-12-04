import { notFound } from "@tanstack/react-router";

import {
  getGetAPIKeySuspenseQueryOptions,
  getGetAddressSuspenseQueryOptions,
  getGetIdentitySettingsSuspenseQueryOptions,
} from "../api/gen/query/identity/identity";
import { getGetMailSettingsSuspenseQueryOptions } from "../api/gen/query/mail/mail";
import {
  getListCutsSuspenseQueryOptions,
  getListProfilesSuspenseQueryOptions,
  getListQualitiesSuspenseQueryOptions,
  getListTargetsSuspenseQueryOptions,
} from "../api/gen/query/targets/targets";
import { getListContentTypesSuspenseQueryOptions } from "../api/gen/query/works/works";
import { ensureQuery, freshQuery } from "../api/query-client";
import { downloadClientsSection } from "../download-clients/section";
import { customFormatsSection } from "../formats/section";
import { automaticSearchSection } from "../grabs/settings-section";
import { importingSection, libraryScanSection } from "../imports/section";
// oxlint-disable-next-line import/max-dependencies -- the table names every section of Settings
import { indexersSection } from "../indexers/section";
import { namingSection } from "../naming/section";
import { mediaServersSection } from "../media-servers/section";
import { notificationsSection } from "../notifications/section";
import { requestsSection } from "../requests/settings-section";
import { libraryRootsSection } from "../roots/section";
import { EditionsSection } from "../targets/editions-section";
import { ProfilesSection } from "../targets/profiles-section";
import { TargetsSection } from "../targets/targets-section";
import { trackersSection } from "../trackers/section";
import { trashGuidesSection } from "../trash/section";
import { AddressSection } from "./address";
import { backupsSection } from "./backups/section";
import { ApiKeySection } from "./api-key";
import { contentTypesSection } from "./content-types";
import { EmailSection } from "./email";
import { metadataSection } from "./metadata";
import { nodesSection } from "./nodes";
import { remoteAccessSection } from "./remote-access";
import type { SettingsGroup, SettingsSection } from "./section";
import { SignInSection } from "./sign-in";
import { subtitlesSection } from "./subtitles";
import { updatesSection } from "./updates/section";

const addressSection: SettingsSection = {
  id: "address",
  label: "Address",
  load: async (queryClient) => {
    await freshQuery(queryClient, getGetAddressSuspenseQueryOptions());
  },
  component: AddressSection,
};

const emailSection: SettingsSection = {
  id: "email",
  label: "Email",
  load: async (queryClient) => {
    await freshQuery(queryClient, getGetMailSettingsSuspenseQueryOptions());
  },
  component: EmailSection,
};

const signInSection: SettingsSection = {
  id: "sign-in",
  label: "Sign-in",
  load: async (queryClient) => {
    await freshQuery(queryClient, getGetIdentitySettingsSuspenseQueryOptions());
  },
  component: SignInSection,
};

const apiKeySection: SettingsSection = {
  id: "api-key",
  label: "API key",
  load: async (queryClient) => {
    await freshQuery(queryClient, getGetAPIKeySuspenseQueryOptions());
  },
  component: ApiKeySection,
};

const targetsSection: SettingsSection = {
  id: "targets",
  label: "Targets",
  load: async (queryClient) => {
    await Promise.all([
      ensureQuery(queryClient, getListTargetsSuspenseQueryOptions()),
      ensureQuery(queryClient, getListQualitiesSuspenseQueryOptions()),
    ]);
  },
  component: TargetsSection,
  wide: true,
};

const profilesSection: SettingsSection = {
  id: "profiles",
  label: "Profiles",
  load: async (queryClient) => {
    await Promise.all([
      ensureQuery(queryClient, getListProfilesSuspenseQueryOptions()),
      ensureQuery(queryClient, getListTargetsSuspenseQueryOptions()),
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
    ]);
  },
  component: ProfilesSection,
  wide: true,
};

const editionsSection: SettingsSection = {
  id: "editions",
  label: "Editions",
  load: async (queryClient) => {
    await Promise.all([
      ensureQuery(queryClient, getListCutsSuspenseQueryOptions()),
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
    ]);
  },
  component: EditionsSection,
  wide: true,
};

export const settingsGroups: readonly [SettingsGroup, ...SettingsGroup[]] = [
  {
    id: "library",
    label: "Library",
    sections: [
      contentTypesSection,
      libraryRootsSection,
      libraryScanSection,
      importingSection,
      namingSection,
    ],
  },
  {
    id: "metadata-subtitles",
    label: "Metadata and subtitles",
    sections: [metadataSection, subtitlesSection],
  },
  {
    id: "files",
    label: "Targets and Profiles",
    sections: [
      targetsSection,
      profilesSection,
      customFormatsSection,
      editionsSection,
      trashGuidesSection,
    ],
  },
  {
    id: "search-download",
    label: "Search and download",
    sections: [indexersSection, automaticSearchSection, trackersSection, downloadClientsSection],
  },
  {
    id: "access",
    label: "Access",
    sections: [addressSection, remoteAccessSection, signInSection, requestsSection, apiKeySection],
  },
  {
    id: "system",
    label: "System",
    sections: [
      nodesSection,
      backupsSection,
      emailSection,
      mediaServersSection,
      notificationsSection,
      updatesSection,
    ],
  },
];

const settingsSections = settingsGroups.flatMap((group) => group.sections);

export function sectionOf(id: string): SettingsSection {
  const section = settingsSections.find((row) => row.id === id);
  if (section === undefined) {
    // oxlint-disable-next-line typescript/only-throw-error -- the router renders its own notFound() as the not-found page
    throw notFound();
  }
  return section;
}
