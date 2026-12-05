import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import type { TestOutcome } from "../settings/test-line";
import { useAppForm } from "../ui/form";
import { toast } from "../ui/toast";
import { answerOf, underDetails } from "./connection-form";
import type { ConnectionScope, Opened, SavedConnection } from "./connection-scope";

/**
 * The connection sheet's form. Test sends a real message as a send would, a
 * saved connection's with its saved secrets under any edits. A failed Test or
 * Save shows its sentence and marks the field it names, opening Details when
 * that field sits there.
 */
export function useConnectionSheet<S extends SavedConnection>(
  scope: ConnectionScope<S>,
  opened: Opened<S>,
  onDone: () => void,
) {
  const queryClient = useQueryClient();
  const [outcome, setOutcome] = useState<TestOutcome>();
  const [testing, setTesting] = useState(false);
  const [detailsOpen, setDetailsOpen] = useState(false);
  const { provider } = opened;
  const form = useAppForm({
    defaultValues: scope.start(opened),
    onSubmit: async ({ value }) => {
      setOutcome(undefined);
      try {
        const got = await scope.save(opened, value);
        if (got !== null) {
          scope.adopt(queryClient, got);
          toast(opened.kind === "add" ? `Added ${got.name}` : `Saved ${got.name}`);
        }
      } catch (error) {
        refused(error);
        return;
      }
      onDone();
    },
  });
  function refused(error: unknown) {
    const answer = answerOf(error, provider);
    setOutcome(answer.outcome);
    form.setErrorMap({ onSubmit: answer.errors });
    if (answer.field !== undefined && underDetails(provider, answer.field)) {
      setDetailsOpen(true);
    }
  }
  const test = async () => {
    setTesting(true);
    setOutcome(undefined);
    form.setErrorMap({ onSubmit: { fields: {} } });
    try {
      const answer = await scope.test(opened, form.state.values);
      setOutcome({ passed: true, sentence: scope.passed(answer) });
    } catch (error) {
      refused(error);
    } finally {
      setTesting(false);
    }
  };
  return { form, provider, outcome, testing, test, detailsOpen, setDetailsOpen };
}

export type ConnectionSheetState = ReturnType<typeof useConnectionSheet>;
export type ConnectionForm = ConnectionSheetState["form"];
