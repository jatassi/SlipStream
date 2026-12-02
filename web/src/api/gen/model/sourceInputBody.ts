import type { SourceInputBodySource } from "./sourceInputBodySource.ts";

export interface SourceInputBody {
  /** The CA's ACME directory, for other-ca */
  directory?: string;
  /** The External Account Binding HMAC key, base64url, sent with eabKeyId */
  eabKey?: string;
  /** The External Account Binding key ID, for a CA that needs one */
  eabKeyId?: string;
  source: SourceInputBodySource;
}
