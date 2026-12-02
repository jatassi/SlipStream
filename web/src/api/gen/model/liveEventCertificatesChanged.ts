import type { CertificatesChanged } from "./certificatesChanged.ts";
import type { LiveEventCertificatesChangedEvent } from "./liveEventCertificatesChangedEvent.ts";

export interface LiveEventCertificatesChanged {
  event: LiveEventCertificatesChangedEvent;
  data: CertificatesChanged;
}
