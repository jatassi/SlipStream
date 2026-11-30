/**
 * How it was installed; left out before it first connects
 */
export type UpdatesNodeInstall =
  | "dev"
  | "msi"
  | "zip"
  | "app"
  | "deb"
  | "rpm"
  | "appimage"
  | "tarball"
  | "docker";
