import type { IdentityNoun } from "./identityNoun.ts";

export interface IdentityLibraryCount {
  contentType: string;
  noun: IdentityNoun;
  /** @minimum 0 */
  works: number;
}
