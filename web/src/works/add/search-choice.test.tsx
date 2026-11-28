import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { addServer, anthologyCatalog } from "../../test/adding";
import { renderApp } from "../../test/render-app";

const sheetOf = (label: string) => page.getByRole("dialog", { name: `Add ${label}` });
const shelfSheet = () => sheetOf("The Long Shelf");
const searchPicker = () => shelfSheet().getByRole("combobox", { name: "Search after adding" });
test("the search choice lists the type's scopes and starts on its stored default", async () => {
  const server = addServer({ catalogs: [anthologyCatalog({ search: "first_item" })] });
  renderApp({ path: "/add?contentType=anthology&query=shelf", handlers: server.handlers });
  await userEvent.click(page.getByRole("button", { name: "Add The Long Shelf" }));
  await expect.element(searchPicker()).toHaveTextContent("First story");
  await userEvent.click(searchPicker());
  await expect.element(page.getByRole("option").first()).toBeVisible();
  expect(
    page
      .getByRole("option")
      .all()
      .map((option) => option.element().textContent),
  ).toEqual(["Everything monitored", "First volume", "Latest volume", "First story", "Nothing"]);
});

test("a one-Item type asks with a switch, and warns while it isn't monitored", async () => {
  const server = addServer();
  renderApp({ path: "/add?contentType=cinema&query=quiet", handlers: server.handlers });
  await userEvent.click(page.getByRole("button", { name: "Add The Quiet Orchard" }));
  const orchard = sheetOf("The Quiet Orchard");
  await expect.element(orchard.getByRole("switch", { name: "Search after adding" })).toBeChecked();

  await userEvent.click(orchard.getByRole("switch", { name: "Monitor" }));
  await expect
    .element(orchard.getByText("Nothing is monitored, so SlipStream won't search after adding."))
    .toBeVisible();
  await userEvent.click(orchard.getByRole("switch", { name: "Search after adding" }));
  await userEvent.click(orchard.getByRole("button", { name: "Add Film" }));
  await expect.poll(() => server.posted).toHaveLength(1);
  expect(server.posted[0]).toMatchObject({ preset: "none", search: "none" });
});
