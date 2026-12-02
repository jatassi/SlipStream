import { useState } from "react";
import { z } from "zod";

import type { CertificatesCertificate, CertificatesCertificateSource } from "../../api/gen/model";
import {
  setCertificateFiles,
  setCertificateSource,
} from "../../api/gen/query/certificates/certificates";
import { submitErrors, useAppForm } from "../../ui/form";
import { RadioGroup } from "../../ui/radio";
import { useRelayRefresh } from "./refresh";

// oxlint-disable-next-line slipstream/copy-words -- a proper noun, as the Go copy-words rule exempts it
export const letsEncrypt = "Let's Encrypt";

const sources = [
  { value: "lets-encrypt", label: letsEncrypt },
  { value: "other-ca", label: "Another ACME CA" },
  { value: "files", label: "Your own certificate files" },
] as const;

const sourceForm = z.object({
  directory: z.string().trim(),
  eabKeyId: z.string().trim(),
  eabKey: z.string().trim(),
  certFile: z.string().trim(),
  keyFile: z.string().trim(),
});

async function saveSource(
  source: CertificatesCertificateSource,
  value: z.infer<typeof sourceForm>,
) {
  if (source === "files") {
    await setCertificateFiles({ certFile: value.certFile, keyFile: value.keyFile });
    return;
  }
  await setCertificateSource(
    source === "lets-encrypt"
      ? { source }
      : {
          source,
          directory: value.directory,
          ...(value.eabKeyId !== "" && { eabKeyId: value.eabKeyId, eabKey: value.eabKey }),
        },
  );
}

function useSourceForm(cert: CertificatesCertificate, source: CertificatesCertificateSource) {
  const refresh = useRelayRefresh();
  return useAppForm({
    defaultValues: {
      directory: cert.directory ?? "",
      eabKeyId: cert.eabKeyId ?? "",
      eabKey: "",
      certFile: cert.certFile ?? "",
      keyFile: cert.keyFile ?? "",
    },
    validators: { onSubmit: sourceForm },
    onSubmit: async ({ value, formApi }) => {
      try {
        await saveSource(source, sourceForm.parse(value));
        await refresh();
      } catch (error) {
        formApi.setErrorMap({
          onSubmit: submitErrors(error, {
            directory_not_https: "directory",
            eab_incomplete: "eabKeyId",
          }),
        });
      }
    },
  });
}

type Form = ReturnType<typeof useSourceForm>;

function CaFields({ form, keySaved }: { form: Form; keySaved: boolean }) {
  return (
    <>
      <form.AppField name="directory">
        {(field) => (
          <field.TextField
            label="ACME directory"
            type="url"
            spellCheck={false}
            description="The https:// address your CA gives for ACME."
          />
        )}
      </form.AppField>
      <form.AppField name="eabKeyId">
        {(field) => (
          <field.TextField
            label="External Account Binding key ID"
            spellCheck={false}
            description="Only for a CA that requires one."
          />
        )}
      </form.AppField>
      <form.AppField name="eabKey">
        {(field) => <field.SecretField label="External Account Binding key" saved={keySaved} />}
      </form.AppField>
    </>
  );
}

function FileFields({ form }: { form: Form }) {
  return (
    <>
      <form.AppField name="certFile">
        {(field) => (
          <field.TextField
            label="Certificate file"
            spellCheck={false}
            description="The absolute path of the certificate chain on the Controller, in PEM."
          />
        )}
      </form.AppField>
      <form.AppField name="keyFile">
        {(field) => (
          <field.TextField
            label="Key file"
            spellCheck={false}
            description="The absolute path of its private key, in PEM."
          />
        )}
      </form.AppField>
    </>
  );
}

/** Another ACME CA or certificate files in place of Let's Encrypt, checked as they are saved. */
export function SourceForm({ cert }: { cert: CertificatesCertificate }) {
  const [source, setSource] = useState(cert.source);
  const form = useSourceForm(cert, source);
  return (
    <form
      noValidate
      className="flex flex-col gap-3 pt-2"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <RadioGroup
        label="Certificate source"
        options={sources}
        value={source}
        onValueChange={setSource}
      />
      <form.AppForm>
        {source === "other-ca" && <CaFields form={form} keySaved={cert.eabKeyId !== undefined} />}
        {source === "files" && <FileFields form={form} />}
        <form.FormAlert />
        <div>
          <form.SubmitButton label="Save" />
        </div>
      </form.AppForm>
    </form>
  );
}
