import type { Chapter, WelcomeFacts, WelcomeRow } from "./steps";

export type Segment = {
  readonly chapter: Chapter;
  readonly label: string;
  /** 0 to 1: the share of the chapter's steps reached, the current one counted. */
  readonly filled: number;
  readonly current: boolean;
};

function labelOf(chapter: Chapter, facts: WelcomeFacts): string {
  switch (chapter) {
    case "account": {
      return "Account";
    }
    case "server": {
      if (facts.server === null) {
        throw new Error("the Media Server chapter shows only with a server");
      }
      return facts.server;
    }
    case "library": {
      return "Library";
    }
    case "request": {
      return "Request";
    }
    default: {
      return chapter satisfies never;
    }
  }
}

/**
 * The chapters of the shown steps, each filled by its steps reached. Null
 * before the chapters (the Invite); every segment full after them (the map).
 */
export function barOf(
  shown: readonly WelcomeRow[],
  at: WelcomeRow,
  facts: WelcomeFacts,
): readonly Segment[] | null {
  const chaptered = shown.filter((row) => row.chapter !== null);
  const first = chaptered[0];
  if (first === undefined || shown.indexOf(at) < shown.indexOf(first)) {
    return null;
  }
  const order = [...new Set(chaptered.map((row) => row.chapter))].filter(
    (chapter) => chapter !== null,
  );
  const reached = at.chapter === null ? order.length : order.indexOf(at.chapter);
  return order.map((chapter, index) => {
    const rows = chaptered.filter((row) => row.chapter === chapter);
    let filled = 0;
    if (index < reached) {
      filled = 1;
    } else if (index === reached) {
      filled = (rows.indexOf(at) + 1) / rows.length;
    }
    return { chapter, label: labelOf(chapter, facts), filled, current: chapter === at.chapter };
  });
}
