import { Data } from "../ui/data";
import { Defined, type Term } from "../ui/defined";

export const mkvtoolnixDownloads = "https://mkvtoolnix.download/downloads.html";

export const linuxInstall = "sudo apt install mkvtoolnix";

export const dolbyVision7: Term = {
  word: "Dolby Vision Profile 7",
  definition:
    "The Dolby Vision of UHD Blu-ray discs, which most players can't play. SlipStream converts it to Profile 8.1, which they can.",
};

const downloadNames: Readonly<Record<string, string>> = {
  windows: "Windows",
  darwin: "macOS",
};

/** A Node that lacks MKVToolNix, with its OS when its link is up. */
export type Lacking = { readonly name: string; readonly os: string | undefined };

/** "On Den, run sudo apt install mkvtoolnix.", or "On Attic, install MKVToolNix for Windows." */
function InstallStep({ name, os }: Lacking) {
  if (os === "linux") {
    return (
      <span>
        On {name}, run <Data className="wrap-anywhere text-text select-all">{linuxInstall}</Data>.
      </span>
    );
  }
  const system = os === undefined ? undefined : downloadNames[os];
  return (
    <span>
      On {name}, install{" "}
      <a
        href={mkvtoolnixDownloads}
        target="_blank"
        rel="noreferrer"
        className="text-text underline underline-offset-4"
      >
        MKVToolNix{system === undefined ? "" : ` for ${system}`}
      </a>
      .
    </span>
  );
}

/** Why the Nodes need MKVToolNix, then one install step for each Node. */
export function InstallMKVToolNix({ nodes }: { nodes: readonly Lacking[] }) {
  return (
    <span className="flex flex-col gap-1">
      <span>
        Install MKVToolNix to convert <Defined term={dolbyVision7}>{(word) => word}</Defined>.
      </span>
      {nodes.map((node) => (
        <InstallStep key={node.name} {...node} />
      ))}
    </span>
  );
}
