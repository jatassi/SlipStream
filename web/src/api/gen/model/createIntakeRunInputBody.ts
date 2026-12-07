import type { CreateIntakeRunInputBodySource } from "./createIntakeRunInputBodySource.ts";

export interface CreateIntakeRunInputBody {
  node: string;
  /**
   * The database file's absolute path in the Node's path style
   * @minLength 1
   * @maxLength 4096
   */
  path: string;
  source: CreateIntakeRunInputBodySource;
}
