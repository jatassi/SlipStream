import type { FilesConversionFailureCode } from "./filesConversionFailureCode.ts";
import type { FilesConversionFailureKind } from "./filesConversionFailureKind.ts";

export interface FilesConversionFailure {
  /** The fault */
  code: FilesConversionFailureCode;
  conversionId: string;
  kind: FilesConversionFailureKind;
}
