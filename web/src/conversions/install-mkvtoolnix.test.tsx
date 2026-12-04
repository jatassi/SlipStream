import { expect, test } from "vitest";
import { page } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { InstallSteps, linuxInstall, mkvtoolnixDownloads } from "./install-mkvtoolnix";

test("a Linux Node gets the distro command and any other the downloads page", async () => {
  renderKit(
    <>
      <InstallSteps node="Den" os="linux" />
      <InstallSteps node="Attic" os="windows" />
      <InstallSteps node="Study" os="darwin" />
    </>,
  );
  await expect.element(page.getByText(linuxInstall, { exact: true })).toBeVisible();
  const links = page.getByRole("link", { name: "MKVToolNix's downloads page" });
  expect(links.all()).toHaveLength(2);
  await expect.element(links.first()).toHaveAttribute("href", mkvtoolnixDownloads);
});
