import { createFileRoute, redirect } from "@tanstack/react-router";
import { z } from "zod";

import { requireEntry } from "../session/gate";
import { loadMemberFacts } from "../welcome/facts";
import { JoiningPage } from "../welcome/frame";
import { placeWelcome, shownWelcome, welcomeSteps } from "../welcome/steps";

export const Route = createFileRoute("/welcome/$step")({
  staticData: { title: "Welcome" },
  validateSearch: z.object({ request: z.string().optional().catch(undefined) }),
  beforeLoad: async ({ context, location, params, search }) => {
    await requireEntry(context, "welcome", location);
    await context.live.connect();
    const facts = await loadMemberFacts(context.queryClient);
    const shown = shownWelcome(welcomeSteps, facts);
    const at = placeWelcome(shown, "welcome", params.step, {
      request: search.request !== undefined,
    });
    if (at.id !== params.step) {
      redirect({
        to: "/welcome/$step",
        params: { step: at.id },
        search,
        replace: true,
        state: location.state,
        throw: true,
      });
    }
    return { shown, at, facts };
  },
  component: Welcome,
});

function Welcome() {
  const { shown, at, facts } = Route.useRouteContext();
  return <JoiningPage shown={shown} at={at} facts={facts} />;
}
