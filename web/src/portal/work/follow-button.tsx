import { useState } from "react";

import { sentenceOf } from "../../api/errors";
import { followRequest, unfollowRequest } from "../../api/gen/query/requests/requests";
import { Button, type ButtonLook, type ButtonSize } from "../../ui/button";
import { toast } from "../../ui/toast";

/**
 * Follows a Request, or stops following it, at once, and keeps the new state
 * until the live lists catch up. Following reads as a pressed secondary
 * button. A refusal says why in a toast, and the button keeps its state.
 */
export function FollowButton({
  id,
  following = false,
  look = "default",
  size = "default",
}: {
  id: string;
  following?: boolean;
  look?: ButtonLook;
  size?: ButtonSize;
}) {
  const [busy, setBusy] = useState(false);
  const [on, setOn] = useState(following);
  const toggle = async () => {
    setBusy(true);
    try {
      await (on ? unfollowRequest(id) : followRequest(id));
      setOn(!on);
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    } finally {
      setBusy(false);
    }
  };
  return (
    <Button
      look={on ? "default" : look}
      size={size}
      busy={busy}
      icon={on ? "check" : undefined}
      aria-pressed={on}
      onClick={() => {
        void toggle();
      }}
    >
      {on ? "Following" : "Follow"}
    </Button>
  );
}
