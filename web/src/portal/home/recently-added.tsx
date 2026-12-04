import { useSuspenseInfiniteQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { useWidth } from "../../library/window-list";
import { Button } from "../../ui/button";
import { Section } from "../../ui/section";
import { useShell } from "../../ui/shell-context";
import { libraryPages } from "../search/library-grid";
import { PosterGrid } from "../search/poster-grid";

export const recentlyAdded = libraryPages({ sort: "added" });

// PosterGrid's desktop columns: posters at least 120px wide, 20px apart.
const column = 120;
const gap = 20;

/** The posters that fit one row of the grid: three on a phone. */
const fitting = (phone: boolean, width: number) =>
  phone ? 3 : Math.max(1, Math.floor((width + gap) / (column + gap)));

/** One row of the Works added last, as many as fit, with See all on Search. */
export function RecentlyAdded() {
  const [first] = useSuspenseInfiniteQuery(recentlyAdded).data.pages;
  const { target, width } = useWidth<HTMLDivElement>();
  const phone = useShell() === "phone";
  const rows = first?.rows ?? [];
  if (rows.length === 0) {
    return null;
  }
  return (
    <Section
      title="Recently added"
      action={
        <Button
          look="ghost"
          size="small"
          nativeButton={false}
          render={<Link to="/portal/search" />}
        >
          See all
        </Button>
      }
    >
      <div ref={target}>
        <PosterGrid works={rows.slice(0, fitting(phone, width))} amongReady />
      </div>
    </Section>
  );
}
