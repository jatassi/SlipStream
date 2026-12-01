import apprise from "./logos/apprise.svg";
import discord from "./logos/discord.svg";
import gotify from "./logos/gotify.svg";
import ntfy from "./logos/ntfy.svg";
import pushbullet from "./logos/pushbullet.svg";
import pushover from "./logos/pushover.svg";
import slack from "./logos/slack.svg";
import telegram from "./logos/telegram.svg";
import { Icon, type IconName } from "../ui/icon";

type Mark = { logo: string; icon?: never } | { icon: IconName; logo?: never };

const marks: Readonly<Record<string, Mark>> = {
  discord: { logo: discord },
  telegram: { logo: telegram },
  slack: { logo: slack },
  pushover: { logo: pushover },
  gotify: { logo: gotify },
  ntfy: { logo: ntfy },
  pushbullet: { logo: pushbullet },
  apprise: { logo: apprise },
  email: { icon: "mail" },
  webhook: { icon: "webhook" },
  script: { icon: "terminal" },
};

/** A provider's logo, or an icon for one with no logo of its own, 28px square. */
export function ProviderMark({ id }: { id: string }) {
  const mark = marks[id];
  if (mark === undefined) {
    throw new Error(`no mark for the provider ${id}`);
  }
  return mark.logo === undefined ? (
    <Icon icon={mark.icon} className="size-7 shrink-0 text-muted" />
  ) : (
    // oxlint-disable-next-line slipstream/no-restricted-syntax -- a bundled provider logo, not artwork
    <img src={mark.logo} alt="" className="size-7 shrink-0" />
  );
}
