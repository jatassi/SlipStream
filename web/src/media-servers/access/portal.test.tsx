import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { MediaserversMyAccessRow as MyRow } from "../../api/gen/model";
import { accountLists } from "../../test/account";
import { signedInAsGrace } from "../../test/handlers";
import { mediaServerAccessHandlers, myAccess, myRows } from "../../test/media-server-access";
import { renderApp } from "../../test/render-app";

const { plexWaiting, jellyfinOffered, jellyfinActive, plexActive } = myRows;

const handlersFor = (rows: MyRow[]) => [
  signedInAsGrace,
  ...accountLists(),
  ...mediaServerAccessHandlers({ ...myAccess, rows }),
];

const regionNames = () =>
  page
    .getByRole("region", { name: "Where to watch" })
    .getByRole("heading", { level: 3 })
    .all()
    .map((heading) => heading.element().textContent);

const currentStep = () =>
  page
    .getByRole("list", { name: "Steps to finish setting up" })
    .element()
    .querySelector('[aria-current="step"]')?.textContent;

test.each<[string, MyRow[], string, string[]]>([
  [
    "nothing ready",
    [plexWaiting, jellyfinOffered],
    `${plexWaiting.server.name} is shared with you`,
    [],
  ],
  [
    "one ready, one pending",
    [jellyfinActive, plexWaiting],
    `${plexWaiting.server.name} is shared with you`,
    [jellyfinActive.server.name],
  ],
  [
    "all ready",
    [plexActive, jellyfinActive],
    `Get the ${plexActive.server.label} app`,
    [plexActive.server.name, jellyfinActive.server.name],
  ],
])(
  "with %s, Finish setting up leads with the first open row, and Your Account lists where to watch",
  async (_, rows, current, ready) => {
    const { router } = renderApp({ path: "/portal", handlers: handlersFor(rows) });
    await expect.element(page.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
    await expect.poll(currentStep).toContain(current);

    await router.navigate({ to: "/portal/account" });
    await expect
      .element(page.getByRole("heading", { name: "Your Account", level: 1 }))
      .toBeVisible();
    if (ready.length === 0) {
      await expect
        .element(page.getByRole("region", { name: "Where to watch" }))
        .not.toBeInTheDocument();
    } else {
      await expect.element(page.getByRole("region", { name: "Where to watch" })).toBeVisible();
      expect(regionNames()).toEqual(ready);
    }
  },
);

test("Finish setting up opens the Watch step, which goes back to Home", async () => {
  const { router } = renderApp({ path: "/portal", handlers: handlersFor([plexWaiting]) });
  await userEvent.click(
    page
      .getByRole("region", { name: "Finish setting up" })
      .getByRole("button", { name: "See what's next" }),
  );
  await expect.poll(() => router.state.location.pathname).toBe("/welcome/sign-in");
  await expect.element(page.getByRole("region", { name: plexWaiting.server.name })).toBeVisible();
  await expect.element(page.getByRole("button", { name: "Skip for now" })).not.toBeInTheDocument();
  await userEvent.click(page.getByRole("button", { name: "Back to Home" }));
  await expect.poll(() => router.state.location.pathname).toBe("/portal");
});
