/**
 * The lane it was queued in; null for a Manual search's run
 * @nullable
 */
export type GrabsSearchLane = "now" | "request" | "bulk" | "backlog" | null;
