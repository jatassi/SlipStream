import { createFileRoute, useLocation } from "@tanstack/react-router";
import { z } from "zod";

import { requireEntry } from "../session/gate";
import { usePasskeySupport } from "../session/passkey";
import { platformAuthenticator } from "../session/webauthn";
import { linkFacts } from "../welcome/facts";
import { JoiningPage } from "../welcome/frame";
import { nextWelcome, placeWelcome, shownWelcome, welcomeSteps } from "../welcome/steps";
import { type LiveProps, LinkPage } from "./-links/link-page";
import { SignupFlowProvider } from "./-links/signup-steps";

export const Route = createFileRoute("/signup")({
  validateSearch: z.object({ step: z.string().optional().catch(undefined) }),
  beforeLoad: ({ context, location }) => requireEntry(context, "link", location),
  loader: async () => ({ platformAuthenticator: await platformAuthenticator() }),
  component: Signup,
});

function Join({ token, link, linkDied }: LiveProps) {
  const passkeys = usePasskeySupport();
  const { step } = Route.useSearch();
  const name = useLocation({ select: (location) => location.state.signupName });
  const navigate = Route.useNavigate();
  const facts = linkFacts(link, passkeys.available, Route.useLoaderData().platformAuthenticator);
  const shown = shownWelcome(welcomeSteps, facts);
  const at = placeWelcome(shown, "signup", step, { name: name !== undefined });
  const named = (chosen: string) => {
    void navigate({ search: { step: nextWelcome(shown, at).id }, state: { signupName: chosen } });
  };
  return (
    <SignupFlowProvider value={{ token, link, linkDied, name, named }}>
      <JoiningPage shown={shown} at={at} facts={facts} />
    </SignupFlowProvider>
  );
}

function Signup() {
  return <LinkPage kind="signup" title="Join SlipStream" forSomeoneNew ownPage Live={Join} />;
}
