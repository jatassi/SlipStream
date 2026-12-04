import type { FileNamesInputBodyVariant } from "./fileNamesInputBodyVariant.ts";

export interface FileNamesInputBody {
  /** @pattern ^[a-z][a-z0-9]{1,15}$ */
  contentType: string;
  /** Whose file names: TRaSH Guides' default or a Media Server's; omitted, the linked Media Servers' kind, Jellyfin's for several kinds, and the default for none */
  variant?: FileNamesInputBodyVariant;
}
