import { useRouter } from "@tanstack/react-router";

import type { IdentitySettings, IdentitySettingsPatch } from "../api/gen/model";
import {
  updateIdentitySettings,
  useGetIdentitySettingsSuspense,
} from "../api/gen/query/identity/identity";
import { Details } from "../ui/details";
import { Tray } from "../ui/tray";
import { SettingField, SettingGroup } from "../ui/setting-field";

type Key = keyof IdentitySettings & keyof IdentitySettingsPatch;

const groups: readonly {
  readonly title: string;
  readonly keys: readonly Key[];
  readonly details?: Key;
}[] = [
  { title: "Wrong PINs", keys: ["pinWaitAfter", "pinWait", "pinOffAfter"] },
  {
    title: "Failed sign-ins from one IP address",
    keys: ["addressFailures", "addressWindow"],
    details: "ipv6Prefix",
  },
  { title: "Sessions and confirmation", keys: ["sessionLifetime", "reconfirmWindow"] },
  {
    title: "Link lifetimes",
    keys: ["signupLinkLifetime", "resetLinkLifetime", "emailLinkLifetime"],
  },
];

const meanings: Partial<Record<Key, string>> = {
  ipv6Prefix:
    "Sign-in attempts from addresses that share this IPv6 prefix count as one device. /64 is one home network.",
};

export function SignInSection() {
  const settings = useGetIdentitySettingsSuspense().data;
  const router = useRouter();
  const save = async (key: Key, value: number | null) => {
    await updateIdentitySettings({ [key]: value });
    await router.invalidate();
  };
  const field = (key: Key) => (
    <div key={key} className="flex flex-col gap-1">
      <SettingField field={settings[key]} onSave={(value) => save(key, value)} />
      {meanings[key] !== undefined && <p className="text-small text-muted">{meanings[key]}</p>}
    </div>
  );
  return groups.map(({ title, keys, details }) => (
    <Tray key={title} title={title}>
      <div className="flex flex-col gap-5">
        <SettingGroup>{keys.map((key) => field(key))}</SettingGroup>
        {details !== undefined && (
          <Details fields>
            <div className="mt-2 flex w-full flex-col gap-4">
              <SettingGroup>{field(details)}</SettingGroup>
            </div>
          </Details>
        )}
      </div>
    </Tray>
  ));
}
