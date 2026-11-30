import { Cancel01Icon } from "@hugeicons/core-free-icons";
import { useId, useState } from "react";

import type { SettingListField, SettingListFieldItem } from "../api/gen/model";
import { type Noun, countWords } from "../format";
import { Chip } from "./chip";
import { Icon } from "./icon";
import {
  type ControlProps,
  type Kind,
  SaveButton,
  defaultHint,
  labelLook,
  onSubmit,
} from "./setting-kind";

type Written = { entry: string } | { refused: string };

const highestPort = 65_535;

const dnsName =
  /^(?=.{1,253}\.?$)(?:[\da-z](?:[\da-z-]{0,61}[\da-z])?\.)*[\da-z](?:[\da-z-]{0,61}[\da-z])?\.?$/u;

/** A host is a DNS name, an IPv4 address or an IPv6 address in brackets. */
function isHost(host: string): boolean {
  if (host.startsWith("[") && host.endsWith("]")) {
    return /^[\d.:a-f]+$/u.test(host.slice(1, -1)) && host.includes(":");
  }
  return dnsName.test(host);
}

/** Writes a server as its host in lowercase, an IPv6 address in brackets, and its port. */
function writeHostPort(typed: string): Written {
  const text = typed.trim().toLowerCase();
  if (text === "") {
    return { refused: "A server can't be blank." };
  }
  const bareIPv6 = /^[\d.:a-f]+$/u.test(text) && text.split(":").length > 2;
  if (bareIPv6 || (!text.includes(":") && isHost(text))) {
    const host = bareIPv6 ? `[${text}]` : text;
    return { refused: `Add a port, such as ${host}:3478.` };
  }
  const at = text.lastIndexOf(":");
  const host = text.slice(0, at);
  const port = text.slice(at + 1);
  if (!isHost(host) || !/^\d{1,5}$/u.test(port)) {
    return {
      refused: `"${typed.trim()}" isn't a server's name or IP address and port, such as stun.example.org:3478.`,
    };
  }
  if (Number(port) < 1 || Number(port) > highestPort) {
    return { refused: "Use a port between 1 and 65535." };
  }
  return { entry: `${host}:${String(Number(port))}` };
}

const items: {
  readonly [I in SettingListFieldItem]: {
    noun: Noun;
    adding: string;
    write: (typed: string) => Written;
  };
} = {
  extension: {
    noun: { one: "extension", many: "extensions" },
    adding: "Add an extension",
    write: (typed) => {
      const entry = typed.trim().replace(/^\./u, "").toLowerCase();
      if (entry === "") {
        return { refused: "An extension can't be blank." };
      }
      return /^[\da-z]+$/u.test(entry)
        ? { entry }
        : {
            refused: `"${typed.trim()}" isn't an extension. Use letters and digits only, such as mkv.`,
          };
    },
  },
  "host-port": {
    noun: { one: "server", many: "servers" },
    adding: "Add a server",
    write: writeHostPort,
  },
};

const separators = /[\s,]+/u;

const fewest = (field: SettingListField) =>
  `Keep at least ${countWords(field.min, items[field.item].noun)} in the list.`;

function useEntries(
  field: SettingListField,
  submit: ControlProps<"list">["submit"],
  onEdit: () => void,
) {
  const item = items[field.item];
  const [entries, setEntries] = useState(field.value);
  const [typed, setTyped] = useState("");
  const add = (text: string): string[] | undefined => {
    const next = [...entries];
    for (const piece of text.split(separators).filter((part) => part !== "")) {
      const written = item.write(piece);
      if ("refused" in written) {
        submit(written);
        return undefined;
      }
      if (next.includes(written.entry)) {
        submit({ refused: `${written.entry} is already in the list.` });
        return undefined;
      }
      next.push(written.entry);
    }
    setEntries(next);
    setTyped("");
    return next;
  };
  const changed =
    typed.trim() !== "" ||
    entries.length !== field.value.length ||
    entries.some((entry, index) => entry !== field.value[index]);
  const type = (next: string) => {
    onEdit();
    if (!separators.test(next) || add(next) === undefined) {
      setTyped(next);
    }
  };
  const remove = (entry: string) => {
    setEntries(entries.filter((kept) => kept !== entry));
    onEdit();
  };
  const removeLast = () => {
    const last = entries.at(-1);
    if (last !== undefined) {
      remove(last);
    }
  };
  return { item, entries, typed, add, type, remove, removeLast, changed };
}

