import {
  Popover as KitPopover,
  PopoverContent,
  PopoverTrigger,
  Term as KitTerm,
} from "@jatassi/kit";
import type { ReactNode } from "react";

import { useNamed } from "./named";
import { hoverOpening } from "./popover";

/** One sentence that ends in a period, as a definition reads on hover or tap. */
export type Definition = `${string}.`;

/** A word a person reads, with what it means when it's a technical term (WRITING.md rule 15). */
export type Term = {
  readonly word: string;
  readonly definition?: Definition;
};

/** Every state of S as a Row, each with its definition except the Plain ones, whose word needs none. */
export type Defines<S extends string, Row extends Term, Plain extends S = never> = {
  readonly [K in S]: Row &
    (K extends Plain ? { readonly definition?: never } : { readonly definition: Definition });
};

/** The dotted underline of a word that opens what it means. */
export const definedWord = "underline decoration-faint decoration-dotted underline-offset-3";

const trigger =
  "relative inline-flex rounded-pill before:absolute before:-inset-x-1 before:-inset-y-2 focus-visible:outline-2 focus-visible:outline-offset-2";

const notePopup =
  "max-w-[min(280px,var(--available-width))] text-small text-pretty whitespace-pre-line";

/**
 * Draws a look around a term's word. A term with a definition is the kit's
 * Term: the word underlines with a dotted line and the whole look is one
 * button, which opens the definition on hover, focus, tap and Enter.
 */
export function Defined({
  term,
  children: look,
}: {
  term: Term;
  children: (word: ReactNode) => ReactNode;
}) {
  return term.definition === undefined ? (
    look(term.word)
  ) : (
    <KitTerm definition={term.definition} className={trigger}>
      {look(term.word)}
    </KitTerm>
  );
}

/**
 * One button around children that opens a note on hover, tap and Enter in the
 * tooltip's glass label, one line per line of the note.
 */
export function HoverNote({
  name,
  note,
  children,
}: {
  name: string;
  note: string;
  children: ReactNode;
}) {
  const { naming, name: named } = useNamed(name);
  return (
    <KitPopover {...hoverOpening}>
      <PopoverTrigger
        render={
          // oxlint-disable-next-line jsx-a11y/role-supports-aria-props -- ARIA 1.3's aria-description keeps the note out of the row's text
          <button type="button" aria-description={note} className={trigger}>
            {children}
          </button>
        }
      />
      {named}
      <PopoverContent {...naming} initialFocus="none" collisionPadding={12} className={notePopup}>
        {note}
      </PopoverContent>
    </KitPopover>
  );
}
