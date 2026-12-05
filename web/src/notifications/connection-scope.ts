import type { QueryClient } from "@tanstack/react-query";

import type {
  NotificationsEvent as Event,
  NotificationsMemberSwitch as MemberSwitch,
  NotificationsMyConnection as MyConnection,
  NotificationsProvider as Provider,
  NotificationsTestPassed as TestAnswer,
} from "../api/gen/model";
import type { ConnectionValues } from "./connection-form";
import type { NodeChoice } from "./provider-field";

/** What the shared dialog and list read of a saved connection, an Admin's or a Member's. */
export type SavedConnection = Pick<
  MyConnection,
  "id" | "name" | "provider" | "on" | "events" | "values" | "sealed" | "shown" | "status"
>;

/** What the fields step opened on: a provider to add, or a saved connection. */
export type Opened<S extends SavedConnection> =
  | { readonly kind: "add"; readonly provider: Provider }
  | { readonly kind: "edit"; readonly saved: S; readonly provider: Provider };

/**
 * Whose connections the dialog and list work on: the ops they call, what a
 * connection may send, which fields it shows and the words that differ.
 */
export type ConnectionScope<S extends SavedConnection> = {
  readonly providers: readonly Provider[];
  readonly kinds:
    | { readonly kind: "groups"; readonly events: readonly Event[] }
    | { readonly kind: "switches"; readonly switches: readonly MemberSwitch[] };
  readonly fields: {
    readonly nameNote: boolean;
    readonly warnings: boolean;
    readonly posters: boolean;
  };
  /** Where a Custom Script may run; empty where none is offered. */
  readonly nodes: readonly NodeChoice[];
  readonly start: (opened: Opened<S>) => ConnectionValues;
  /** Resolves null when an edit changed nothing. */
  readonly save: (opened: Opened<S>, values: ConnectionValues) => Promise<S | null>;
  readonly test: (opened: Opened<S>, values: ConnectionValues) => Promise<TestAnswer>;
  readonly passed: (answer: TestAnswer) => string;
  readonly label: (provider: Provider, name: string) => string;
  readonly deleteWords: { readonly confirm: string; readonly dismiss: string };
  readonly remove: (queryClient: QueryClient, id: string) => Promise<void>;
  readonly adopt: (queryClient: QueryClient, saved: S) => void;
};
