import type { ConversionsDid } from "./conversionsDid.ts";

export interface FilesAdjusted {
  did: ConversionsDid;
  /** The Target's choices changed since */
  older: boolean;
  /**
   * The version of the choices that adjusted it
   * @minimum 1
   */
  version: number;
}
