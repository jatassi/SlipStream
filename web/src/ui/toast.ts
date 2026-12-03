import { type ToastSpec, toast as kitToast } from "@jatassi/kit";

export type ToastKind = "done" | "info" | "fail";

export type ToastOptions = {
  action?: { label: string; onClick: () => void };
  kind?: ToastKind;
  /** Calling toast again with the same id updates that toast in place. */
  id?: string;
};

const words: Record<ToastKind, (message: string) => ToastSpec> = {
  done: (message) => ({ title: message, status: "ok" }),
  info: (message) => ({ title: message, status: "info" }),
  fail: (message) => ({ title: "Failed", description: message, status: "bad" }),
};

/** Shows a toast and returns its id, which dismissToast closes. A failed one leads with Failed. */
export function toast(message: string, { action, kind = "done", id }: ToastOptions = {}): string {
  return kitToast({
    ...words[kind](message),
    ...(id !== undefined && { id }),
    duration: action ? Infinity : 2800,
    ...(action && { action: { label: action.label, onAction: action.onClick } }),
  });
}

export const dismissToast = (id: string): void => {
  kitToast.dismiss(id);
};
