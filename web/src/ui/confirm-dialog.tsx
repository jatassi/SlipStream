import { Field, Input } from "@jatassi/kit";
import { type ReactNode, useState } from "react";

import { Button } from "./button";
import { dataFont } from "./data";
import { Dialog, type DialogProps } from "./dialog";
import { useShell } from "./shell-context";
import { SignalLine } from "./signal-line";

export type ConfirmDialogProps = {
  title: string;
  confirmLabel: string;
  /** The button that closes it unchanged; its own words where Cancel would name the confirm. */
  dismissLabel?: string;
  look?: "primary" | "fail";
  size?: DialogProps["size"];
  confirmDisabled?: boolean;
  /** A field the person types `value` into before confirm enables, for a step that costs data. */
  typed?: { label: string; value: string };
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Receives what the person typed in `typed`'s field, or "" without one. */
  onConfirm: (typed: string) => Promise<unknown> | undefined;
  children?: ReactNode;
};

function useConfirm({
  onConfirm,
  onOpenChange,
}: Pick<ConfirmDialogProps, "onConfirm" | "onOpenChange">) {
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string>();
  const [entry, setEntry] = useState("");
  const confirm = async () => {
    setBusy(true);
    setFailure(undefined);
    try {
      await onConfirm(entry);
      setEntry("");
      onOpenChange(false);
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  };
  const close = (open: boolean) => {
    setFailure(undefined);
    setEntry("");
    onOpenChange(open);
  };
  return { busy, failure, entry, setEntry, confirm, close };
}

function TypedField({
  label,
  entry,
  onEntry,
}: {
  label: string;
  entry: string;
  onEntry: (entry: string) => void;
}) {
  return (
    <Field label={label}>
      <Input
        value={entry}
        onValueChange={onEntry}
        autoComplete="off"
        spellCheck={false}
        className={dataFont}
      />
    </Field>
  );
}

/** A yes-or-no question on SlipStream's Dialog wrapper, a bottom sheet on phone. It closes once onConfirm settles. */
export function ConfirmDialog({
  title,
  confirmLabel,
  dismissLabel = "Cancel",
  look = "primary",
  size,
  confirmDisabled = false,
  typed,
  open,
  children,
  ...handlers
}: ConfirmDialogProps) {
  const { busy, failure, entry, setEntry, confirm, close } = useConfirm(handlers);
  const stacked = useShell() === "phone";
  return (
    <Dialog title={title} {...(size && { size })} open={open} onOpenChange={close}>
      <div className="flex flex-col gap-4 text-muted">
        {children}
        {typed && <TypedField label={typed.label} entry={entry} onEntry={setEntry} />}
        {failure === undefined ? null : (
          <SignalLine tone="fail" announce>
            {failure}
          </SignalLine>
        )}
      </div>
      <div className={`mt-6 flex gap-2 ${stacked ? "flex-col-reverse" : "justify-end"}`}>
        <Button
          disabled={busy}
          onClick={() => {
            close(false);
          }}
        >
          {dismissLabel}
        </Button>
        <Button
          look={look === "fail" ? "on-fail" : look}
          busy={busy}
          disabled={confirmDisabled || (typed !== undefined && entry !== typed.value)}
          onClick={() => void confirm()}
        >
          {confirmLabel}
        </Button>
      </div>
    </Dialog>
  );
}
