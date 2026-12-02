import type { CertificatesCertificate, CertificatesTerms } from "../../api/gen/model";
import { acceptCertificateTerms } from "../../api/gen/query/certificates/certificates";
import { useAttempt } from "../../targets/attempt";
import { Button } from "../../ui/button";
import { type Clock, useClock } from "../../ui/clock";
import { Details } from "../../ui/details";
import { SignalLine } from "../../ui/signal-line";
import { whenWords } from "../../ui/time-words";
import { useRelayRefresh } from "./refresh";
import { SourceForm, letsEncrypt } from "./source-form";

const caOf = (cert: CertificatesCertificate) =>
  cert.source === "lets-encrypt" ? letsEncrypt : "your CA";

function stageWords(cert: CertificatesCertificate, clock: Clock): string | undefined {
  switch (cert.stage) {
    case "none":
    case "waiting-for-name": {
      return `SlipStream gets the certificate from ${caOf(cert)} once the name's records name only the Relay Node.`;
    }
    case "ordering":
    case "renewing": {
      return `Getting the certificate for ${cert.name} from ${caOf(cert)}…`;
    }
    case "valid": {
      return cert.notAfter === undefined
        ? `The certificate for ${cert.name} is valid.`
        : `The certificate for ${cert.name} is valid until ${whenWords(cert.notAfter, "on", clock)}.`;
    }
    case "pending-terms":
    case "failed":
    case "expired": {
      return undefined;
    }
    default: {
      return cert.stage satisfies never;
    }
  }
}

function Terms({ cert, terms }: { cert: CertificatesCertificate; terms: CertificatesTerms }) {
  const refresh = useRelayRefresh();
  const accept = useAttempt(async () => {
    await acceptCertificateTerms({ directory: terms.directory, url: terms.url });
    await refresh();
  });
  return (
    <div className="flex flex-col items-start gap-2">
      <p className="text-muted">
        {`${caOf(cert)} issues the certificate once you accept its `}
        <a href={terms.url} target="_blank" rel="noreferrer" className="text-text underline">
          terms of service
        </a>
        .
      </p>
      <Button look="primary" busy={accept.busy} onClick={accept.run}>
        Accept and get the certificate
      </Button>
      {accept.failure}
    </div>
  );
}

/**
 * Step 5, for the UI and portal: Let's Encrypt first, with its terms to
 * accept, then the certificate's stage, the failure and when SlipStream
 * tries again. Another CA or certificate files sit under Details.
 */
export function CertificateStep({ cert }: { cert: CertificatesCertificate }) {
  const clock = useClock();
  const words = stageWords(cert, clock);
  const terms = cert.terms;
  return (
    <div className="flex flex-col gap-3">
      {terms !== undefined && !terms.accepted && <Terms cert={cert} terms={terms} />}
      {words !== undefined && <p className="text-muted">{words}</p>}
      {(cert.stage === "failed" || cert.stage === "expired") && (
        <SignalLine tone="fail">
          {cert.cause ?? `The certificate for ${cert.name} expired.`}
          {cert.retryAt !== undefined &&
            ` SlipStream tries again ${whenWords(cert.retryAt, "at", clock)}.`}
        </SignalLine>
      )}
      <Details label="Use another CA or your own certificate" fields>
        <SourceForm cert={cert} />
      </Details>
    </div>
  );
}
