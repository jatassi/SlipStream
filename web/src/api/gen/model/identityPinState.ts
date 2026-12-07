import type { IdentityPinStateState } from "./identityPinStateState.ts";

export interface IdentityPinState {
  /** unset: no PIN yet, until a Reset link sets one */
  state: IdentityPinStateState;
  /** When the wait ends, while it waits */
  until?: string;
}
