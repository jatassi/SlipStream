export interface TermsInputBody {
  /** The ACME directory whose terms these are */
  directory: string;
  /** The terms' URL as the directory lists it */
  url: string;
}
