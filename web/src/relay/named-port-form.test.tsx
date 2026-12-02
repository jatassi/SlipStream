import { expect, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ReachabilityPortChange } from "../api/gen/model";
import { renderKit } from "../test/render-kit";
import { SubmitButton } from "../ui/form";
import { NamedPortForm } from "./named-port-form";

const nas = { id: "0199f3c0-4444-7000-8000-000000000001", name: "nas" };

type Row = {
  readonly publicPort: string;
  readonly local: string;
  readonly invalid: "Public port" | "Local address" | undefined;
  readonly sent?: ReachabilityPortChange;
};

test.each<Row>([
  { publicPort: "", local: "", invalid: "Public port" },
  { publicPort: "0", local: "", invalid: "Public port" },
  { publicPort: "65536", local: "", invalid: "Public port" },
  { publicPort: "25565", local: "nas", invalid: "Local address" },
  {
    publicPort: "25565",
    local: "",
    invalid: undefined,
    sent: { transport: "tcp", publicPort: 25_565, target: nas.id },
  },
  {
    publicPort: " 27015 ",
    local: "[fd00::5]:27016",
    invalid: undefined,
    sent: { transport: "tcp", publicPort: 27_015, target: nas.id, local: "[fd00::5]:27016" },
  },
])("public port $publicPort with local $local", async ({ publicPort, local, invalid, sent }) => {
  const save = vi.fn<(port: ReachabilityPortChange) => Promise<unknown>>(() => Promise.resolve());
  renderKit(<NamedPortForm nodes={[nas]} save={save} actions={<SubmitButton label="Save" />} />);
  if (publicPort !== "") {
    await userEvent.fill(page.getByRole("textbox", { name: "Public port" }), publicPort);
  }
  if (local !== "") {
    await userEvent.fill(page.getByRole("textbox", { name: "Local address" }), local);
  }
  await userEvent.click(page.getByRole("button", { name: "Save" }));
  if (invalid === undefined) {
    await vi.waitFor(() => {
      expect(save).toHaveBeenCalledWith(sent);
    });
    return;
  }
  await expect
    .element(page.getByRole("textbox", { name: invalid }))
    .toHaveAttribute("aria-invalid", "true");
  expect(save).not.toHaveBeenCalled();
});
