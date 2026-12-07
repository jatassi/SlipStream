export interface IntakePerson {
  admin: boolean;
  disabled: boolean;
  /** Empty for none */
  email: string;
  id: number;
  username: string;
  /** This is the Admin who chose the file */
  you: boolean;
}
