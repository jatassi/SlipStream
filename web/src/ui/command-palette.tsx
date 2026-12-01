import { Autocomplete } from "@base-ui/react/autocomplete";
import { Dialog } from "@base-ui/react/dialog";
import { Search01Icon } from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";
import {
  type ReactNode,
  type RefCallback,
  createContext,
  use,
  useCallback,
  useLayoutEffect,
  useRef,
} from "react";

import { Empty } from "./empty";
import { Icon } from "./icon";
import { Kbd, shortcut } from "./kbd";
import { type ShellKind, useShell } from "./shell-context";

export type PaletteOption = {
  readonly id: string;
  readonly label: string;
  readonly meta?: string | undefined;
  readonly icon: IconSvgElement;
  /** Shown in the icon's place, such as a Work's poster. */
  readonly art?: ReactNode;
  readonly choose: () => void;
};

export type PaletteGroup = { readonly label: string; readonly items: PaletteOption[] };

const InputRef = createContext<RefCallback<HTMLInputElement> | null>(null);

const viewports = {
  desktop: "fixed inset-0 flex items-start justify-center px-4 pt-[12vh]",
  phone: "fixed inset-0",
} as const satisfies Record<ShellKind, string>;

const popups = {
  desktop:
    "flex max-h-[min(600px,80vh)] w-[640px] max-w-full flex-col overflow-hidden rounded-dialog shadow-halo motion-safe:data-starting-style:scale-[.98] motion-safe:data-ending-style:scale-[.98]",
  phone:
    "flex h-dvh w-full flex-col pt-[env(safe-area-inset-top)] pr-[env(safe-area-inset-right)] pb-[env(safe-area-inset-bottom)] pl-[env(safe-area-inset-left)]",
} as const satisfies Record<ShellKind, string>;

// The popup's initialFocus waits a frame, and keys typed straight after the
// shortcut would land on the page, so the input takes focus as it mounts.
// Focusing first hides the opener from the popup, so it is kept here for Esc to
// return to.
function useTypeaheadFocus(open: boolean) {
  const input = useRef<HTMLInputElement>(null);
  const opener = useRef<HTMLElement>(null);
  const attachInput = useCallback((element: HTMLInputElement | null) => {
    input.current = element;
    if (element === null) {
      return;
    }
    const active = document.activeElement;
    opener.current = active instanceof HTMLElement && active !== document.body ? active : null;
    element.focus();
  }, []);
  // Reopened mid-close, the popup keeps its input, which WebKit has blurred.
  useLayoutEffect(() => {
    if (open) {
      input.current?.focus();
    }
  }, [open]);
  const finalFocus = () => opener.current?.isConnected === true && opener.current;
  return { input, attachInput, finalFocus };
}

