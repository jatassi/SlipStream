export interface IntakePersonChoice {
  /**
   * Empty for none
   * @maxLength 320
   */
  email?: string;
  id: number;
  /** This admin row is you */
  you?: boolean;
}
