import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { TargetsAdjustWork } from "../api/gen/model";
import { changeOp, noImpact } from "../test/impact";
import { renderApp } from "../test/render-app";
import { keeper, targetHandlers } from "../test/targets";

const work = (workId: string, title: string): TargetsAdjustWork => ({
  workId,
  title,
  drops: { languages: ["fr"], commentary: 1 },
  adds: ["stereo"],
  lost: false,
  seconds: 600,
  bytes: 2_000_000_000,
});

const adjust = {
  works: [
    work("0199e1f2-7a3b-7c4d-8e5f-0000000000c1", "Heat"),
    work("0199e1f2-7a3b-7c4d-8e5f-0000000000c2", "Ronin"),
  ],
  seconds: 1200,
  bytes: 4_000_000_000,
  nodes: ["Attic"],
  lost: 1,
};

test("a save whose choices change downloaded files adjusts only the picked Works", async () => {
  const op = changeOp("put", `*/api/v1/targets/${keeper.id}`, () => ({ ...noImpact, adjust }), {
    target: keeper,
  });
  renderApp({
    path: `/settings/targets/${keeper.id}`,
    handlers: [...targetHandlers(), op.handler],
  });
  await userEvent.click(page.getByRole("button", { name: "Save", exact: true }));
  const dialog = page.getByRole("dialog", { name: "Adjust existing Works in 2160p HDR" });
  await expect.element(dialog).toMatchTextContent(/drops from 1 Work can.t be brought back/u);
  await userEvent.click(dialog.getByRole("button", { name: "Next" }));
  await userEvent.click(dialog.getByRole("radio", { name: "Choose Works" }));
  await userEvent.click(dialog.getByRole("checkbox", { name: "Ronin" }));
  await userEvent.click(dialog.getByRole("button", { name: "Save and adjust 1 Work" }));
  await expect
    .poll(() => op.sent.at(-1)?.query)
    .toEqual({ unwanted: "delete", confirm: "0", confirmAdjust: "1" });
  expect(op.sent.at(-1)?.body).toEqual(
    expect.objectContaining({ adjust: ["0199e1f2-7a3b-7c4d-8e5f-0000000000c2"] }),
  );
});
