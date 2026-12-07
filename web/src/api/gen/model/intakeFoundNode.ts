export interface IntakeFoundNode {
  /** The account SlipStream runs as on the Node, whose default place was searched */
  account: string;
  name: string;
  node: string;
  /** SlipStream v1 databases at v1's default place, in the Node's path style */
  paths: string[];
}
