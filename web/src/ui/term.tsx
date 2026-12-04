import { Term as KitTerm } from "@jatassi/kit";

/**
 * Standard terms a screen names with a one-sentence definition on hover,
 * keyed by their GLOSSARY.md entry. Each one's words are its `_In UI_` line.
 */
export const terms = {
  reconciling: {
    words: "Reconciling",
    definition:
      "After a restore, SlipStream matches the library with the torrents and files on your Nodes, and doesn't search or remove anything until it's done.",
  },
  "score set": {
    words: "Score set",
    definition: "TRaSH Guides' scores for one kind of setup, such as German or anime.",
  },
  "tracking conflict": {
    words: "Conflict",
    definition: "TRaSH Guides changed this after you edited it. Choose which value to keep.",
  },
} as const satisfies Record<string, { words: string; definition: string }>;

export type TermId = keyof typeof terms;

/** A term in a sentence that opens its definition on hover, focus and tap. */
export function Term({ id }: { id: TermId }) {
  const { words, definition } = terms[id];
  return <KitTerm definition={definition}>{words}</KitTerm>;
}
