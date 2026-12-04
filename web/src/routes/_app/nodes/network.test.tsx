import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { homeId } from "../../../test/nodes";
import type { ReachabilityNodeNetwork, SettingField } from "../../../api/gen/model";
import { addressFlags } from "../../../remote-access/words";
import { homeNetwork, networkServer } from "../../../test/remote-access";
import { renderApp } from "../../../test/render-app";

test("a Node's Network section turns on Open router ports automatically for that Node", async () => {
  const server = networkServer();
  renderApp({ path: `/nodes/${homeId}/network`, handlers: server.handlers });
  await expect
    .element(page.getByRole("navigation", { name: "home" }).getByRole("link", { name: "Network" }))
    .toHaveAttribute("aria-current", "page");
  await expect.element(page.getByText(homeNetwork.line)).toBeVisible();
  await userEvent.click(page.getByRole("switch", { name: "Open router ports automatically" }));
  await expect.poll(() => server.sent).toEqual([{ values: { "reachability.mapPorts": true } }]);
});

test("an offline Node's Network section says its network is from when it was last online", async () => {
  renderApp({
    path: `/nodes/${homeId}/network`,
    handlers: networkServer({ ...homeNetwork, now: false }).handlers,
  });
  await expect.element(page.getByText(/^home is offline\./u)).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Details" }));
  await expect.element(page.getByText("192.168.1.20/24")).toBeVisible();
});

const description = "SlipStream requests the ports each direct route needs from the router.";
const picked6 = "Empty uses 2001:db8:1::20, which SlipStream picked.";

const about = { source: "database", applies: "live", pendingRestart: false } as const;

const ipv6Settings: SettingField[] = [
  {
    ...about,
    kind: "switch",
    key: "reachability.mapPorts",
    label: "Open router ports automatically",
    description,
    value: false,
    running: false,
    default: false,
    isDefault: true,
  },
  {
    ...about,
    kind: "ip",
    key: "reachability.stableIPv6",
    label: "Stable IPv6 address",
    family: "ipv6",
    value: null,
    running: null,
    default: null,
    isDefault: true,
  },
];

const ipv6Network: ReachabilityNodeNetwork = {
  ...homeNetwork,
  picked6,
  interfaces: [
    {
      name: "eth0",
      tunnel: false,
      addresses: [
        { value: "2001:db8:1::20/64", temporary: false, deprecated: false },
        { value: "2001:db8:1::abcd/64", temporary: true, deprecated: false },
      ],
    },
  ],
  gateway: { address: "192.168.1.1", address6: "fe80::1", protocols6: ["pcp"] },
  mappings: [
    { family: "ipv4", external: 32400, internal: 32400, permanent: false, expires: null },
    {
      family: "ipv6",
      addr: "2001:db8:1::20",
      external: 32400,
      internal: 32400,
      permanent: false,
      expires: null,
    },
  ],
};

test("an IPv6 Node's Network section lists its pinholes, marks its temporary addresses and names its pick", async () => {
  renderApp({
    path: `/nodes/${homeId}/network`,
    handlers: [
      http.get("*/api/v1/remote-access/nodes/:id/settings", () =>
        HttpResponse.json({ settings: ipv6Settings }),
      ),
      ...networkServer(ipv6Network).handlers,
    ],
  });
  await expect.element(page.getByText(description)).toBeVisible();
  await expect.element(page.getByText(picked6)).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Details" }));
  await expect.element(page.getByText("Port 32400 over IPv4")).toBeVisible();
  await expect.element(page.getByText("Port 32400 over IPv6")).toBeVisible();
  await expect.element(page.getByText("2001:db8:1::20", { exact: true })).toBeVisible();
  await expect.element(page.getByText("fe80::1")).toBeVisible();
  await expect
    .element(page.getByRole("button", { name: addressFlags.temporary.word }))
    .toHaveAccessibleDescription(addressFlags.temporary.definition);
  await expect
    .element(page.getByRole("button", { name: addressFlags.deprecated.word }))
    .not.toBeInTheDocument();
});
