import { Alert02Icon } from "@hugeicons/core-free-icons";

import { useGetRequestSettingsSuspense } from "../api/gen/query/requests/requests";
import { type Noun, countWords } from "../format";
import { withFieldGroup } from "../ui/form";
import { errorText } from "../ui/form-context";
import { Icon } from "../ui/icon";
import { Segmented } from "../ui/segmented";
import { AmountInput, controlRow, labelLook, unitLook } from "../ui/setting-kind";
import { Switch } from "../ui/switch";

/** A requestable Content Type, its default limit (null for No limit) and an optional line under its name. */
export type LimitType = {
  readonly contentType: string;
  readonly noun: Noun;
  readonly default: number | null;
  readonly detail?: string;
};

/** A weekly limit as both the Account and the Signup link send it; null is No limit. */
export type Limit = { readonly contentType: string; readonly weekly: number | null };

type Choice = "default" | "own" | "none";

type Draft = { readonly choice: Choice; readonly amount: string };

/** Drafts by Content Type. A type with no draft uses the default. */
export type LimitDrafts = Readonly<Record<string, Draft>>;

const maxWeekly = 100;

const choices: readonly { value: Choice; label: string }[] = [
  { value: "default", label: "Use the default" },
  { value: "own", label: "Set a limit" },
  { value: "none", label: "No limit" },
];

/** A Content Type's noun as it reads inside a sentence. */
export const lowerNoun = ({ one, many }: Noun): Noun => ({
  one: one.toLowerCase(),
  many: many.toLowerCase(),
});

const capital = (words: string) => `${words.charAt(0).toUpperCase()}${words.slice(1)}`;

const weeklyOf = (amount: string): number | undefined =>
  /^\d+$/u.test(amount.trim()) && Number(amount) <= maxWeekly ? Number(amount) : undefined;

export const draftsOf = (limits: readonly Limit[]): LimitDrafts =>
  Object.fromEntries(
    limits.map(({ contentType, weekly }) => [
      contentType,
      weekly === null ? { choice: "none", amount: "" } : { choice: "own", amount: String(weekly) },
    ]),
  );

/** The limits to send, or undefined while an amount is out of range. */
export function limitsOf(drafts: LimitDrafts): Limit[] | undefined {
  const limits: Limit[] = [];
  for (const [contentType, { choice, amount }] of Object.entries(drafts)) {
    const weekly = choice === "own" ? weeklyOf(amount) : null;
    if (weekly === undefined) {
      return undefined;
    }
    if (choice !== "default") {
      limits.push({ contentType, weekly });
    }
  }
  return limits;
}

function defaultSentence(weekly: number | null, noun: Noun): string {
  if (weekly === null) {
    return "The default is No limit.";
  }
  return weekly === 0
    ? `By default, each ${noun.one} Request waits for an Admin.`
    : `The default is ${countWords(weekly, noun)} a week.`;
}

function OwnLimit({
  noun,
  amount,
  marked,
  onAmount,
}: {
  noun: Noun;
  amount: string;
  marked: boolean;
  onAmount: (amount: string) => void;
}) {
  const weekly = weeklyOf(amount);
  return (
    <div className={controlRow}>
      <AmountInput
        label={`${capital(noun.one)} Request limit`}
        value={amount}
        invalid={marked && weekly === undefined}
        disabled={false}
        inputMode="numeric"
        onChange={onAmount}
      />
      <span className={unitLook}>
        {weekly === 0 ? "Always ask me" : `${weekly === 1 ? noun.one : noun.many} a week`}
      </span>
    </div>
  );
}

function LimitRow({
  type,
  draft,
  marked,
  onDraft,
}: {
  type: LimitType;
  draft: Draft | undefined;
  marked: boolean;
  onDraft: (draft: Draft) => void;
}) {
  const noun = lowerNoun(type.noun);
  const label = `${capital(noun.many)} a week`;
  const choice = draft?.choice ?? "default";
  const amount = draft?.amount ?? (type.default === null ? "" : String(type.default));
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className={labelLook}>{label}</legend>
      {type.detail !== undefined && <p className="text-small text-muted">{type.detail}</p>}
      <Segmented
        label={label}
        options={choices}
        value={choice}
        onValueChange={(next) => {
          onDraft({ choice: next, amount });
        }}
      />
      {choice === "default" && (
        <p className="text-small text-muted">{defaultSentence(type.default, noun)}</p>
      )}
      {choice === "own" && (
        <OwnLimit
          noun={noun}
          amount={amount}
          marked={marked}
          onAmount={(next) => {
            onDraft({ choice, amount: next });
          }}
        />
      )}
    </fieldset>
  );
}

function RequestLimits({
  types,
  value,
  error,
  onChange,
}: {
  types: readonly LimitType[];
  value: LimitDrafts;
  error: string | undefined;
  onChange: (value: LimitDrafts) => void;
}) {
  return (
    <div className="flex w-full flex-col gap-4">
      {types.map((type) => (
        <LimitRow
          key={type.contentType}
          type={type}
          draft={value[type.contentType]}
          marked={error !== undefined}
          onDraft={(draft) => {
            onChange({ ...value, [type.contentType]: draft });
          }}
        />
      ))}
      {error !== undefined && (
        <p role="alert" className="flex items-center gap-1.5 text-small text-bad-text">
          <Icon icon={Alert02Icon} className="size-3.5 shrink-0" />
          {error}
        </p>
      )}
    </div>
  );
}

const limitKey = "requests.limit.";

/** Each requestable type with its default limit, which a new Member starts with. */
export const useDefaultLimits = (): LimitType[] =>
  useGetRequestSettingsSuspense().data.settings.flatMap((field) =>
    field.kind === "limit"
      ? [
          {
            contentType: field.key.slice(limitKey.length),
            noun: field.unit,
            default: field.value.noLimit === true ? null : field.value.count,
          },
        ]
      : [],
  );

const noDrafts: LimitDrafts = {};

const types: readonly LimitType[] = [];

/** A Member's auto-approve switch and a limit per requestable type, for the Account page and the Signup link. */
export const RequestGrantFields = withFieldGroup({
  defaultValues: { autoApprove: false, limits: noDrafts },
  props: { types },
  render: function RequestGrant({ group, types: shown }) {
    return (
      <>
        <group.Field name="autoApprove">
          {(field) => (
            <div className="flex flex-col gap-1">
              <Switch
                label="Approve Requests automatically"
                checked={field.state.value}
                onCheckedChange={field.handleChange}
              />
              <p className="text-small text-muted">
                Each week, Requests up to the limits below are approved without waiting for an
                Admin.
              </p>
            </div>
          )}
        </group.Field>
        <group.Field
          name="limits"
          validators={{
            onSubmit: ({ value }) =>
              limitsOf(value) === undefined
                ? `Use a number from 0 to ${maxWeekly} for each limit, or choose No limit.`
                : undefined,
          }}
        >
          {(field) => (
            <RequestLimits
              types={shown}
              value={field.state.value}
              error={errorText(field.state.meta.errors)}
              onChange={field.handleChange}
            />
          )}
        </group.Field>
      </>
    );
  },
});
