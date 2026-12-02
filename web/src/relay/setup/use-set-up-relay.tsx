import { type ReactNode, useState } from "react";

import { RelaySetupDialog } from "./dialog";
import type { SetupMode } from "./mode";

export type SetUpRelay = {
  readonly start: (mode: SetupMode) => void;
  readonly dialog: ReactNode;
};

/**
 * Opens Set up a Relay Node, or Replace the Relay Node, and the dialog that
 * follows it. Each step reads where it stands from SlipStream, so closing
 * the dialog keeps every step done.
 */
export function useSetUpRelay(): SetUpRelay {
  const [mode, setMode] = useState<SetupMode>();
  return {
    start: setMode,
    dialog: mode !== undefined && (
      <RelaySetupDialog
        mode={mode}
        onClose={() => {
          setMode(undefined);
        }}
      />
    ),
  };
}
