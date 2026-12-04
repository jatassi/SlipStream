import { Defined } from "../ui/defined";
import { stepsTerms } from "./steps-words";

const termPattern = new RegExp(`(${stepsTerms.map((term) => term.word).join("|")})`, "u");

/** A sentence with its first mention of each technical term defined on hover and tap. */
export function Termed({ text }: { text: string }) {
  const seen = new Set<string>();
  return text.split(termPattern).map((part, index) => {
    const term = stepsTerms.find((candidate) => candidate.word === part);
    if (term === undefined || seen.has(part)) {
      return part;
    }
    seen.add(part);
    return (
      // oxlint-disable-next-line react/no-array-index-key -- the parts of one fixed sentence
      <Defined key={index} term={term}>
        {(word) => word}
      </Defined>
    );
  });
}
