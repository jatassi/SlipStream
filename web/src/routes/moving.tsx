import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

import { MovingPage, type Viewer } from "../moving/page";
import { type Entry, requireEntry } from "../session/gate";
import { isSafeRedirect } from "../session/safe-redirect";

const viewerOf = (entry: Entry): Viewer => {
  if (entry.kind !== "moving" || entry.account === null) {
    return "signed-out";
  }
  return entry.account.admin ? "admin" : "member";
};

export const Route = createFileRoute("/moving")({
  validateSearch: z.object({
    from: z.string().refine(isSafeRedirect).optional().catch(undefined),
  }),
  beforeLoad: async ({ context, location, search: { from } }) => ({
    viewer: viewerOf(await requireEntry(context, "moving", location, from)),
  }),
  component: Moving,
});

function Moving() {
  const { viewer } = Route.useRouteContext();
  const { from = "/" } = Route.useSearch();
  return <MovingPage viewer={viewer} from={from} />;
}
