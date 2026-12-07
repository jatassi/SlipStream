export interface IntakeProfile {
  contentType: string;
  id: number;
  name: string;
  /**
   * The Profile its Works want; null while its kind has no default Profile
   * @nullable
   */
  profile: string | null;
  works: number;
}
