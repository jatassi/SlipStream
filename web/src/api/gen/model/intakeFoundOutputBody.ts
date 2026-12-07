import type { IntakeFoundNode } from "./intakeFoundNode.ts";

export interface IntakeFoundOutputBody {
  /** Each Ready Node that answered */
  nodes: IntakeFoundNode[];
}
