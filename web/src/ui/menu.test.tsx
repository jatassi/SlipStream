import { expect, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { Menu } from "./menu";

const ignore = () => {};

function TorrentMenu({ onSelect = ignore }: { onSelect?: (label: string) => void }) {
  return (
    <Menu
      trigger={<button type="button">Actions</button>}
      label="Torrent actions"
      items={[
        {
          label: "Pause",
          onSelect: () => {
            onSelect("Pause");
          },
        },
        {
          label: "Move up",
          onSelect: () => {
            onSelect("Move up");
          },
        },
        "separator",
        {
          label: "Remove",
          tone: "danger",
          onSelect: () => {
            onSelect("Remove");
          },
        },
      ]}
    />
  );
}

test("choosing a menu item runs it and closes the menu", async () => {
  const onSelect = vi.fn<(label: string) => void>();
  renderKit(<TorrentMenu onSelect={onSelect} />);
  await userEvent.click(page.getByRole("button", { name: "Actions" }));
  await userEvent.click(page.getByRole("menuitem", { name: "Remove" }));
  expect(onSelect).toHaveBeenCalledWith("Remove");
  await expect.element(page.getByRole("menu")).not.toBeInTheDocument();
});

function AccountMenu({ onCheckedChange }: { onCheckedChange: (checked: boolean) => void }) {
  return (
    <Menu
      trigger={<button type="button">Account</button>}
      label="Account"
      items={[{ kind: "toggle", label: "Startup sequence", checked: true, onCheckedChange }]}
    />
  );
}

test("a toggle item is a checked menu checkbox that reports its change", async () => {
  const onCheckedChange = vi.fn<(checked: boolean) => void>();
  renderKit(<AccountMenu onCheckedChange={onCheckedChange} />);
  await userEvent.click(page.getByRole("button", { name: "Account" }));
  const item = page.getByRole("menuitemcheckbox", { name: "Startup sequence" });
  await expect.element(item).toHaveAttribute("aria-checked", "true");
  await userEvent.click(item);
  expect(onCheckedChange).toHaveBeenCalledWith(false);
});
