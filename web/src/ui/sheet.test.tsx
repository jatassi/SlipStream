import { Settings01Icon } from "@hugeicons/core-free-icons";
import { expect, test, vi } from "vitest";
import { page, userEvent } from "vitest/browser";

import { renderKit } from "../test/render-kit";
import { Sheet, SheetCancel, SheetGroup, SheetItem } from "./sheet";

const navRows = ["Nodes", "Settings", "System"];
const ignore = () => {};

function MoreSheet({
  rows = navRows,
  onChoose = ignore,
}: {
  rows?: string[];
  onChoose?: (row: string) => void;
}) {
  return (
    <Sheet trigger={<button type="button">More</button>} label="More">
      <SheetGroup>
        {rows.map((row) => (
          <SheetItem
            key={row}
            icon={Settings01Icon}
            trailing={row === "Nodes" ? <span>3</span> : undefined}
            onClick={() => {
              onChoose(row);
            }}
          >
            {row}
          </SheetItem>
        ))}
      </SheetGroup>
      <SheetCancel />
    </Sheet>
  );
}

async function openMore() {
  await userEvent.click(page.getByRole("button", { name: "More" }));
  const sheet = page.getByRole("dialog", { name: "More" });
  await expect.element(sheet).toBeVisible();
  return sheet;
}

test("choosing a row runs it and closes the sheet, and Cancel closes it", async () => {
  const onChoose = vi.fn<(row: string) => void>();
  renderKit(<MoreSheet onChoose={onChoose} />, { shell: "phone" });
  let sheet = await openMore();
  await userEvent.click(sheet.getByRole("button", { name: "System" }));
  expect(onChoose).toHaveBeenCalledWith("System");
  await expect.element(sheet).not.toBeInTheDocument();

  sheet = await openMore();
  await userEvent.click(sheet.getByRole("button", { name: "Cancel" }));
  await expect.element(sheet).not.toBeInTheDocument();
  expect(onChoose).toHaveBeenCalledTimes(1);
});
