import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type {
  IdentityAccountRow,
  IdentityIssuedSignupLink,
  IdentityPendingLink,
  MediaserversAccessList,
  RequestsUsage,
} from "../../../api/gen/model";
import {
  getGetAddressMockHandler,
  getGetSignupLinkMockHandler,
  getListAccountsMockHandler,
  getListSignupLinksMockHandler,
} from "../../../api/gen/query/identity/identity.msw";
import { ada, grace, problem } from "../../../test/handlers";
import { accessList } from "../../../test/media-server-access";
import { denJellyfin, livingRoomPlex, mediaServerHandlers } from "../../../test/media-servers";
import { renderApp } from "../../../test/render-app";
import { dialogGone } from "../../../test/dialogs";
// oxlint-disable-next-line import/max-dependencies -- Accounts reads Identity, the Media Servers' access and the Signup links
import { type ValueForm, placeOf, timeForms } from "../../../ui/time-words";

const own = () => ({ now: new Date(), zone: undefined });
const shown = (form: ValueForm, at: string) => timeForms[form](placeOf(at, own()));

const adaRow: IdentityAccountRow = {
  ...ada,
  disabled: false,
  passkeyCount: 2,
  pin: { state: "fine" },
  lastSignInAt: "2026-10-15T08:30:00Z",
};

const graceRow: IdentityAccountRow = {
  ...grace,
  disabled: true,
  passkeyCount: 0,
  pin: { state: "off" },
};

const pending: IdentityPendingLink = {
  id: "7a2e4c6b-1d3f-4a5b-9c8d-0e1f2a3b4c5d",
  email: "lin@example.test",
  issuedAt: "2026-10-14T10:00:00Z",
  expiresAt: "2026-10-21T10:00:00Z",
  issuedBy: "Ada Okafor",
  mediaServers: [
    {
      server: denJellyfin.id,
      name: denJellyfin.name,
      kind: "Jellyfin",
      plexHome: false,
      shareAtSignIn: false,
      present: true,
      shown: true,
    },
    {
      server: livingRoomPlex.id,
      name: livingRoomPlex.name,
      kind: "Plex",
      plexHome: false,
      shareAtSignIn: false,
      present: true,
      shown: false,
    },
  ],
  requests: null,
};

const issued = (email: string): IdentityIssuedSignupLink => ({
  link: { ...pending, email },
  url: "https://media.example.test/signup#token=abc123",
  email: { outcome: "not-set-up" },
});

const graceUse: RequestsUsage = {
  accounts: [{ accountId: grace.id, total: 3, types: [{ contentType: "cinema", used: 3 }] }],
};

const noAccess: MediaserversAccessList = { rows: [], plexPass: true, plexHomeUsed: false };

const accountsPage = (
  links: IdentityPendingLink[] = [pending],
  access: MediaserversAccessList = noAccess,
) => [
  getListAccountsMockHandler({ accounts: [adaRow, graceRow] }),
  getListSignupLinksMockHandler({ links }),
  http.get("*/api/v1/media-servers/access", () => HttpResponse.json(access)),
  http.get("*/api/v1/requests/usage", () => HttpResponse.json(graceUse)),
  ...mediaServerHandlers([]),
];

const noAddress = { address: "", suggestedAddress: "http://media-pc:8484" };

const actions = () => page.getByRole("button", { name: "Actions for lin@example.test" });

const rowTexts = () =>
  page
    .getByRole("table", { name: "Accounts" })
    .getByRole("row")
    .all()
    .map((row) => row.element().textContent);

test("an email that already has an Account is refused on the field", async () => {
  renderApp({
    path: "/accounts?newLink=true",
    handlers: [
      ...accountsPage(),
      http.post("*/api/v1/signup-links", () =>
        problem(409, "account_exists", "An Account already has that email"),
      ),
    ],
  });
  const dialog = page.getByRole("dialog", { name: "New Signup link" });
  await userEvent.fill(dialog.getByRole("textbox", { name: "Email" }), "grace@example.test");
  await userEvent.click(dialog.getByRole("button", { name: "Make the link" }));
  await expect
    .element(dialog.getByRole("textbox", { name: "Email" }))
    .toHaveAttribute("aria-invalid", "true");
  await expect
    .element(dialog.getByRole("link", { name: "their Account page" }))
    .toHaveAttribute("href", `/accounts/${grace.id}`);
});

