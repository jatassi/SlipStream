import type { ImportsImportMadeAction } from "./importsImportMadeAction.ts";

export interface ImportsImportMade {
  /** make: it made a Target's file from another's; adjust: it adjusted a downloaded file */
  action: ImportsImportMadeAction;
  conversionId: string;
  /** The name of the file the Conversion made it from */
  sourceFile: string;
}
