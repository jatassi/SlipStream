import { type Device, StageCanvas, configureStage } from "@jatassi/kit";

const theme = "dark";

document.documentElement.dataset["theme"] = theme;
configureStage({ theme });

/**
 * Lays the app out for one device whatever the window's width, or, with
 * undefined, for the width again. Tests render a phone or a desktop with it.
 */
export function forceDevice(device: Device | undefined) {
  configureStage({ theme, overrides: device === undefined ? {} : { device } });
  if (device === undefined) {
    delete document.documentElement.dataset["device"];
  } else {
    document.documentElement.dataset["device"] = device;
  }
}

/**
 * The kit's colour field behind the app. It sits in a stacking context under
 * the page, so the page and every popup portalled into body paint over it.
 */
export function Stage() {
  return (
    <div aria-hidden="true" className="pointer-events-none fixed inset-0 -z-10">
      <StageCanvas />
    </div>
  );
}