test("with no address set, the dialog asks for it, saves it and then makes the link to copy, since email isn't set up", async () => {
  const calls: string[] = [];
  let addressSet = false;
  renderApp({
    path: "/accounts?newLink=true",
    handlers: [
      ...accountsPage(),
      getGetAddressMockHandler(noAddress),
      http.put("*/api/v1/identity/address", async ({ request }) => {
        calls.push(`PUT ${JSON.stringify(await request.json())}`);
        addressSet = true;
        return HttpResponse.json({});
      }),
      http.post("*/api/v1/signup-links", () => {
        calls.push("POST signup-links");
        return addressSet
          ? HttpResponse.json(issued("lin@example.test"), { status: 201 })
          : problem(
              409,
              "address_unset",
              "Set SlipStream's address first, so links point somewhere people can reach",
            );
      }),
    ],
  });
  const dialog = page.getByRole("dialog", { name: "New Signup link" });
  await userEvent.fill(dialog.getByRole("textbox", { name: "Email" }), "lin@example.test");
  await userEvent.click(dialog.getByRole("button", { name: "Make the link" }));

  await expect
    .element(dialog.getByRole("alert"))
    .toMatchTextContent(/^Set SlipStream's address first/u);
  const address = dialog.getByRole("textbox", { name: "SlipStream's address" });
  await expect.element(address).toHaveValue("http://media-pc:8484");
  await userEvent.fill(address, "https://media.example.test");
  await userEvent.click(dialog.getByRole("button", { name: "Make the link" }));

  await expect
    .element(dialog.getByRole("textbox", { name: "Signup link" }))
    .toHaveValue("https://media.example.test/signup#token=abc123");
  await expect
    .element(dialog.getByText("Email isn't set up. Copy the link and send it yourself."))
    .toBeVisible();
  expect(calls).toEqual([
    "POST signup-links",
    'PUT {"address":"https://media.example.test"}',
    "POST signup-links",
  ]);
});

const pendingLinkHandlers = (calls: string[]) => [
  ...accountsPage([pending], accessList),
  getGetSignupLinkMockHandler({
    link: pending,
    url: "https://media.example.test/signup#token=first",
  }),
  http.post("*/api/v1/signup-links/:id/resend", ({ params }) => {
    calls.push(`resend ${String(params["id"])}`);
    return HttpResponse.json(
      { ...issued("lin@example.test"), email: { outcome: "sent" }, dropped: [livingRoomPlex.name] },
      { status: 201 },
    );
  }),
  http.delete("*/api/v1/signup-links/:id", ({ params }) => {
    calls.push(`withdraw ${String(params["id"])}`);
    return new HttpResponse(null, { status: 204 });
  }),
];

async function expectNeedsYouRows() {
  const needing = accessList.rows.filter((row) => row.needsYou);
  const items = page.getByRole("list", { name: "Needs you" }).getByRole("listitem");
  await expect.poll(() => items.all()).toHaveLength(needing.length);
  items.all().forEach((item, index) => {
    expect(item.element().textContent).toContain(needing[index]?.member.name);
  });
}

async function pickPendingAction(name: string) {
  await userEvent.click(actions());
  await userEvent.click(page.getByRole("menuitem", { name }));
}

test("Accounts lists every Account, the Members' access waiting on an Admin, and the pending Signup links, and a pending link copies, sends again and withdraws", async () => {
  const calls: string[] = [];
  renderApp({ path: "/accounts", handlers: pendingLinkHandlers(calls) });
  await expect.element(page.getByRole("heading", { name: "Accounts", level: 1 })).toBeVisible();
  await expect.poll(rowTexts).toHaveLength(3);
  expect(rowTexts().slice(1)).toEqual([
    `Ada Okaforada@example.testAdminFine2${shown("age", "2026-10-15T08:30:00Z")}On`,
    "Grace Lindqvistgrace@example.testMemberLocked0Never3Turned off",
  ]);
  await expect
    .element(page.getByRole("link", { name: "Grace Lindqvist" }))
    .toHaveAttribute("href", `/accounts/${grace.id}`);
  await expect
    .element(page.getByRole("list", { name: "Pending Signup links" }).getByRole("listitem"))
    .toHaveTextContent(
      `lin@example.testSent ${shown("clock", pending.issuedAt)} by Ada Okafor · Expires ${shown("clock", pending.expiresAt)} · Offers ${denJellyfin.name}`,
    );
  await expectNeedsYouRows();

  await pickPendingAction("Copy link");
  const copy = page.getByRole("dialog", { name: "Signup link for lin@example.test" });
  await expect
    .element(copy.getByRole("textbox", { name: "Signup link" }))
    .toHaveValue("https://media.example.test/signup#token=first");
  await userEvent.click(copy.getByRole("button", { name: "Done" }));
  await dialogGone(copy);

  await pickPendingAction("Send again");
  const resend = page.getByRole("dialog", { name: "Send a new Signup link?" });
  await expect
    .element(
      resend.getByText("A new link goes to lin@example.test, and the old one stops working."),
    )
    .toBeVisible();
  await userEvent.click(resend.getByRole("button", { name: "Send again" }));
  const resent = page.getByRole("dialog", { name: "New Signup link" });
  await expect.element(resent.getByText("Emailed it to lin@example.test.")).toBeVisible();
  await expect.element(resent.getByText(livingRoomPlex.name, { exact: false })).toBeVisible();
  await userEvent.click(resent.getByRole("button", { name: "Done" }));
  await dialogGone(resent);

  await pickPendingAction("Withdraw");
  const withdraw = page.getByRole("dialog", { name: "Withdraw the Signup link?" });
  await userEvent.click(withdraw.getByRole("button", { name: "Withdraw" }));
  await expect.element(withdraw).not.toBeInTheDocument();
  expect(calls).toEqual([`resend ${pending.id}`, `withdraw ${pending.id}`]);
});

test("the palette's New Signup link opens the dialog on Accounts from any page", async () => {
  const { router } = renderApp({ path: "/activity", handlers: accountsPage() });
  await userEvent.click(
    page.getByRole("banner").getByRole("button", { name: "Search Works or run a command" }),
  );
  await userEvent.click(page.getByRole("option", { name: "New Signup link" }));
  await expect.poll(() => router.state.location.href).toBe("/accounts?newLink=true");
  await expect
    .element(
      page.getByRole("dialog", { name: "New Signup link" }).getByRole("textbox", { name: "Email" }),
    )
    .toBeVisible();
});
