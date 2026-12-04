import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { TargetsTarget } from "../api/gen/model";
import { linuxInstall } from "../conversions/install-mkvtoolnix";
import { renderApp } from "../test/render-app";
import { keeper, noStepsView, targetHandlers } from "../test/targets";

const lacking: TargetsTarget = {
  ...keeper,
  stepsView: { ...noStepsView, mkvmergeMissing: [{ nodeId: "n1", name: "Den", os: "linux" }] },
};

test("turning on the Profile 7 conversion while a converting Node lacks MKVToolNix prompts its install there", async () => {
  renderApp({
    path: `/settings/targets/${keeper.id}`,
    handlers: [
      ...targetHandlers([lacking]),
      http.get(`*/api/v1/targets/${keeper.id}`, () => HttpResponse.json(lacking)),
    ],
  });
  const install = page.getByText(/^Install MKVToolNix to convert /u);
  await userEvent.click(
    page.getByRole("switch", { name: "Convert Dolby Vision Profile 7 to Profile 8.1" }),
  );
  await expect.element(install).toBeVisible();
  await expect.element(page.getByText(/\bDen\b/u).first()).toBeVisible();
  await expect.element(page.getByText(linuxInstall)).toBeVisible();
  await userEvent.click(
    page.getByRole("switch", { name: "Convert Dolby Vision Profile 7 to Profile 8.1" }),
  );
  await expect.element(install).not.toBeInTheDocument();
});
