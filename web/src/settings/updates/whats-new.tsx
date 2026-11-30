import type { ReactNode } from "react";

import type { UpdatesNoteBlock, UpdatesNoteSpan, UpdatesRelease } from "../../api/gen/model";
import { Data } from "../../ui/data";
import { PlainTime } from "../../ui/relative-time";
import { Section } from "../../ui/section";

const linkLook = "text-ink-1 underline decoration-ink-3 underline-offset-4 hover:decoration-ink-1";

function Span({ span }: { span: UpdatesNoteSpan }) {
  switch (span.kind) {
    case "text":
      return span.text;
    case "code":
      return <Data className="rounded-sm bg-well px-1">{span.text}</Data>;
    case "link":
      return (
        <a href={span.href} target="_blank" rel="noreferrer" className={linkLook}>
          {span.text}
        </a>
      );
    default:
      return span.kind satisfies never;
  }
}

const spansOf = (block: UpdatesNoteBlock): ReactNode =>
  // oxlint-disable-next-line react/no-array-index-key -- a span has no id, and the notes never reorder
  block.spans.map((span, index) => <Span key={index} span={span} />);

const headingOf = (level: number) => {
  if (level === 3) {
    return "h6";
  }
  return level === 2 ? "h5" : "h4";
};

function blocksOf(notes: readonly UpdatesNoteBlock[]): ReactNode[] {
  const out: ReactNode[] = [];
  let items: UpdatesNoteBlock[] = [];
  const closeList = () => {
    if (items.length > 0) {
      out.push(
        <ul key={`list-${String(out.length)}`} className="flex list-disc flex-col gap-1 pl-5">
          {items.map((item, index) => (
            // oxlint-disable-next-line react/no-array-index-key -- an item has no id, and the notes never reorder
            <li key={index}>{spansOf(item)}</li>
          ))}
        </ul>,
      );
      items = [];
    }
  };
  for (const [index, block] of notes.entries()) {
    if (block.kind === "item") {
      items.push(block);
      continue;
    }
    closeList();
    if (block.kind === "heading") {
      const Heading = headingOf(block.level);
      out.push(
        <Heading key={index} className="font-semibold text-ink-1">
          {spansOf(block)}
        </Heading>,
      );
    } else {
      out.push(<p key={index}>{spansOf(block)}</p>);
    }
  }
  closeList();
  return out;
}

/** The release notes of each version after this one, newest first, from the server's typed blocks. */
export function WhatsNew({ releases }: { releases: readonly UpdatesRelease[] }) {
  if (releases.length === 0) {
    return null;
  }
  return (
    <Section title="What's new">
      <div className="flex flex-col gap-6">
        {releases.map((release) => (
          <article
            key={release.version}
            aria-labelledby={`release-${release.version}`}
            className="flex flex-col gap-2 text-ink-2"
          >
            <h3 className="flex flex-wrap items-baseline gap-x-3 font-semibold text-ink-1">
              <span id={`release-${release.version}`}>{release.version}</span>
              <span className="font-normal text-ink-3">
                <PlainTime at={release.published} form="clock" />
              </span>
            </h3>
            {blocksOf(release.notes)}
          </article>
        ))}
      </div>
    </Section>
  );
}
