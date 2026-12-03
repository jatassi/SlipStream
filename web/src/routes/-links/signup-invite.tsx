import type { IdentityLiveLink } from "../../api/gen/model";
import { inAppBrowser } from "../../media-servers/access/in-app";
import { listed } from "../../targets/words";
import { PosterArtwork, posterArt } from "../../ui/artwork";
import { Button } from "../../ui/button";
import { ReadOnlyField } from "../../ui/read-only-field";
import { SignalLine } from "../../ui/signal-line";
import { StepActions, StepHead } from "../../welcome/frame";
import type { WelcomeStepProps } from "../../welcome/steps";
import { adminOf, useSignupFlow } from "./signup-steps";

function pitchOf(link: IdentityLiveLink): string | undefined {
  const app = link.mediaServers?.[0]?.kind;
  if (link.requests === true) {
    return app === undefined
      ? "Request anything that isn't there yet."
      : `Request anything that isn't there yet, and watch it in the ${app} app.`;
  }
  return app === undefined ? undefined : `Watch it in the ${app} app.`;
}

function PosterWall({ posters }: { posters: readonly string[] }) {
  return (
    <div aria-hidden className="relative -mx-6 -mt-6 h-56 overflow-hidden mask-b-from-40%">
      <div className="absolute top-[-15%] left-1/2 grid -translate-x-1/2 scale-[1.18] -rotate-6 grid-cols-[repeat(4,120px)] gap-2">
        {posters.map((poster) => (
          <PosterArtwork key={poster} art={posterArt(poster)} label="" />
        ))}
      </div>
    </div>
  );
}

export function InviteStep({ next }: WelcomeStepProps) {
  const { token, link } = useSignupFlow();
  const admin = adminOf(link);
  const library = link.library ?? [];
  const held = library.some((count) => count.works > 0);
  const pitch = pitchOf(link);
  const inApp = inAppBrowser(navigator.userAgent) !== undefined;
  return (
    <>
      {held && <PosterWall posters={link.posters ?? []} />}
      <p className="text-text">{admin.first} invited you</p>
      <StepHead
        title={
          held
            ? `Watch ${listed(library.map((count) => count.noun.many.toLowerCase()))} from ${admin.inside}'s library`
            : `Join ${admin.inside}'s SlipStream`
        }
        {...(pitch !== undefined && { lead: pitch })}
      />
      {inApp && (
        <>
          <SignalLine tone="warn">Open this page in Safari or Chrome.</SignalLine>
          <ReadOnlyField label="Link" value={`${location.origin}/signup#token=${token}`} />
        </>
      )}
      <StepActions>
        <Button look="primary" onClick={next}>
          Get started
        </Button>
        <p className="text-center text-small">You&apos;ll sign in as {link.email}.</p>
      </StepActions>
    </>
  );
}
