import type { SystemMovingSide } from "./systemMovingSide.ts";
import type { SystemMovingStage } from "./systemMovingStage.ts";

export interface SystemMoving {
  /** The other machine's name; absent on a Serving Worker */
  peer?: string;
  /** sender is the Controller giving the library, receiver the Node taking it, serving a Serving Worker of the Controller giving it */
  side: SystemMovingSide;
  /** Absent on a Serving Worker */
  stage?: SystemMovingStage;
  /** When the pause should end */
  until: string;
}
