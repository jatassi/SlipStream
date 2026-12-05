import { useQueryClient } from "@tanstack/react-query";

import { sentenceOf } from "../../api/errors";
import type { NotificationsMine as Mine } from "../../api/gen/model";
import { editMyEmail } from "../../api/gen/query/notifications/notifications";
import { adoptMine } from "../../live/adopt-notifications";
import { Switch } from "../../ui/switch";
import { toast } from "../../ui/toast";

/** One switch per kind of email. A switch moves at once, and a refusal puts it back and says why. */
export function EmailSwitches({ mine }: { mine: Mine }) {
  const queryClient = useQueryClient();
  const { email } = mine;
  const turn = async (kind: string, on: boolean) => {
    const events = on ? [...email.events, kind] : email.events.filter((each) => each !== kind);
    adoptMine(queryClient, { ...email, events });
    try {
      adoptMine(queryClient, await editMyEmail({ events }));
    } catch (error) {
      adoptMine(queryClient, email);
      toast(sentenceOf(error), { kind: "fail" });
    }
  };
  return (
    <div className="flex flex-col gap-2">
      {mine.switches.map(({ kind, label }) => (
        <Switch
          key={kind}
          label={label}
          checked={email.events.includes(kind)}
          onCheckedChange={(on) => {
            void turn(kind, on);
          }}
        />
      ))}
    </div>
  );
}
