import { folderKind } from "../folders/setting-folder";
import { addressKind, listenKind } from "./setting-address";
import { countKind, durationKind } from "./setting-amounts";
import type { Kind, SettingKind } from "./setting-kind";
import { limitKind } from "./setting-limit";
import { listKind } from "./setting-list";
import { choiceKind, switchKind, windowKind } from "./setting-picks";
import { rateKind } from "./setting-rate";
import { sizeKind } from "./setting-size";
import { spaceKind } from "./setting-space";
// oxlint-disable-next-line import/max-dependencies -- the registry imports each kind of setting control once
import { fileKind, ipKind, templateKind } from "./setting-template";
import { zoneKind } from "./zone-picker";

export const kinds: { readonly [K in SettingKind]: Kind<K> } = {
  duration: durationKind,
  count: countKind,
  choice: choiceKind,
  window: windowKind,
  listen: listenKind,
  switch: switchKind,
  rate: rateKind,
  address: addressKind,
  folder: folderKind,
  file: fileKind,
  space: spaceKind,
  template: templateKind,
  list: listKind,
  size: sizeKind,
  ip: ipKind,
  limit: limitKind,
  zone: zoneKind,
};
