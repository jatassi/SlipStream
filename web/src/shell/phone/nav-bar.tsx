import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { PhoneBack, PhoneTopBar } from "../../ui/shell";
import type { Crumb } from "../titles";
import type { PhonePlace } from "./tabs";

/**
 * A pushed page names itself in the bar from the start. A top-level page's
 * large title hands its words to the bar once it scrolls under it, and the
 * bar's copy stays hidden from screen readers, which read the large title.
 */
export function NavBar({
  place,
  title,
  back,
  titleShown,
  actions,
}: {
  place: PhonePlace;
  title: string | undefined;
  back: Crumb | undefined;
  titleShown: boolean;
  actions: ReactNode;
}) {
  const pushed = place === "push";
  return (
    <PhoneTopBar
      compact={pushed || titleShown}
      title={pushed ? <h1>{title}</h1> : <span aria-hidden="true">{title}</span>}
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
