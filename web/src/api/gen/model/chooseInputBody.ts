import type { TrashChoice } from "./trashChoice.ts";

export interface ChooseInputBody {
  /** @minItems 1 */
  choices: TrashChoice[];
}
