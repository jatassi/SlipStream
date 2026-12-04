import type { AddTargetInputBodyApp } from "./addTargetInputBodyApp.ts";

export interface AddTargetInputBody {
  app: AddTargetInputBodyApp;
  /** The Custom Format groups picked, by trash_id */
  groups: string[];
  /** The Target's name; omitted, the name GET /trash-guides/quality-profiles offers */
  name?: string;
  /** The Custom Formats picked one at a time inside them, by trash_id */
  optional: string[];
  /** The Profiles that get the Target at the top, downloaded, by id; each of a Content Type reading the app's data */
  profiles: string[];
  /**
   * The quality profile's trash_id
   * @minLength 1
   */
  qualityProfile: string;
}
