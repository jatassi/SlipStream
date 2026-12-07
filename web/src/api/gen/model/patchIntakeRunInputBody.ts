import type { IntakeFolderChoice } from "./intakeFolderChoice.ts";
import type { IntakeLeaveChoice } from "./intakeLeaveChoice.ts";
import type { IntakePersonChoice } from "./intakePersonChoice.ts";
import type { IntakeProfileChoice } from "./intakeProfileChoice.ts";

export interface PatchIntakeRunInputBody {
  /**
   * @maxItems 10000
   * @nullable
   */
  folders?: IntakeFolderChoice[] | null;
  /**
   * @maxItems 10000
   * @nullable
   */
  leave?: IntakeLeaveChoice[] | null;
  /**
   * @maxItems 10000
   * @nullable
   */
  people?: IntakePersonChoice[] | null;
  /**
   * @maxItems 10000
   * @nullable
   */
  profiles?: IntakeProfileChoice[] | null;
}