function Entry({
  entry,
  disabled,
  onRemove,
}: {
  entry: string;
  disabled: boolean;
  onRemove: () => void;
}) {
  return (
    <li className="contents">
      <Chip>
        {entry}
        <button
          type="button"
          aria-label={`Remove ${entry}`}
          disabled={disabled}
          onClick={onRemove}
          className="-mr-1 inline-flex size-4 items-center justify-center rounded-pill text-muted transition-colors duration-(--t-state) ease-kit hover:text-text disabled:opacity-40 in-data-[density=touch]:size-6"
        >
          <Icon icon={Cancel01Icon} className="size-3" />
        </button>
      </Chip>
    </li>
  );
}

function Entries({
  label,
  entries,
  disabled,
  onRemove,
}: {
  label: string;
  entries: readonly string[];
  disabled: boolean;
  onRemove: (entry: string) => void;
}) {
  return entries.length === 0 ? null : (
    <ul aria-label={label} className="contents">
      {entries.map((entry) => (
        <Entry
          key={entry}
          entry={entry}
          disabled={disabled}
          onRemove={() => {
            onRemove(entry);
          }}
        />
      ))}
    </ul>
  );
}

function EntryInput({
  id,
  invalid,
  disabled,
  placeholder,
  typed,
  onType,
  onAdd,
  onRemoveLast,
}: {
  id: string;
  invalid: boolean;
  disabled: boolean;
  placeholder: string;
  typed: string;
  onType: (next: string) => void;
  onAdd: () => void;
  onRemoveLast: () => void;
}) {
  return (
    <input
      id={id}
      aria-invalid={invalid || undefined}
      disabled={disabled}
      autoComplete="off"
      spellCheck={false}
      placeholder={placeholder}
      value={typed}
      onChange={(event) => {
        onType(event.target.value);
      }}
      onKeyDown={(event) => {
        if (event.key === "Enter" && typed.trim() !== "") {
          event.preventDefault();
          onAdd();
        } else if (event.key === "Backspace" && typed === "") {
          onRemoveLast();
        }
      }}
      className="h-7 min-w-32 flex-1 bg-transparent px-1.5 text-body text-text outline-none placeholder:text-muted focus-visible:shadow-none disabled:opacity-40"
    />
  );
}

/** Entries as chips in one well, with a text input after them that adds an entry on Enter, a comma or a space. */
function ListControl({ field, busy, invalid, disabled, submit, onEdit }: ControlProps<"list">) {
  const id = useId();
  const { item, entries, typed, add, type, remove, removeLast, changed } = useEntries(
    field,
    submit,
    onEdit,
  );
  return (
    <form
      onSubmit={onSubmit(() => {
        const next = add(typed);
        if (next !== undefined) {
          submit(next.length < field.min ? { refused: fewest(field) } : { value: next });
        }
      })}
      className="flex flex-col items-start gap-1.5"
    >
      <div className="flex flex-col gap-1.5 self-stretch">
        <label htmlFor={id} className={labelLook}>
          {field.label}
        </label>
        <div className="flex min-h-8 flex-wrap items-center gap-1.5 rounded-field bg-well px-1.5 py-1 ring-1 ring-line ring-inset has-focus-visible:shadow-[0_0_0_6px_var(--focus-ring)] has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-white">
          <Entries label={field.label} entries={entries} disabled={disabled} onRemove={remove} />
          <EntryInput
            id={id}
            invalid={invalid}
            disabled={disabled}
            placeholder={item.adding}
            typed={typed}
            onType={type}
            onAdd={() => {
              add(typed);
            }}
            onRemoveLast={removeLast}
          />
        </div>
      </div>
      <SaveButton shown={changed} busy={busy} />
    </form>
  );
}

export const listKind: Kind<"list"> = {
  words: (field) => field.value.join(", "),
  hints: (field) => [
    [
      defaultHint(field, field.default.join(", ")),
      ...(field.min === 0 ? [] : [`At least ${countWords(field.min, items[field.item].noun)}.`]),
    ].join(" "),
  ],
  Control: ListControl,
};
