import { Link } from "@tanstack/react-router";

import type { IdentityAccountRow, RequestsAccountUse } from "../api/gen/model";
import { useListRequestUsageSuspense } from "../api/gen/query/requests/requests";
import { useListContentTypesSuspense } from "../api/gen/query/works/works";
import { countWords } from "../format";
import { Popover } from "../ui/popover";
import { PlainTime } from "../ui/relative-time";
import { type Column, Table } from "../ui/table";
import { pinLabel } from "./pin-state";

function UseByType({ use }: { use: RequestsAccountUse }) {
  const types = useListContentTypesSuspense().data.contentTypes;
  return (
    <Popover
      label="Requests this week"
      opensOn="hover"
      trigger={
        <button type="button" className="tabular-nums underline decoration-dotted">
          {use.total}
        </button>
      }
    >
      <ul className="flex flex-col gap-1 text-text">
        {use.types.flatMap(({ contentType, used }) => {
          const work = types.find((type) => type.id === contentType)?.work;
          return work === undefined
            ? []
            : [
                <li key={contentType}>
                  {countWords(used, {
                    one: work.one.toLowerCase(),
                    many: work.many.toLowerCase(),
                  })}
                </li>,
              ];
        })}
      </ul>
    </Popover>
  );
}

function RequestsThisWeek({ account }: { account: IdentityAccountRow }) {
  const use = useListRequestUsageSuspense().data.accounts.find(
    (each) => each.accountId === account.id,
  );
  if (account.admin) {
    return null;
  }
  return use === undefined || use.total === 0 ? 0 : <UseByType use={use} />;
}

const columns: readonly [Column<IdentityAccountRow>, ...Column<IdentityAccountRow>[]] = [
  {
    id: "name",
    header: "Name",
    cell: (account) => (
      <Link
        to="/accounts/$accountId"
        params={{ accountId: account.id }}
        className="hover:underline"
      >
        {account.displayName}
      </Link>
    ),
  },
  { id: "email", header: "Email", cell: (account) => account.email ?? "None", hideBelow: 760 },
  { id: "role", header: "Role", cell: (account) => (account.admin ? "Admin" : "Member") },
  { id: "pin", header: "PIN", cell: (account) => pinLabel[account.pin.state] },
  {
    id: "passkeys",
    header: "Passkeys",
    cell: (account) => account.passkeyCount,
    align: "end",
    hideBelow: 900,
  },
  {
    id: "last-sign-in",
    header: "Last sign-in",
    cell: (account) =>
      account.lastSignInAt === undefined ? (
        "Never"
      ) : (
        <PlainTime at={account.lastSignInAt} form="age" />
      ),
    hideBelow: 900,
  },
  {
    id: "requests",
    header: "Requests this week",
    cell: (account) => <RequestsThisWeek account={account} />,
    align: "end",
    hideBelow: 900,
  },
  { id: "status", header: "Sign-in", cell: (account) => (account.disabled ? "Turned off" : "On") },
];

export function AccountTable({ accounts }: { accounts: readonly IdentityAccountRow[] }) {
  return (
    <Table
      label="Accounts"
      columns={columns}
      rows={accounts}
      rowKey={(account) => account.id}
      stackBelow={620}
    />
  );
}
