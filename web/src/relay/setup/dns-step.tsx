import { z } from "zod";

import type {
  ReachabilityNameCheck,
  ReachabilityRelaySeat,
  ReachabilityRelaySetup,
} from "../../api/gen/model";
import { setCertificateName } from "../../api/gen/query/certificates/certificates";
import { type Clock, useClock } from "../../ui/clock";
import { submitErrors, useAppForm } from "../../ui/form";
import { ReadOnlyField } from "../../ui/read-only-field";
import { SignalLine } from "../../ui/signal-line";
import { whenWords } from "../../ui/time-words";
import { useRelayRefresh } from "./refresh";
import { letsEncrypt } from "./source-form";

const nameForm = z.object({ name: z.string().trim().min(1, "Enter a domain name") });

const listed = (values: readonly string[]) =>
  values.length < 2 ? values.join("") : `${values.slice(0, -1).join(", ")} and ${values.at(-1)}`;

const others = (check: ReachabilityNameCheck, type: "a" | "aaaa") =>
  check.seen.filter((seen) => seen.type === type && !seen.relay).map(({ value }) => value);

/** What the Relay Node's lookup found wrong with the name, and how to fix it at the DNS provider. */
export function verdictWords(check: ReachabilityNameCheck, relay: string): string | undefined {
  const { name, want } = check;
  switch (check.verdict) {
    case "only": {
      return undefined;
    }
    case "missing": {
      return `${name} has no A record for ${relay}'s address yet. Set the records above at your DNS provider.`;
    }
    case "mixed": {
      const wrong = others(check, "a");
      return wrong.length === 1
        ? `${name} also has an A record for ${listed(wrong)}, which isn't ${relay}'s address. Remove it.`
        : `${name} also has A records for ${listed(wrong)}, which aren't ${relay}'s address. Remove them.`;
    }
    case "aaaa-elsewhere": {
      const wrong = others(check, "aaaa");
      const one = wrong.length === 1;
      const record = one
        ? `${name} has an AAAA record for ${listed(wrong)}, which isn't ${relay}'s address.`
        : `${name} has AAAA records for ${listed(wrong)}, which aren't ${relay}'s address.`;
      if (want.aaaa === "") {
        return `${record} Remove ${one ? "it" : "them"}.`;
      }
      return one
        ? `${record} Change it to ${want.aaaa}.`
        : `${record} Remove them and set the AAAA record above.`;
    }
    case "cloudflare": {
      return `${name} goes through Cloudflare's proxy. Set the record to DNS only in Cloudflare.`;
    }
    case "caa": {
      const caa = check.seen.filter(({ type }) => type === "caa").map(({ value }) => value);
      return `The CAA record ${listed(caa)} for ${name} leaves out ${letsEncrypt}. Add issue "letsencrypt.org" to it.`;
    }
    default: {
      return check.verdict satisfies never;
    }
  }
}

/** While an old address can still be cached: "Some networks may still use 203.0.113.4 until 3:40 PM, …". */
export function ttlWords(check: ReachabilityNameCheck, clock: Clock): string | undefined {
  const old = check.seen.filter(({ type, relay }) => type !== "caa" && !relay);
  if (check.until === undefined || old.length === 0) {
    return undefined;
  }
  const until = whenWords(check.until, "until", clock);
  return old.length === 1
    ? `Some networks may still use ${old[0]?.value ?? ""} ${until}, when its TTL runs out.`
    : `Some networks may still use ${listed(old.map(({ value }) => value))} ${until}, when their TTLs run out.`;
}

function NameForm({ name }: { name: string }) {
  const refresh = useRelayRefresh();
  const form = useAppForm({
    defaultValues: { name },
    validators: { onSubmit: nameForm },
    onSubmit: async ({ value, formApi }) => {
      try {
        await setCertificateName(nameForm.parse(value));
        await refresh();
      } catch (error) {
        formApi.setErrorMap({ onSubmit: submitErrors(error, { certificate_name: "name" }) });
      }
    },
  });
  return (
    <form
      noValidate
      className="flex flex-col gap-3"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.AppForm>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label="Name"
              autoComplete="off"
              spellCheck={false}
              description="A domain name you control, such as slipstream.example.com."
            />
          )}
        </form.AppField>
        <form.FormAlert />
        <div>
          <form.SubmitButton label="Save" />
        </div>
      </form.AppForm>
    </form>
  );
}

function Records({ check, seat }: { check: ReachabilityNameCheck; seat: ReachabilityRelaySeat }) {
  const clock = useClock();
  const relay = seat.name;
  const verdict = check.problem === undefined ? verdictWords(check, relay) : undefined;
  const ttl = ttlWords(check, clock);
  const found = check.seen.filter(({ type }) => type !== "caa");
  return (
    <div className="flex flex-col gap-3">
      <ReadOnlyField label={`A record for ${check.name}`} value={seat.public4} />
      {seat.global6 === "" ? (
        <p className="text-muted">Add no AAAA record. {relay} has no IPv6 address.</p>
      ) : (
        <ReadOnlyField label={`AAAA record for ${check.name}`} value={seat.global6} />
      )}
      {check.problem !== undefined && <SignalLine tone="warn">{check.problem}</SignalLine>}
      {verdict !== undefined && <SignalLine tone="fail">{verdict}</SignalLine>}
      {check.verdict === "only" && (
        <SignalLine tone="ok">{`${check.name} names only ${relay}.`}</SignalLine>
      )}
      {found.length > 0 && (
        <p className="text-muted">
          {`${relay} looked up ${check.name} and found ${listed(found.map(({ value }) => value))}.`}
        </p>
      )}
      {ttl !== undefined && <p className="text-muted">{ttl}</p>}
    </div>
  );
}

/**
 * Step 4, for the UI and portal: the name, the records to set at the DNS
 * provider, and what the Relay Node's lookup finds, read again every
 * `recheckMs` while the dialog is open.
 */
export function DnsStep({ setup, name }: { setup: ReachabilityRelaySetup; name: string }) {
  return (
    <div className="flex flex-col gap-4">
      <NameForm name={name} />
      {setup.dns !== null && setup.holder !== null && (
        <Records check={setup.dns} seat={setup.holder} />
      )}
    </div>
  );
}
