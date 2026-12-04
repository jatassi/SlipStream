import type { ReactNode } from "react";

import type { WorksContentType, WorksWorkView } from "../../api/gen/model";
import { OwnTitle } from "../../shell/page";
import { useArtworkField } from "../../ui/artwork";
import { type HeroView, WorkHero } from "../../ui/work";
import { placed } from "./about";
import { aboutText } from "./fields-format";
import { titleImageOf } from "./hero-art";
import { MoveBand } from "./move-band";
import { type HeroControls, Actions } from "./hero-actions";
// oxlint-disable-next-line import/max-dependencies -- the hero lays out its art, title treatment, overview, Move band and actions
import { Overview } from "./overview";

/**
 * The Work page's header, whose poster claims the field while the Work hasn't
 * failed: the kit's hero with the poster, the title or its title treatment, the
 * facts line and first rating, what its cells add up to, and the actions;
 * then the overview, its Move while one runs, a warning, and the line about
 * its searches.
 */
export function Hero({
  type,
  work,
  view,
  warning,
  searchLine,
  actions,
}: {
  type: WorksContentType;
  work: WorksWorkView;
  view: HeroView;
  warning: ReactNode;
  /** What SlipStream is doing for the Work. */
  searchLine: ReactNode;
  actions: HeroControls;
}) {
  useArtworkField(view.art, view.failed);
  const overview = placed(type, work, "overview").at(0);
  return (
    <div className="flex flex-col gap-4">
      <OwnTitle>
        <WorkHero
          view={view}
          titleLevel={1}
          titleImage={titleImageOf(type, work)}
          chipsLabel="Download status"
          actions={<Actions work={work} actions={actions} />}
        />
      </OwnTitle>
      {overview !== undefined && <Overview text={aboutText(overview.value)} />}
      <MoveBand move={work.move} />
      {warning}
      {searchLine}
    </div>
  );
}
