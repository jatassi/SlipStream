import { type ReactNode, useId } from "react";

import { useListMyConnectionsSuspense } from "../../api/gen/query/notifications/notifications";
import { ConnectionList } from "../../notifications/connection-list";
import { AddConnectionButton } from "../../notifications/connection-sheet";
import { useClock } from "../../ui/clock";
import { Empty } from "../../ui/empty";
import { Section } from "../../ui/section";
import { EmailSwitches } from "./email-switches";
import { EmailTrouble } from "./email-trouble";
import { useMemberScope } from "./scope";

export { loadMyNotifications } from "./scope";

function Group({
  title,
  action,
  children,
}: {
  title: string;
  action?: ReactNode;
  children: ReactNode;
}) {
  const titleId = useId();
  return (
    <section aria-labelledby={titleId} className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <h3 id={titleId} className="font-title text-text">
          {title}
        </h3>
        {action !== undefined && <div className="ml-auto">{action}</div>}
      </div>
      {children}
    </section>
  );
}

/** Your Account's Notifications: the Email switches while mail is set up, then the Account's own connections. */
export function NotificationsSection() {
  const mine = useListMyConnectionsSuspense().data;
  const scope = useMemberScope();
  const clock = useClock();
  return (
    <Section id="notifications" title="Notifications">
      <div className="flex flex-col gap-6">
        {mine.mailSetUp && (
          <Group title="Email">
            <EmailSwitches mine={mine} />
            <EmailTrouble email={mine.email} />
          </Group>
        )}
        <Group title="Connections" action={<AddConnectionButton scope={scope} />}>
          {mine.connections.length === 0 ? (
            <Empty look="sheet">
              Get notifications in Discord, Telegram, Slack and other apps.
            </Empty>
          ) : (
            <ConnectionList scope={scope} connections={mine.connections} clock={clock} />
          )}
        </Group>
      </div>
    </Section>
  );
}
