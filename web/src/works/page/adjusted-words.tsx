import { Fragment, type ReactNode } from "react";

import type {
  ConversionsDid,
  ConversionsDidStaysItem,
  TargetsAdjustDrops,
  TargetsAdjustWorkAddsItem,
} from "../../api/gen/model";
import { dolbyVision7 } from "../../conversions/install-mkvtoolnix";
import { listed } from "../../targets/words";
import { Defined, type Term } from "../../ui/defined";

export const dolbyDigital: Term = {
  word: "Dolby Digital",
  definition:
    "A surround sound format, also called AC-3, that almost every TV and player can play.",
};

export const dolbyDigitalPlus: Term = {
  word: "Dolby Digital Plus",
  definition: "A newer Dolby Digital format, also called E-AC-3, that most players can play.",
};

const trueHD: Term = {
  word: "TrueHD",
  definition: "Dolby's lossless surround sound format on Blu-ray discs, which many TVs can't play.",
};

const dts: Term = {
  word: "DTS",
  definition: "A surround sound format on Blu-ray discs, which many TVs can't play.",
};

const profile81: Term = {
  word: "Profile 8.1",
  definition: "The Dolby Vision that most players can show, with HDR10 for players that can't.",
};

export const term = (defined: Term) => <Defined term={defined}>{(word) => word}</Defined>;

const languageNames = new Intl.DisplayNames(["en"], { type: "language" });

/** Parts joined as "a, b and c", each part a word or a defined term. */
function joined(parts: readonly ReactNode[], last = " and "): ReactNode {
  return parts.map((part, index) => (
    // oxlint-disable-next-line react/no-array-index-key -- the parts come in one fixed order
    <Fragment key={index}>
      {index > 0 && (index === parts.length - 1 ? last : ", ")}
      {part}
    </Fragment>
  ));
}

const addedTracks: { readonly [A in TargetsAdjustWorkAddsItem]: ReactNode } = {
  stereo: "stereo",
  ac3: <>5.1 {term(dolbyDigital)}</>,
};

/** "Drops French, German and 2 commentary tracks. Adds stereo.", what adjusting a Work's file changes. */
export function changesWords(
  drops: TargetsAdjustDrops,
  adds: readonly TargetsAdjustWorkAddsItem[],
) {
  const dropped = [
    ...drops.languages.map((code) => languageNames.of(code) ?? code),
    ...(drops.commentary === 0
      ? []
      : [drops.commentary === 1 ? "a commentary track" : `${drops.commentary} commentary tracks`]),
  ];
  return (
    <>
      {dropped.length > 0 && <>Drops {listed(dropped)}. </>}
      {adds.length > 0 && <>Adds {joined(adds.map((add) => addedTracks[add]))}.</>}
    </>
  );
}

/** "Adjusted after download: container changed to MP4, commentary dropped, stereo track added." */
export function DidWords({ did }: { did: ConversionsDid }) {
  const languages = did.droppedLanguages.map((code) => languageNames.of(code) ?? code);
  const parts: ReactNode[] = [
    ...(did.containerChanged ? [`container changed to ${did.container.toUpperCase()}`] : []),
    ...(languages.length === 0 ? [] : [`${listed(languages)} audio dropped`]),
    ...(did.droppedCommentary === 0
      ? []
      : [
          did.droppedCommentary === 1
            ? "commentary dropped"
            : `${did.droppedCommentary} commentary tracks dropped`,
        ]),
    ...did.added.map((add) => <>{addedTracks[add]} track added</>),
    ...(did.dolbyVision
      ? [
          <>
            {term(dolbyVision7)} converted to {term(profile81)}
          </>,
        ]
      : []),
  ];
  return parts.length === 0 ? (
    "Adjusted after download."
  ) : (
    <>Adjusted after download: {joined(parts, ", ")}.</>
  );
}

const kept: { readonly [S in ConversionsDidStaysItem]: ReactNode } = {
  truehd: <>{term(trueHD)} audio</>,
  dts: <>{term(dts)} audio</>,
  picture_subtitles: "picture subtitles",
  dolby_vision_7: term(dolbyVision7),
  attachments: "attachments",
};

/** "This file stays MKV and keeps its TrueHD audio.", for a file MP4 couldn't hold. */
export function StaysWords({ did }: { did: ConversionsDid }) {
  return <>This file stays MKV and keeps its {joined(did.stays.map((stay) => kept[stay]))}.</>;
}
