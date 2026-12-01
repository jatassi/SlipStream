import { type Device, phoneQuery, useEnv } from "@jatassi/kit";

export type ShellKind = Device;

/** The shell the kit lays out for: phone at 720px and below, desktop above. */
export const useShell = (): ShellKind => useEnv().device;

/** The media query behind the phone shell, for code that runs outside React. */
export { phoneQuery };
