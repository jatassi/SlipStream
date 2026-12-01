import { expect, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { ConfirmDialog } from "./confirm-dialog";

test.each([
  ["", false],
  ["2.4", false],
  ["v2.4.0", false],
  ["2.4.0 ", false],
  ["2.4.00", false],
  ["2.4.0", true],
])("typing %j enables the confirm: %s", async (typed, enabled) => {
  renderKit(
    <ConfirmDialog
      title="Roll back to 2.4.0?"
      confirmLabel="Roll back"
      typed={{ label: "Type 2.4.0 to confirm", value: "2.4.0" }}
      open
      onOpenChange={vi.fn<(open: boolean) => void>()}
      onConfirm={vi.fn()}
    />,
  );
  const dialog = page.getByRole("dialog", { name: "Roll back to 2.4.0?" });
  const field = dialog.getByRole("textbox", { name: "Type 2.4.0 to confirm" });
  if (typed !== "") {
    await userEvent.fill(field, typed);
  }
  const confirm = dialog.getByRole("button", { name: "Roll back" });
  await (enabled ? expect.element(confirm).toBeEnabled() : expect.element(confirm).toBeDisabled());
});
