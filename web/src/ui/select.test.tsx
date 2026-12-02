import { useState } from "react";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { Select } from "./select";
import type { ShellKind } from "./shell-context";

const profiles = [
  { value: "any", label: "Any" },
  { value: "hd", label: "HD 1080p" },
  { value: "uhd", label: "Ultra HD" },
] as const;

function Profile() {
  const [value, setValue] = useState<(typeof profiles)[number]["value"]>("any");
  return <Select label="Quality" options={profiles} value={value} onValueChange={setValue} />;
}

test.each(["desktop", "phone"] satisfies ShellKind[])(
  "in the %s shell a select opens its options and picks one from the keyboard",
  async (shell) => {
    renderKit(<Profile />, { device: shell });
    const select = page.getByRole("combobox", { name: "Quality" });
    await expect.element(select).toHaveTextContent("Any");
    await userEvent.tab();
    await userEvent.keyboard("{ArrowDown}");
    const option = page.getByRole("option", { name: "HD 1080p" });
    await expect.element(option).toBeVisible();
    await expect.element(page.getByRole("option", { name: "Any" })).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    await expect.element(option).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    await expect.element(select).toHaveTextContent("HD 1080p");
    await expect.element(option).not.toBeInTheDocument();
  },
);
