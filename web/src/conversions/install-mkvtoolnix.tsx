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

const command = "font-mono text-small wrap-anywhere text-text select-all";

/** "Install MKVToolNix to convert Dolby Vision Profile 7 on this Node." */
export function InstallLead({ node = "this Node" }: { node?: string }) {
  return (
    <>
      Install MKVToolNix to convert <Defined term={dolbyVision7}>{(word) => word}</Defined> on{" "}
      {node}.
    </>
  );
}

/**
 * How to install MKVToolNix on a Node of this OS: the distro command on Linux,
 * else MKVToolNix's downloads page. The Node finds it when SlipStream restarts.
 */
export function InstallSteps({ node, os }: { node: string; os: string | undefined }) {
  const restart = `Then restart SlipStream on ${node}.`;
  if (os === "linux") {
    return (
      <span className="flex flex-col gap-1">
        <span>On {node}, run:</span>
        <code className={command}>{linuxInstall}</code>
        <span>{restart}</span>
      </span>
    );
  }
  const name = os === undefined ? undefined : downloadNames[os];
  return (
    <span>
      Download MKVToolNix{name === undefined ? "" : ` for ${name}`} from{" "}
      <a
        href={mkvtoolnixDownloads}
        target="_blank"
        rel="noreferrer"
        className="text-text underline underline-offset-4"
      >
        MKVToolNix&apos;s downloads page
      </a>{" "}
      and install it on {node}. {restart}
    </span>
  );
}
