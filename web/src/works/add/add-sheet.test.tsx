import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { addServer, anthologiesRoot, anthologyCatalog, shelves } from "../../test/adding";
import { anthologyId, longShelf, longShelfCells } from "../../test/anthology";
import { films } from "../../test/profiles";
import { renderApp } from "../../test/render-app";
import { filmsRoot } from "../../test/roots";
import { workServer } from "../../test/work-server";

const sheetOf = (label: string) => page.getByRole("dialog", { name: `Add ${label}` });
const sheet = () => sheetOf("The Long Shelf");
const sentence = () => sheet().getByText(/^Adds /u);
const presetPicker = () => sheet().getByRole("combobox", { name: "Stories to monitor" });
const extras = () => sheet().getByRole("switch", { name: "Include extras" });
const folders = () => sheet().getByRole("switch", { name: "Volume folders" });
const willStart = () => sheet().getByText("New anthologies will start with these.");

function openShelf() {
  const server = addServer({ catalogs: [anthologyCatalog()], added: longShelf });
  const app = renderApp({
    path: "/add?contentType=anthology&query=shelf",
    handlers: [
      ...server.handlers,
      ...workServer({ work: longShelf, startCells: longShelfCells }).handlers,
    ],
  });
  return { server, app };
}

async function openSheet() {
  await userEvent.click(page.getByRole("button", { name: "Add The Long Shelf" }));
  await expect.element(sentence()).toBeVisible();
}

async function pick(preset: string) {
  await userEvent.click(presetPicker());
  await userEvent.click(page.getByRole("option", { name: new RegExp(`^${preset} · `, "u") }));
}

test("Remember writes the preset, Include extras and Volume folders with the Profile and root", async () => {
  const { server, app } = openShelf();
  await openSheet();
  expect(willStart().query()).toBeNull();

  await pick("Latest volume");
  await userEvent.click(extras());
  await userEvent.click(folders());
  await expect.element(willStart()).toBeVisible();
  await userEvent.click(sheet().getByRole("button", { name: "Add Anthology" }));

  await expect.poll(() => app.router.state.location.pathname).toBe(`/works/${anthologyId}`);
  expect(server.posted).toEqual([
    {
      contentType: "anthology",
      key: "a1",
      profileId: shelves.id,
      rootId: anthologiesRoot.id,
      preset: "latest",
      includeAsides: true,
      levelFolders: false,
      search: "monitored",
      remember: true,
    },
  ]);
});

test("a one-Item type keeps the Monitor switch, which posts all or none and nothing else", async () => {
  const server = addServer();
  renderApp({ path: "/add?contentType=cinema&query=quiet", handlers: server.handlers });
  await userEvent.click(page.getByRole("button", { name: "Add The Quiet Orchard" }));
  const orchard = sheetOf("The Quiet Orchard");

  await userEvent.click(orchard.getByRole("switch", { name: "Monitor" }));
  await expect
    .element(orchard.getByText(/^Adds /u))
    .toMatchTextContent(/\/srv\/media\/films.+isn't monitored.+Films, has 1 Target/u);
  expect(orchard.getByRole("combobox", { name: /to monitor$/u }).query()).toBeNull();
  expect(orchard.getByRole("switch", { name: /^Include /u }).query()).toBeNull();
  expect(orchard.getByRole("switch", { name: / folders$/u }).query()).toBeNull();

  await userEvent.click(orchard.getByRole("button", { name: "Add Film" }));
  await expect.poll(() => server.posted).toHaveLength(1);
  expect(server.posted).toEqual([
    {
      contentType: "cinema",
      key: "9000001",
      profileId: films.id,
      rootId: filmsRoot.id,
      preset: "none",
      search: "monitored",
      remember: true,
    },
  ]);
});
