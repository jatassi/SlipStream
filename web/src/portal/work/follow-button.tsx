import { useState } from "react";

import { sentenceOf } from "../../api/errors";
import { followRequest } from "../../api/gen/query/requests/requests";
import { Button, type ButtonLook, type ButtonSize } from "../../ui/button";
import { toast } from "../../ui/toast";

/**
 * Follows a Request at once and reads Following until the live lists catch
 * up. A refusal says why in a toast, and the button reads Follow again.
 */
export function FollowButton({
  id,
  look = "default",
  size = "default",
}: {
  id: string;
  look?: ButtonLook;
  size?: ButtonSize;
}) {
  const [busy, setBusy] = useState(false);
  const [followed, setFollowed] = useState(false);
  if (followed) {
    return (
      <Button look={look} size={size} disabled>
        Following
      </Button>
    );
  }
  const follow = async () => {
    setBusy(true);
    try {
      await followRequest(id);
      setFollowed(true);
    } catch (error) {
      toast(sentenceOf(error), { kind: "fail" });
    } finally {
      setBusy(false);
    }
  };
  return (
    <Button
      look={look}
      size={size}
      busy={busy}
      onClick={() => {
        void follow();
      }}
    >
      Follow
    </Button>
  );
}
