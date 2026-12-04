import { StatusMark } from "@jatassi/kit";
import { type ReactNode, useState } from "react";

import { Button, type ButtonLook } from "./button";
import { Icon } from "./icon";
import { RelativeTime } from "./relative-time";
import { Sheet } from "./sheet";
import { useShell } from "./shell-context";

/** The one fix a signal offers, as a Warn or Fail button. */
export type CalloutAction = {
  readonly label: string;
  readonly onClick: () => void;
  readonly busy?: boolean;
};

type Shared = {
  /** Names the condition, such as Changed or Restart needed. Every Callout has one, so its mark never stands alone. */
  readonly chip: string;
  /**
   * A short headline, set strong, for a standing warning on a page. With one,
   * the children read as its detail in the muted ink, and the phone shell
   * shows the Callout as a row that opens a sheet titled with it.
   */
  readonly subject?: string;
  /** The instant the condition started. */
  readonly since?: string;
  /** The sentence, or a body such as a list of files. */
  readonly children: ReactNode;
};

export type CalloutProps = Shared &
  (
    | { readonly tone: "wait"; readonly action?: never }
    | { readonly tone: "warn"; readonly action?: CalloutAction }
    | {
        readonly tone: "fail";
        readonly action?: CalloutAction;
        /** Buttons after the fix, in the default look, as a failure card has. */
        readonly more?: readonly CalloutAction[];
      }
  );

const text = "text-(length:--body-size) leading-(--body-line-height)";

const statusOf = { wait: "wait", warn: "warn", fail: "bad" } as const;

type Shown = { readonly action: CalloutAction; readonly look: ButtonLook };

function buttonsOf(props: CalloutProps): readonly Shown[] {
  if (props.tone === "wait") {
    return [];
  }
  const fix: Shown[] =
    props.action === undefined ? [] : [{ action: props.action, look: props.tone }];
  const more = props.tone === "fail" ? (props.more ?? []) : [];
  return [...fix, ...more.map((action): Shown => ({ action, look: "default" }))];
}

/** The condition's status mark and its name, such as Restart needed. */
function Condition({ tone, chip }: { tone: CalloutProps["tone"]; chip: string }) {
  return (
    <span className="inline-flex shrink-0 items-center gap-2 font-strong whitespace-nowrap">
      <StatusMark status={statusOf[tone]} size={16} />
      {chip}
    </span>
  );
}

function Since({ since }: { since: string }) {
  return (
    <span className="whitespace-nowrap text-muted">
      since <RelativeTime at={since} form="clock" data />
    </span>
  );
}

function Line(props: CalloutProps) {
  const { tone, chip, subject, since, children } = props;
  return (
    <output className={`flex flex-wrap items-center gap-x-3 gap-y-2 py-1 ${text}`}>
      <Condition tone={tone} chip={chip} />
      {subject !== undefined && <span className="font-title">{subject}</span>}
      <div
        className={`min-w-0 flex-[1_1_24ch] phone:basis-full ${subject === undefined ? "" : "text-muted"}`}
      >
        {children}
      </div>
      {since !== undefined && <Since since={since} />}
      {buttonsOf(props).map(({ action, look: button }) => (
        <Button
          key={action.label}
          look={button}
          busy={action.busy ?? false}
          onClick={action.onClick}
        >
          {action.label}
        </Button>
      ))}
    </output>
  );
}

function Row(props: CalloutProps & { readonly subject: string }) {
  const [open, setOpen] = useState(false);
  const { tone, chip, subject, since, children } = props;
  return (
    <Sheet
      title={subject}
      open={open}
      onOpenChange={setOpen}
      trigger={
        <button
          type="button"
          className={`flex min-h-(--control-height) w-full items-center gap-3 py-3 text-left ${text}`}
        >
          <Condition tone={tone} chip={chip} />
          <span className="min-w-0 flex-1 truncate font-title">{subject}</span>
          <Icon icon="chevron-right" className="shrink-0 text-muted" />
        </button>
      }
    >
      <div className={`flex flex-col items-start gap-3 py-2 ${text}`}>
        <Condition tone={tone} chip={chip} />
        <div className="text-muted">{children}</div>
        {since !== undefined && <Since since={since} />}
      </div>
      {buttonsOf(props).map(({ action, look: button }) => (
        <Button
          key={action.label}
          look={button}
          className="w-full"
          onClick={() => {
            setOpen(false);
            action.onClick();
          }}
        >
          {action.label}
        </Button>
      ))}
    </Sheet>
  );
}

/**
 * A condition to weigh, on the page with no surface of its own: its status
 * mark and name, the sentence, and at most one fix. A Signal line reports
 * what was just done instead.
 */
export function Callout(props: CalloutProps) {
  const phone = useShell() === "phone";
  return phone && props.subject !== undefined ? (
    <Row {...props} subject={props.subject} />
  ) : (
    <Line {...props} />
  );
}
