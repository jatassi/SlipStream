import { HttpResponse, type RequestHandler, http } from "msw";
import { afterEach, expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { writePref } from "../shell/prefs";
import { problem } from "../test/handlers";
import { linkServer, liveLink } from "../test/links";
import { mediaServerAccessHandlers, myAccess } from "../test/media-server-access";
import { renderApp } from "../test/render-app";

afterEach(() => {
  writePref("signupToken", "");
});

async function typePin(label: string, pin: string) {
  await userEvent.click(page.getByRole("textbox", { name: label, exact: true }));
  await userEvent.keyboard(pin);
}

const memberReads = [
  http.get("*/api/v1/account/requests/status", () =>
    HttpResponse.json({
      autoApprove: false,
      emailWhenReady: false,
      mailSetUp: false,
      open: false,
      types: [],
      zone: "UTC",
    }),
  ),
  http.get("*/api/v1/account/library", () => HttpResponse.json({ rows: [] })),
  ...mediaServerAccessHandlers({ ...myAccess, rows: [] }),
];

async function nameAndPin() {
  await userEvent.click(page.getByRole("button", { name: "Get started" }));
  await userEvent.fill(page.getByLabelText("Your name"), "Grace");
  await userEvent.click(page.getByRole("button", { name: "Next: choose a PIN" }));
  await typePin("PIN", "2468");
  await typePin("Type it again", "2468");
}

test.each<[string, () => RequestHandler[], string]>([
  [
    "a Member moves to a step that shows",
    () => {
      const server = linkServer("signup-links", [liveLink()]);
      server.signIn();
      return [...server.handlers, ...memberReads];
    },
    "/welcome/map",
  ],
  ["an Admin goes to the portal", () => memberReads, "/portal"],
])("on a /welcome step that doesn't show, %s", async (_, handlers, landing) => {
  const { router } = renderApp({ path: "/welcome/passkey", handlers: handlers() });
  await expect.poll(() => router.state.location.pathname).toBe(landing);
});

test("a link used while the page was open shows its card", async () => {
  const server = linkServer("signup-links", [
    liveLink(),
    {
      state: "dead",
      reason: "used",
      adminName: "Ada Okafor",
      issuedAt: "2026-10-16T10:00:00Z",
      expiresAt: "2026-10-23T10:00:00Z",
    },
  ]);
  const { router } = renderApp({
    path: "/signup#token=tok-1",
    handlers: [
      ...server.handlers,
      ...memberReads,
      http.post("*/api/v1/signup-links/by-token/tok-1/account", () =>
        problem(410, "link_dead", "This link no longer works"),
      ),
    ],
  });
  await nameAndPin();
  await expect
    .element(
      page.getByText(
        "This link was already used, and each link works only once. Sign in, or ask Ada Okafor for a new one.",
      ),
    )
    .toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Sign in" }));
  await expect.poll(() => router.state.location.pathname).toBe("/sign-in");
});
