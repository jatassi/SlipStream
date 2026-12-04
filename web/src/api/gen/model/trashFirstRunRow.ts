export interface TrashFirstRunRow {
  /** @pattern ^[a-z][a-z0-9]{1,15}$ */
  contentType: string;
  /** The Target's name; omitted, the one its quality profile offers */
  name?: string;
  /** The quality profile's trash_id; empty keeps SlipStream's starter Target */
  qualityProfile: string;
}