export function CommandPalette({
  label,
  open,
  onOpenChange,
  children,
}: {
  label: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  children: ReactNode;
}) {
  const shell = useShell();
  const { input, attachInput, finalFocus } = useTypeaheadFocus(open);
  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 bg-[rgb(0_0_0/0.5)] transition-opacity duration-(--t-menu-in) ease-kit data-starting-style:opacity-0 data-ending-style:opacity-0" />
        <Dialog.Viewport className={viewports[shell]}>
          <Dialog.Popup
            aria-label={label}
            aria-modal="true"
            initialFocus={input}
            finalFocus={finalFocus}
            className={`bg-overlay text-text outline-none backdrop-blur-[30px] backdrop-saturate-[1.7] transition-[scale,opacity] duration-(--t-menu-in) ease-kit data-starting-style:opacity-0 data-ending-style:opacity-0 ${popups[shell]}`}
          >
            <InputRef value={attachInput}>{children}</InputRef>
          </Dialog.Popup>
        </Dialog.Viewport>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

const options = {
  desktop: "h-11 rounded-field px-3 text-body",
  phone: "h-14 rounded-card px-4 text-body",
} as const satisfies Record<ShellKind, string>;

export function CommandSearch({
  label,
  query,
  onQueryChange,
  groups,
  empty,
}: {
  label: string;
  query: string;
  onQueryChange: (query: string) => void;
  groups: readonly PaletteGroup[];
  empty: ReactNode;
}) {
  const shell = useShell();
  return (
    <Autocomplete.Root
      open
      inline
      mode="none"
      items={groups}
      value={query}
      onValueChange={onQueryChange}
      itemToStringValue={(option: PaletteOption) => option.label}
      isItemEqualToValue={(option: PaletteOption, other: PaletteOption) => option.id === other.id}
      autoHighlight="always"
      keepHighlight
    >
      <SearchRow label={label} />
      <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain p-2">
        <Autocomplete.Empty>
          <Empty look="row">{empty}</Empty>
        </Autocomplete.Empty>
        <Autocomplete.List className="outline-none">
          {(group: PaletteGroup) => (
            <Autocomplete.Group key={group.label} items={group.items} className="not-first:mt-2">
              <Autocomplete.GroupLabel className="px-3 pt-2 pb-1.5 text-label text-muted">
                {group.label}
              </Autocomplete.GroupLabel>
              <Autocomplete.Collection>
                {(option: PaletteOption) => <Option key={option.id} option={option} />}
              </Autocomplete.Collection>
            </Autocomplete.Group>
          )}
        </Autocomplete.List>
      </div>
      {shell === "desktop" && <Hints />}
    </Autocomplete.Root>
  );
}

function SearchRow({ label }: { label: string }) {
  const shell = useShell();
  return (
    <div className="flex h-15 shrink-0 items-center gap-3 px-5 text-muted shadow-[inset_0_-1px_0_var(--line)] transition-[background-color,box-shadow] duration-(--t-state) focus-within:bg-btn2h focus-within:shadow-[inset_0_-2px_0_var(--text)]">
      <Icon icon={Search01Icon} className="shrink-0" />
      <Autocomplete.Input
        ref={use(InputRef)}
        aria-label={label}
        placeholder={label}
        className="h-full min-w-0 flex-1 bg-transparent text-[16px] text-text placeholder:text-muted focus-visible:shadow-none focus-visible:outline-none"
      />
      {shell === "phone" && (
        <Dialog.Close className="shrink-0 rounded-pill text-body font-title text-text">
          Cancel
        </Dialog.Close>
      )}
    </div>
  );
}

function Option({ option }: { option: PaletteOption }) {
  return (
    <Autocomplete.Item
      value={option}
      onClick={option.choose}
      className={`flex cursor-default scroll-my-2 items-center gap-3 text-text outline-none select-none data-highlighted:bg-btn2h ${options[useShell()]}`}
    >
      {option.art ?? <Icon icon={option.icon} className="size-4.5 shrink-0 text-muted" />}
      <span className="min-w-0 flex-1 truncate">{option.label}</span>
      {option.meta !== undefined && (
        <span className="shrink-0 text-small text-muted">{option.meta}</span>
      )}
    </Autocomplete.Item>
  );
}

const hints = [
  { keys: [shortcut(["ArrowUp"]), shortcut(["ArrowDown"])], label: "Move" },
  { keys: [shortcut(["Enter"])], label: "Open" },
  { keys: [shortcut(["Escape"])], label: "Close" },
] as const;

function Hints() {
  return (
    <div className="flex h-10 shrink-0 items-center gap-5 px-5 text-small text-muted shadow-[inset_0_1px_0_var(--line)]">
      {hints.map((hint) => (
        <span key={hint.label} className="flex items-center gap-1.5">
          <span className="flex gap-0.5">
            {hint.keys.map((key) => (
              <Kbd key={key.chord} shortcut={key} />
            ))}
          </span>
          {hint.label}
        </span>
      ))}
    </div>
  );
}
