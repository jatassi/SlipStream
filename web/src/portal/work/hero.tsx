import { useState } from "react";

import type { RequestsMemberWork, RequestsOpenIn, WorksContentType } from "../../api/gen/model";
import { type IsoDay, isoDay } from "../../format/days";
import { useShellSlots } from "../../shell/page";
import { posterArt, useArtworkField } from "../../ui/artwork";
import { Button } from "../../ui/button";
import { type HeroView, WorkHero, type WorkChip } from "../../ui/work";
import { factsLine } from "../../works/page/facts";
import { ratingValue } from "../../works/page/fields-format";
import { AnswerLine } from "../answer";
// oxlint-disable-next-line import/max-dependencies -- the hero draws the Work's facts, its availability, Open in and the action the Member's place gives
import { type MemberContext, useMemberContext } from "../context";
import { keyOf, noMine } from "../mine";
import { type Action, placeOf } from "../standing";
import { viewOf } from "../views";
import { useAsk } from "./ask";
import { FollowButton } from "./follow-button";
import { NoteDialog } from "./note-dialog";

/** The one chip for how much of the Work is ready to watch, or when it comes out; none otherwise. */
function chipOf(work: RequestsMemberWork, ctx: MemberContext): WorkChip | null {
  const place = placeOf(
    { ...work.standing, request: null },
    keyOf(work.contentType, work.key),
    noMine,
  );
  const view = viewOf(place, ctx);
  if (place.kind === "absent") {
    return place.out === null ? null : { label: view.tag };
  }
  return view.caption === null
    ? null
    : { label: view.caption, ...(place.kind === "ready" && { tone: "ok" as const }) };
}

function heroOf(work: RequestsMemberWork, type: WorksContentType, ctx: MemberContext): HeroView {
  const [rating] = work.ratings;
  const facts = factsLine(type, work.fields);
  const chip = chipOf(work, ctx);
  return {
    title: work.label,
    facts: rating === undefined ? facts : `${facts} · ${rating.label} ${ratingValue(rating)}`,
    overview: "",
    art: posterArt(work.poster ?? undefined),
    failed: false,
    chips: chip === null ? [] : [chip],
  };
}

/** "Open in Plex", or the server's name when two servers share an app. */
const openInWords = (link: RequestsOpenIn, links: readonly RequestsOpenIn[]) =>
  `Open in ${links.filter(({ app }) => app === link.app).length > 1 ? link.server : link.app}`;

export function OpenInButtons({ links }: { links: readonly RequestsOpenIn[] }) {
  return links.map((link, index) => (
    <Button
      key={link.url}
      look={index === 0 ? "primary" : "default"}
      icon="external"
      nativeButton={false}
      // oxlint-disable-next-line jsx-a11y/control-has-associated-label -- the Button fills the link with its label
      render={<a href={link.url} target="_blank" rel="noreferrer" />}
    >
      {openInWords(link, links)}
    </Button>
  ));
}

/** The day the page says the Work comes out, for a Pending answer. */
export const outDayOf = ({ standing }: RequestsMemberWork): IsoDay | null =>
  standing.unreleased && standing.releaseDay !== null ? isoDay(standing.releaseDay) : null;

type Ask = ReturnType<typeof useAsk>;

/** The action the Member's place gives: Follow, Following, Request in one tap or through the sheet, or Request more. */
function Lead({
  work,
  action,
  one,
  secondary,
  asking: { ask, busy },
  onSheet,
}: {
  work: RequestsMemberWork;
  action: Action;
  one: boolean;
  secondary: boolean;
  asking: Ask;
  onSheet: () => void;
}) {
  if (action.kind === "follow") {
    return <FollowButton id={action.id} look="primary" />;
  }
  if (action.kind === "following") {
    return (
      <Button look="primary" disabled>
        Following
      </Button>
    );
  }
  if (action.kind === "request-more") {
    return (
      <Button look={secondary ? "default" : "primary"} onClick={onSheet}>
        Request more
      </Button>
    );
  }
  if (action.kind === "none") {
    return null;
  }
  const request = () => {
    if (one) {
      void ask({}, outDayOf(work));
    } else {
      onSheet();
    }
  };
  return (
    <Button look="primary" busy={busy} onClick={request}>
      {action.whenOut ? "Request for when it's out" : "Request"}
    </Button>
  );
}

/** Add a note, for a one-Item Work that no Request of the caller's names yet. */
function AddNote({
  work,
  words,
  asking,
}: {
  work: RequestsMemberWork;
  words: string;
  asking: Ask;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        onClick={() => {
          setOpen(true);
        }}
      >
        Add a note
      </Button>
      <NoteDialog
        open={open}
        onOpenChange={setOpen}
        words={words}
        onRequest={(note) => asking.ask({ note }, outDayOf(work))}
      />
    </>
  );
}

/**
 * The Work page's hero: the poster, the facts and first rating, the one
 * availability chip, and its actions. Open in leads when it's ready to
 * watch, Request more beside it; otherwise the place's own action leads,
 * until an answer made the Request or offers what to do in its place.
 */
export function MemberHero({
  work,
  type,
  action,
  closed,
  onSheet,
}: {
  work: RequestsMemberWork;
  type: WorksContentType;
  action: Action;
  /** Why the Member can't request it, while Requests are closed to them. */
  closed: string | null;
  onSheet: () => void;
}) {
  const view = heroOf(work, type, useMemberContext());
  useArtworkField(view.art, false);
  const titled = useShellSlots().heading.kind === "bar" ? null : 1;
  const asking = useAsk(work);
  const one = type.items === "one";
  const watch = work.openIn.length > 0;
  const leads = asking.answer?.retry !== false;
  const actions = (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap gap-2">
        {watch && <OpenInButtons links={work.openIn} />}
        {leads && (!watch || action.kind === "request-more") && (
          <Lead {...{ work, action, one, asking, onSheet }} secondary={watch} />
        )}
        {leads && one && action.kind === "request" && (
          <AddNote
            work={work}
            words={action.whenOut ? "Request for when it's out" : "Request"}
            asking={asking}
          />
        )}
      </div>
      {closed !== null && <p className="text-body text-text">{closed}</p>}
      {asking.answer !== null && <AnswerLine answer={asking.answer} openIn={work.openIn} />}
    </div>
  );
  return <WorkHero view={view} titleLevel={titled} chipsLabel="Ready to watch" actions={actions} />;
}
