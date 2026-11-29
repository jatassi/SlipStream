export interface IdentityGrantedLimit {
  contentType: string;
  /** The Content Type's plural noun, such as Movies */
  noun: string;
  /** False once Members can no longer ask for the Content Type */
  present: boolean;
  /**
   * Requests a week approved automatically; null for No limit
   * @nullable
   */
  weekly: number | null;
}
