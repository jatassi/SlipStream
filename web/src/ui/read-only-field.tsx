import { Field, Input } from "@jatassi/kit";
import { Copy01Icon, Tick02Icon } from "@hugeicons/core-free-icons";
import { useRef, useState } from "react";

import { Button } from "./button";
import { dataFont } from "./data";

const copiedFor = 2000;

// The Clipboard API exists only in a secure context, and a Node is often
// opened over plain HTTP on the LAN, where a selected field still copies.
async function copy(input: HTMLInputElement) {
  if (isSecureContext) {
    await navigator.clipboard.writeText(input.value);
    return;
  }
  input.select();
  // oxlint-disable-next-line typescript/no-deprecated -- the one way to copy outside a secure context
  document.execCommand("copy");
}

function useCopied(): [copied: boolean, mark: () => void] {
  const [copied, setCopied] = useState(false);
  return [
    copied,
    () => {
      setCopied(true);
      setTimeout(() => {
        setCopied(false);
      }, copiedFor);
    },
  ];
}

export function ReadOnlyField({
  label,
  value,
  description,
}: {
  label: string;
  value: string;
  description?: string;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [copied, markCopied] = useCopied();
  return (
    <Field label={label} help={description}>
      <div className="flex items-center gap-2">
        <Input
          ref={input}
          readOnly
          value={value}
          onFocus={(event) => {
            event.currentTarget.select();
          }}
          className={`min-w-0 flex-1 ${dataFont}`}
        />
        <Button
          aria-label={copied ? `Copied ${label}` : `Copy ${label}`}
          icon={copied ? Tick02Icon : Copy01Icon}
          onClick={() => {
            if (input.current) {
              void copy(input.current).then(markCopied);
            }
          }}
        >
          {copied ? "Copied" : "Copy"}
        </Button>
      </div>
    </Field>
  );
}
