import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { IdentityAccountRow, IdentityResetLinks } from "../../../api/gen/model";
import {
  getListAccountsMockHandler,
  getListSignupLinksMockHandler,
} from "../../../api/gen/query/identity/identity.msw";
import { ada } from "../../../test/handlers";
import { liveServer } from "../../../test/live-server";
import { mediaServerHandlers } from "../../../test/media-servers";
import { renderApp } from "../../../test/render-app";

const row = (id: string, displayName: string, email?: string): IdentityAccountRow => ({
  id,
  displayName,
  ...(email !== undefined && { email }),
  admin: false,
  disabled: false,
  passkeyCount: 0,
  pin: { state: "unset" },
});

const adaRow: IdentityAccountRow = {
  ...ada,
  disabled: false,
  passkeyCount: 1,
  pin: { state: "fine" },
  lastSignInAt: "2026-10-15T08:30:00Z",
};
const lin = row("2b7c1e4a-5d6f-4a8b-9c0d-1e2f3a4b5c6d", "Lin", "lin@example.test");
const ola = row("3c8d2f5b-6e7a-4b9c-8d1e-2f3a4b5c6d7e", "Ola", "ola@example.test");
const kit = row("4d9e3a6c-7f8b-4c0d-9e2f-3a4b5c6d7e8f", "Kit");

const batch: IdentityResetLinks = {
  batch: "5e0f4b7d-8a9c-4d1e-8f3a-4b5c6d7e8f90",
  mail: true,
  lifetime: 86_400,
  links: [lin, ola].map((account) => ({
    account: account.id,
    name: account.displayName,
    email: account.email ?? "",
    url: `https://media.example.test/reset#token=${account.displayName}`,
    expiresAt: "2026-10-16T08:30:00Z",
  })),
};

function accountsPage() {
  const server = liveServer();
  const posts: string[] = [];
  const app = renderApp({
    path: "/accounts",
    handlers: [
      ...server.handlers,
      getListAccountsMockHandler({ accounts: [adaRow, lin, ola, kit] }),
      getListSignupLinksMockHandler({ links: [] }),
      http.get("*/api/v1/media-servers/access", () =>
        HttpResponse.json({ rows: [], plexPass: true, plexHomeUsed: false }),
      ),
      http.get("*/api/v1/requests/usage", () => HttpResponse.json({ accounts: [] })),
      ...mediaServerHandlers([]),
      http.post("*/api/v1/accounts/reset-links", ({ request }) => {
        posts.push(new URL(request.url).pathname);
        return HttpResponse.json(batch, { status: 201 });
      }),
    ],
  });
  const settle = (account: string, sent: boolean) => {
    server.clients[0]?.send({
      event: "identity.reset-link-sent",
      data: { batch: batch.batch, account, sent },
    });
  };
  return { app, posts, settle };
}

const dialog = page.getByRole("dialog", { name: "Send Reset links" });
const field = (name: string) => dialog.getByRole("textbox", { name });

test("Send Reset links asks for who never signed in and names who has no email", async () => {
  const { app } = accountsPage();
  await userEvent.click(page.getByRole("button", { name: "Send Reset links" }));
  await expect
    .element(dialog)
    .toMatchTextContent(
      "Send a link to set a PIN to the 2 people who haven't signed in? Links sent before stop working.Kit: Add an email to send a Reset link.",
    );
  await expect.poll(() => app.live.getState()).toBe("open");
});

test("the sent list marks each email as it settles, with each link to copy and the list to download", async () => {
  const { app, posts, settle } = accountsPage();
  await expect.poll(() => app.live.getState()).toBe("open");
  await userEvent.click(page.getByRole("button", { name: "Send Reset links" }));
  await userEvent.click(dialog.getByRole("button", { name: "Send Reset links" }));

  await expect.element(dialog.getByRole("status")).toHaveTextContent("Sent 0 of 2 emails.");
  await expect
    .element(dialog)
    .toMatchTextContent("Each link works for 1 day, the Reset link lifetime in Settings.");
  await expect
    .element(field("Lin (lin@example.test)"))
    .toHaveValue("https://media.example.test/reset#token=Lin");
  settle(lin.id, true);
  settle(ola.id, false);
  await expect.element(dialog.getByRole("status")).toHaveTextContent("Sent 1 of 2 emails.");
  await expect.element(field("Lin (lin@example.test)")).toHaveAccessibleDescription("Sent");
  await expect
    .element(field("Ola (ola@example.test)"))
    .toHaveAccessibleDescription("Not sent. Copy the link.");
  await expect.element(dialog.getByRole("button", { name: "Download the list" })).toBeVisible();
  expect(posts).toEqual(["/api/v1/accounts/reset-links"]);
});
