export interface FilesInputBody {
  /** The absolute path of the certificate chain, PEM */
  certFile: string;
  /** The absolute path of its private key, PEM */
  keyFile: string;
}
