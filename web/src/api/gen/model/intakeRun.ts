import type { EngineProgress } from "./engineProgress.ts";
import type { IntakeCount } from "./intakeCount.ts";
import type { IntakeFolder } from "./intakeFolder.ts";
import type { IntakeKindProgress } from "./intakeKindProgress.ts";
import type { IntakePerson } from "./intakePerson.ts";
import type { IntakePlex } from "./intakePlex.ts";
import type { IntakeProfile } from "./intakeProfile.ts";
import type { IntakeRefusal } from "./intakeRefusal.ts";
import type { IntakeRootMatching } from "./intakeRootMatching.ts";
import type { IntakeRunSource } from "./intakeRunSource.ts";
import type { IntakeRunState } from "./intakeRunState.ts";

export interface IntakeRun {
  counts: IntakeCount[];
  /** SlipStream v1's library folders; empty until ready */
  folders: IntakeFolder[];
  id: string;
  /** Rows brought in so far per kind, once bringing in started */
  kinds: IntakeKindProgress[];
  node: string;
  /** The metadata source that didn't answer the last read while fetching, such as TMDB; SlipStream retries automatically */
  notResponding?: string;
  path: string;
  /** SlipStream v1's users; empty until ready */
  people: IntakePerson[];
  /** SlipStream v1's Plex server, which Connect Plex chooses */
  plex?: IntakePlex;
  /** SlipStream v1's quality profiles; empty until ready */
  profiles: IntakeProfile[];
  /** Records read so far; only while fetching */
  progress?: EngineProgress;
  /** Why the file isn't read; only while refused */
  refusal?: IntakeRefusal;
  /** How matching files goes on each library root, once brought in */
  roots: IntakeRootMatching[];
  /** People brought in whose Reset link email went out */
  sent: number;
  /** When the snapshot was taken; absent while reading */
  snapshotAt?: string;
  source: IntakeRunSource;
  state: IntakeRunState;
  /** People brought in a Reset link reaches who weren't sent one */
  unsent: number;
}
