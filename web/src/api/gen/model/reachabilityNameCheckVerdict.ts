export type ReachabilityNameCheckVerdict =
  | "only"
  | "missing"
  | "mixed"
  | "aaaa-elsewhere"
  | "cloudflare"
  | "caa";
