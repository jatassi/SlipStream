import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { PhoneBack, PhoneTopBar } from "../../ui/shell";
import type { OwnTitleState } from "../page";
import type { Crumb } from "../titles";
import type { PhonePlace } from "./tabs";

/**
 * A pushed page names itself in the bar from the start, unless it shows its
 * own title at the top. That title, like a top-level page's large title,
 * hands its words to the bar once it scrolls under it, and the bar's copy
 * stays hidden from screen readers, which read the page's own heading.
 */
export function NavBar({
  place,
  title,
  back,
  titleShown,
  ownTitle,
  actions,
}: {
  place: PhonePlace;
  title: string | undefined;
  back: Crumb | undefined;
  titleShown: boolean;
  ownTitle: OwnTitleState;
  actions: ReactNode;
}) {
  const pushed = place === "push";
  const named = pushed && ownTitle === "none";
  return (
    <PhoneTopBar
      compact={pushed ? ownTitle !== "shown" : titleShown}
      title={named ? <h1>{title}</h1> : <span aria-hidden="true">{title}</span>}
      start={
        pushed &&
        back !== undefined && (
          <PhoneBack
            label={back.title}
            render={<Link to={back.pathname} viewTransition={{ types: ["pop"] }} />}
          />
        )
      }
      end={place === "top" && actions}
    />
  );
}
