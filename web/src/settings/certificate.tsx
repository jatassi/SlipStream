import type { QueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";

import type {
  CertificatesCertificate as Certificate,
  CertificatesCertificateSource as Source,
} from "../api/gen/model";
import {
  getGetCertificateSettingsSuspenseQueryOptions,
  getGetCertificateSuspenseQueryOptions,
  patchCertificateSettings,
  useGetCertificateSettingsSuspense,
  useGetCertificateSuspense,
} from "../api/gen/query/certificates/certificates";
import { freshQuery } from "../api/query-client";
import { SourceForm, letsEncrypt } from "../relay/setup/source-form";
import { type Clock, useClock } from "../ui/clock";
import { Details } from "../ui/details";
import { SettingField, SettingGroup } from "../ui/setting-field";
import { whenWords } from "../ui/time-words";

const leads: { readonly [S in Source]: string } = {
  "lets-encrypt": `The certificate comes from ${letsEncrypt}, and SlipStream renews it automatically.`,
  "other-ca":
    "The certificate comes from your CA's ACME directory, and SlipStream renews it automatically.",
  files:
    "The certificate comes from your own files on the Controller. The tool that made them, such as certbot, keeps them current.",
};

type Read = { readonly name: string; readonly c: Certificate; readonly clock: Clock };

const at = (instant: string | undefined, form: "at" | "until", clock: Clock) =>
  instant === undefined ? "" : ` ${whenWords(instant, form, clock)}`;

const retryWords = ({ c, clock }: Read) =>
  c.retryAt === undefined ? "" : ` SlipStream tries again${at(c.retryAt, "at", clock)}.`;

const stages: { readonly [S in Certificate["stage"]]: (read: Read) => string } = {
  none: ({ name }) => `There's no certificate for ${name} yet.`,
  "pending-terms": ({ name }) =>
    `SlipStream gets a certificate for ${name} once you accept the CA's terms in Remote access.`,
  "waiting-for-name": ({ name }) =>
    `SlipStream gets a certificate for ${name} once its DNS records point to the Relay Node.`,
  ordering: ({ name }) => `Getting a certificate for ${name}…`,
  renewing: ({ name }) => `Renewing the certificate for ${name}…`,
  valid: ({ name, c, clock }) =>
    `The certificate for ${name} is valid${at(c.notAfter, "until", clock)}.`,
  failed: (read) => `${read.c.cause ?? ""}${retryWords(read)}`,
  expired: (read) =>
    `The certificate for ${read.name} expired${at(read.c.notAfter, "at", read.clock)}.${retryWords(read)}`,
};

const stageWords = (c: Certificate, clock: Clock): string =>
  c.name === ""
    ? "There's no certificate yet. SlipStream gets one when you set up a Relay Node in Remote access."
    : stages[c.stage]({ name: c.name, c, clock });

export const loadCertificate = (queryClient: QueryClient) =>
  Promise.all([
    freshQuery(queryClient, getGetCertificateSuspenseQueryOptions()),
    freshQuery(queryClient, getGetCertificateSettingsSuspenseQueryOptions()),
  ]);

/**
 * The Certificate heading of Settings › Access › Remote access: the
 * certificate's stage, where it comes from with each source's fields under
 * Details, the renewal cadence and share, and for files how early Health warns.
 */
export function CertificateTray() {
  const certificate = useGetCertificateSuspense().data;
  const { settings } = useGetCertificateSettingsSuspense().data;
  const clock = useClock();
  const router = useRouter();
  const reload = () => router.invalidate();
  return (
    <div className="flex flex-col gap-5">
      <p className="text-muted">{stageWords(certificate, clock)}</p>
      <Details summary={leads[certificate.source]} label="Change where it comes from" fields>
        <SourceForm cert={certificate} />
      </Details>
      <SettingGroup>
        {settings.map((field) => (
          <SettingField
            key={field.key}
            field={field}
            onSave={async (value: unknown) => {
              await patchCertificateSettings({ values: { [field.key]: value } });
              await reload();
            }}
          />
        ))}
      </SettingGroup>
    </div>
  );
}
