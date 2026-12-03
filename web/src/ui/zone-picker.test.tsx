import { useState } from "react";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import type { ShellKind } from "./shell-context";
import { ZonePicker } from "./zone-picker";

function Zone({ from }: { from: string }) {
  const [zone, setZone] = useState(from);
  return (
    <>
      <output>Chose {zone === "" ? "the clock" : zone}</output>
      <ZonePicker
        label="Time zone"
        own="Use this Controller's clock (UTC)"
        value={zone}
        disabled={false}
        onChange={setZone}
      />
    </>
  );
}

const search = () => page.getByRole("combobox", { name: "Search the time zones" });

test.each(["desktop", "phone"] satisfies ShellKind[])(
  "in the %s shell a search narrows the zones and the keyboard picks one",
  async (shell) => {
    renderKit(<Zone from="" />, { device: shell });
    await userEvent.click(page.getByRole("button", { name: /^Time zone/u }));
    await userEvent.type(search(), "london");
    await expect.element(page.getByRole("option")).toHaveLength(2);
    await userEvent.keyboard("{ArrowDown}{ArrowDown}{Enter}");
    await expect.element(page.getByText("Chose Europe/London")).toBeInTheDocument();
  },
);

test("the first row clears the zone back to the Controller's clock", async () => {
  renderKit(<Zone from="Europe/London" />);
  await userEvent.click(page.getByRole("button", { name: /^Time zone/u }));
  await userEvent.click(search());
  await userEvent.keyboard("{Home}{Enter}");
  await expect.element(page.getByText("Chose the clock")).toBeInTheDocument();
});
