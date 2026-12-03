import { useSuspenseQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";

import { myAccess } from "../media-servers/access/portal";
import { useAccount } from "../session/session";
import { type NavId, portalNav } from "../shell/nav";
import { Button } from "../ui/button";
import { Icon } from "../ui/icon";
import { List, ListRow } from "../ui/list";
import { useShell } from "../ui/shell-context";
import { StepActions, StepHead } from "./frame";

const placeLines: { readonly [N in NavId]?: (app: string | undefined) => string } = {
  home: () => "What's new, and how your Requests are going.",
  search: () => "Find anything, in the library or not.",
  requests: () => "Everything you've requested, and where it is.",
  account: (app) =>
    app === undefined ? "Your name, PIN and email." : `Your name, PIN, email and ${app}.`,
};

function lineOf(place: NavId, app: string | undefined): string {
  const line = placeLines[place];
  if (line === undefined) {
    throw new Error(`${place} has no line on the map`);
  }
  return line(app);
}

/** The last step of Joining: the four places of the nav, each with its icon. */
export function MapStep() {
  const { displayName } = useAccount();
  const app = useSuspenseQuery(myAccess()).data.rows[0]?.server.label;
  const phone = useShell() === "phone";
  const navigate = useNavigate();
  return (
    <>
      <StepHead
        title={`Here's where things are, ${displayName}`}
        lead={
          phone
            ? "These four places are always at the bottom of the screen."
            : "These four places are always in the sidebar on the left."
        }
      />
      <List label="Places">
        {portalNav.map((place) => (
          <ListRow
            key={place.id}
            leading={<Icon icon={place.icon} size={20} />}
            title={place.label}
            detail={lineOf(place.id, app)}
          />
        ))}
      </List>
      <StepActions>
        <Button
          look="primary"
          onClick={() => {
            void navigate({ to: "/portal" });
          }}
        >
          Go to Home
        </Button>
      </StepActions>
    </>
  );
}
