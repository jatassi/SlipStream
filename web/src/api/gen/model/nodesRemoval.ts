export interface NodesRemoval {
  /** The address the app is served at through this Node */
  address?: string;
  /** The names of the Workers still to connect to the new Controller through this Node */
  redirects: string[];
}
