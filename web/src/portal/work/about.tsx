import type {
  RequestsMemberWork,
  WorksContentType,
  WorksFieldValue,
  WorksPerson,
} from "../../api/gen/model";
import { Artwork } from "../../ui/artwork";
import { Fact } from "../../ui/facts";
import { Section } from "../../ui/section";
import { placedOf } from "../../works/fields-by-tier";
import { FieldFacts, Ratings } from "../../works/page/about";
import { aboutText } from "../../works/page/fields-format";

function People({ label, people }: { label: string; people: readonly WorksPerson[] }) {
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-label text-muted">{label}</h3>
      <ul aria-label={label} className="flex gap-3 overflow-x-auto pb-1">
        {people.map((person) => (
          <li key={`${person.name} ${person.role}`} className="flex w-24 shrink-0 flex-col gap-1.5">
            <Artwork
              use="headshot"
              size="tile"
              url={person.photoUrl ?? undefined}
              label={person.name}
            />
            <span className="text-small font-title text-text">{person.name}</span>
            {person.role !== "" && <span className="text-small text-muted">{person.role}</span>}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** The cuts beyond the standard one that are ready to watch, once each. */
const cutsOf = (work: RequestsMemberWork) => [
  ...new Set(
    [...work.items, ...work.levels.flatMap(({ items }) => items)].flatMap(({ cuts }) => cuts),
  ),
];

const readerLanguage = new Intl.DisplayNames(["en"], { type: "language" }).of(
  new Intl.Locale(navigator.language).language,
);

/**
 * An About fact that tells a Member nothing new: a date, which the facts line
 * or the Not out yet chip already gives, or a text that repeats the title or
 * the reader's own language.
 */
const repeats = (value: WorksFieldValue, work: RequestsMemberWork) =>
  value.kind === "date" ||
  (value.kind === "text" && (value.text === work.label || value.text === readerLanguage));

/** About the Work as a Member reads it: the tagline, the type's About fields and its cuts, credits, then ratings; nothing when it has none of them. */
export function About({ type, work }: { type: WorksContentType; work: RequestsMemberWork }) {
  const placed = (place: Parameters<typeof placedOf>[3]) =>
    placedOf(type, "work", work.fields, place);
  const tagline = placed("tagline").at(0);
  const cuts = cutsOf(work);
  const facts = placed("about").filter(({ value }) => !repeats(value, work));
  const credits = placed("credits");
  if (
    tagline === undefined &&
    cuts.length === 0 &&
    facts.length === 0 &&
    credits.length === 0 &&
    work.ratings.length === 0
  ) {
    return null;
  }
  return (
    <Section title="About">
      <div className="flex flex-col gap-5">
        {tagline !== undefined && (
          <p className="text-dialog-title font-title text-text">{aboutText(tagline.value)}</p>
        )}
        <FieldFacts holder={{ fields: work.fields, artwork: [] }} items={facts} look="inline">
          {cuts.length > 0 && <Fact label="Cuts">{cuts.join(", ")}</Fact>}
        </FieldFacts>
        {credits.map(({ spec, value }) =>
          value.kind === "people" ? (
            <People key={spec.key} label={spec.label} people={value.people} />
          ) : null,
        )}
        {work.ratings.length > 0 && (
          <div className="flex flex-col gap-2">
            <h3 className="text-label text-muted">Ratings</h3>
            <Ratings ratings={work.ratings} />
          </div>
        )}
      </div>
    </Section>
  );
}
