export interface HomeRelayOutage {
  name: string;
  nodeId: string;
  /** The names of the routes through it, which don't work while it is offline */
  routes: string[];
}
