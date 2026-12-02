import type { QueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";
import { z } from "zod";

import { sentenceOf } from "../api/errors";
import type {
  CertificatesCertificate as Certificate,
  CertificatesCertificateSource as Source,
} from "../api/gen/model";
import {
  getGetCertificateSettingsSuspenseQueryOptions,
  getGetCertificateSuspenseQueryOptions,
  patchCertificateSettings,
  setCertificateFiles,
  setCertificateSource,
  useGetCertificateSettingsSuspense,
  useGetCertificateSuspense,
} from "../api/gen/query/certificates/certificates";
import { freshQuery } from "../api/query-client";
import { type Clock, useClock } from "../ui/clock";
import { Details } from "../ui/details";
// oxlint-disable-next-line import/max-dependencies -- the tray reads the certificate and its settings and saves its source, files and settings
import { SubmitButton, submitErrors, useAppForm } from "../ui/form";
import { type RadioOption, RadioGroup } from "../ui/radio";
import { SettingField, SettingGroup } from "../ui/setting-field";
import { whenWords } from "../ui/time-words";
import { toast } from "../ui/toast";

const sources: readonly RadioOption<Source>[] = [
  {
    value: "lets-encrypt",
    // oxlint-disable-next-line slipstream/copy-words -- Let's Encrypt is the CA's name
    label: "Let's Encrypt",
    description:
      // oxlint-disable-next-line slipstream/copy-words -- Let's Encrypt is the CA's name
      "SlipStream gets a free certificate from Let's Encrypt and renews it automatically.",
  },
  {
    value: "other-ca",
    label: "Another ACME CA",
    description:
      "SlipStream gets the certificate from your CA's ACME directory and renews it automatically.",
  },
  {
    value: "files",
    label: "My own certificate files",
    description:
      "SlipStream reads the certificate and its key from files on the Controller. The tool that made them, such as certbot, keeps them current.",
  },
];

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
    ? "There's no certificate yet. Setting up a Relay Node in Remote access gets one."
    : stages[c.stage]({ name: c.name, c, clock });

const caForm = z.object({
  directory: z.string().trim().min(1, "Enter the https address of your CA's ACME directory"),
  eabKeyId: z.string().trim(),
  eabKey: z.string().trim(),
});

const filesForm = z.object({
  certFile: z.string().trim().min(1, "Enter the path of the certificate file"),
  keyFile: z.string().trim().min(1, "Enter the path of the key file"),
});

const eabKeyIdField = {
  label: "External Account Binding key ID",
  autoComplete: "off",
  data: true,
  description: "Only for a CA that asks for one, such as ZeroSSL.",
} as const;

const eabKeyField = {
  label: "External Account Binding key",
  type: "password",
  autoComplete: "off",
  data: true,
  description: "Enter it again whenever you save, along with its key ID.",
} as const;

const caErrors = { directory_not_https: "directory", eab_incomplete: "eabKey" } as const;

function Fields({ onSubmit, children }: { onSubmit: () => void; children: ReactNode }) {
  return (
    <form
      noValidate
      className="mt-2 flex w-full flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit();
      }}
    >
      {children}
    </form>
  );
}

function CaFields({
  certificate,
  onSaved,
}: {
  certificate: Certificate;
  onSaved: () => Promise<void>;
}) {
  const form = useAppForm({
    defaultValues: {
      directory: certificate.directory ?? "",
      eabKeyId: certificate.eabKeyId ?? "",
      eabKey: "",
    },
    validators: { onSubmit: caForm },
    onSubmit: async ({ value, formApi }) => {
      const { directory, eabKeyId, eabKey } = caForm.parse(value);
      await setCertificateSource({ source: "other-ca", directory, eabKeyId, eabKey })
        .then(onSaved)
        .catch((error: unknown) => {
          formApi.setErrorMap({ onSubmit: submitErrors(error, caErrors) });
        });
    },
  });
  return (
    <Fields onSubmit={() => void form.handleSubmit()}>
      <form.AppForm>
        <form.AppField name="directory">
          {(field) => <field.TextField label="ACME directory" type="url" spellCheck={false} data />}
        </form.AppField>
        <form.AppField name="eabKeyId">
          {(field) => <field.TextField {...eabKeyIdField} />}
        </form.AppField>
        <form.AppField name="eabKey">
          {(field) => <field.TextField {...eabKeyField} />}
        </form.AppField>
        <form.FormAlert />
        <SubmitButton label="Use this CA" />
      </form.AppForm>
    </Fields>
  );
}

function FilesFields({
  certificate,
  onSaved,
}: {
  certificate: Certificate;
  onSaved: () => Promise<void>;
}) {
  const form = useAppForm({
    defaultValues: { certFile: certificate.certFile ?? "", keyFile: certificate.keyFile ?? "" },
    validators: { onSubmit: filesForm },
    onSubmit: async ({ value, formApi }) => {
      await setCertificateFiles(filesForm.parse(value))
        .then(onSaved)
        .catch((error: unknown) => {
          formApi.setErrorMap({ onSubmit: submitErrors(error) });
        });
    },
  });
  return (
    <Fields onSubmit={() => void form.handleSubmit()}>
      <form.AppForm>
        <form.AppField name="certFile">
          {(field) => (
            <field.TextField
              label="Certificate file"
              spellCheck={false}
              data
              description="The absolute path of the PEM certificate chain on the Controller."
            />
          )}
        </form.AppField>
        <form.AppField name="keyFile">
          {(field) => (
            <field.TextField
              label="Key file"
              spellCheck={false}
              data
              description="The absolute path of its unencrypted PEM key."
            />
          )}
        </form.AppField>
        <form.FormAlert />
        <SubmitButton label="Use these files" />
      </form.AppForm>
    </Fields>
  );
}

function SourceChoice({
  certificate,
  onSaved,
}: {
  certificate: Certificate;
  onSaved: () => Promise<void>;
}) {
  const [chosen, setChosen] = useState<Source>(certificate.source);
  const choose = (source: Source) => {
    setChosen(source);
    if (source === "lets-encrypt" && certificate.source !== source) {
      void setCertificateSource({ source })
        .then(onSaved)
        .catch((error: unknown) => {
          setChosen(certificate.source);
          toast(sentenceOf(error), { kind: "fail" });
        });
    }
  };
  return (
    <>
      <RadioGroup
        label="Where the certificate comes from"
        options={sources}
        value={chosen}
        onValueChange={choose}
      />
      {chosen !== "lets-encrypt" && (
        <Details fields>
          {chosen === "other-ca" ? (
            <CaFields certificate={certificate} onSaved={onSaved} />
          ) : (
            <FilesFields certificate={certificate} onSaved={onSaved} />
          )}
        </Details>
      )}
    </>
  );
}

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
      <SourceChoice certificate={certificate} onSaved={reload} />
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
