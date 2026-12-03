import type { OfferMediaServer503Code } from "./offerMediaServer503Code.ts";
import type { Problem } from "./problem.ts";

export type OfferMediaServer503 = Problem & {
  code?: OfferMediaServer503Code;
  until?: string;
};
