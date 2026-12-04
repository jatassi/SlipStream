import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { accountSearch } from "../../account/search";
import { YourAccount, loadYourAccount } from "../../account/your-account";
import { sentenceOf } from "../../api/errors";
import { setMyRequestEmails } from "../../api/gen/query/requests/requests";
import { ensureQuery } from "../../api/query-client";
import { WhereToWatch, loadMyAccess } from "../../media-servers/access/portal";
import { memberStatus } from "../../portal/context";
// oxlint-disable-next-line import/max-dependencies -- Your Account adds Where to watch and the ready-to-watch email switch
import { useAccount } from "../../session/session";
import { fromPortal } from "../../shell/account";
import { PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";
import { Button } from "../../ui/button";
import { Section } from "../../ui/section";
import { Switch } from "../../ui/switch";
import { toast } from "../../ui/toast";

export const Route = createFileRoute("/portal/account")({
  staticData: { title: "Your Account" },
  validateSearch: accountSearch,
  loader: ({ context }) =>
    Promise.all([
      loadYourAccount(context.queryClient),
      loadMyAccess(context.queryClient),
      ensureQuery(context.queryClient, memberStatus()),
    ]),
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading Your Account" shape="facts" />,
  component: Account,
});

function Account() {
  const { admin } = useAccount();
  const { add } = Route.useSearch();
  const navigate = Route.useNavigate();
  return (
    <YourAccount
      adding={add === "passkey"}
      onAddingChange={(adding) => {
        void navigate({ search: adding ? { add: "passkey" } : {}, replace: true });
      }}
      action={
        admin ? (
          <Button icon={fromPortal.icon} nativeButton={false} render={<Link to={fromPortal.to} />}>
            {fromPortal.label}
          </Button>
        ) : undefined
      }
    >
      <ReadyEmails />
      {!admin && <WhereToWatch />}
    </YourAccount>
  );
}

/**
 * Whether a Request ready to watch sends an email, hidden while mail isn't
 * set up. The switch holds the choice until the status the live update
 * rereads catches up, and a refusal says why and puts it back.
 */
function ReadyEmails() {
  const { emailWhenReady, mailSetUp } = useSuspenseQuery(memberStatus()).data;
  const [chosen, setChosen] = useState<{ on: boolean; over: boolean } | null>(null);
  if (!mailSetUp) {
    return null;
  }
  const choose = async (on: boolean) => {
    setChosen({ on, over: emailWhenReady });
    try {
      await setMyRequestEmails({ on });
    } catch (error) {
      setChosen(null);
      toast(sentenceOf(error), { kind: "fail" });
    }
  };
  return (
    <Section title="Email">
      <Switch
        label="Email me when something I requested is ready to watch"
        checked={chosen !== null && chosen.over === emailWhenReady ? chosen.on : emailWhenReady}
        onCheckedChange={(on) => {
          void choose(on);
        }}
      />
    </Section>
  );
}
