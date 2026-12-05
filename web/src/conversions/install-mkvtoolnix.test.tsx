import { expect, test } from "vitest";
import { page } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { InstallMKVToolNix, linuxInstall, mkvtoolnixDownloads } from "./install-mkvtoolnix";

test("a Linux Node gets the distro command and any other the downloads page for its OS", async () => {
  renderKit(
    <InstallMKVToolNix
      nodes={[
        { name: "Den", os: "linux" },
        { name: "Attic", os: "windows" },
        { name: "Study", os: "darwin" },
      ]}
    />,
  );
  await expect.element(page.getByText(linuxInstall, { exact: true })).toBeVisible();
  await Promise.all(
    ["MKVToolNix for Windows", "MKVToolNix for macOS"].map((name) =>
      expect
        .element(page.getByRole("link", { name, exact: true }))
        .toHaveAttribute("href", mkvtoolnixDownloads),
    ),
  );
});
