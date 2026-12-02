import { type Noun, countWords } from "../../format";
import { Defined, type Definition } from "../../ui/defined";
import { LevelControls } from "./controls";
import type { LevelSearch } from "./level-search";
import type { LevelView } from "./model";

export type HeaderActions = {
  readonly monitor: (level: LevelView, on: boolean) => void;
  readonly search: (level: LevelView) => void;
  readonly manual: (level: LevelView) => void;
  readonly grabNow: (level: LevelView, search: LevelSearch) => void;
};

/** "6 of 10 met", "Not monitored", or what the withdrawn section holds, "2 episodes". */
export function tallyWords(level: LevelView, item: Noun): string {
  if (level.withdrawn) {
    return countWords(level.gone.length, item);
  }
  return level.tally === null ? "Not monitored" : `${level.tally.met} of ${level.tally.of} met`;
}

const isSentence = (words: string | undefined): words is Definition =>
  words?.endsWith(".") ?? false;

/** The group's state word, which opens its full sentence when it has one. */
function StateWord({ search }: { search: LevelSearch | undefined }) {
  if (search?.word === undefined) {
    return null;
  }
  const { word, sentence } = search;
  return (
    <span className="shrink-0 text-muted">
      <Defined term={isSentence(sentence) ? { word, definition: sentence } : { word }}>
        {(shown) => shown}
      </Defined>
    </span>
  );
}

/**
 * A level's header actions after the kit's name and tally: its search state
 * word, then Search and a menu with Manual search, and Grab now while a
 * cell of it waits for a better Release.
 */
export function LevelActions({
  level,
  phone,
  search,
  actions,
}: {
  level: LevelView;
  phone: boolean;
  search: LevelSearch | undefined;
  actions: HeaderActions;
}) {
  return (
    <span className="flex items-center gap-3">
      <StateWord search={search} />
      <LevelControls level={level} phone={phone} search={search} actions={actions} />
    </span>
  );
}
