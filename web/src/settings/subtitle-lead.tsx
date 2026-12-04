import { Link } from "@tanstack/react-router";

import type {
  SubtitlesProfileLanguages,
  SubtitlesProvider,
  SubtitlesSubtitleSettings,
  WorksContentType,
} from "../api/gen/model";
import { scansLeft } from "../subtitles/scan-words";
import { leadOf, wantPhrase } from "../subtitles/settings-words";
import { Button } from "../ui/button";
import { List, ListRow } from "../ui/list";

const primaryLink =
  "inline-flex h-(--control-height) items-center rounded-pill bg-ink px-3.5 text-body font-title text-on-ink";

/** The lead's words, with the missing subtitles' count linking to the Library filtered to them. */
function MissingLinked({ text, missing }: { text: string; missing: string | undefined }) {
  const at = missing === undefined ? -1 : text.indexOf(missing);
  if (missing === undefined || at < 0) {
    return text;
  }
  return (
    <>
      {text.slice(0, at)}
      <Link to="/library" search={{ subtitles: "missing" }} className="underline">
        {missing}
      </Link>
      {text.slice(at + missing.length)}
    </>
  );
}

/** What holds first, each Storage Node's scans left once ready, then the Admin's next step. */
export function Lead({
  settings: { lead, profiles },
  providers,
  types,
  openKey,
}: {
  settings: SubtitlesSubtitleSettings;
  providers: readonly SubtitlesProvider[];
  types: readonly WorksContentType[];
  openKey: (provider: SubtitlesProvider) => void;
}) {
  const { sentences, missing, next } = leadOf(lead, profiles.length, providers, types);
  const scans = lead.kind === "ready" ? lead.scans : [];
  return (
    <div className="flex flex-col items-start gap-3">
      <p className="text-text">
        <MissingLinked text={sentences.join(" ")} missing={missing} />
      </p>
      {scans.length > 0 && (
        <ul aria-label="Audio scans left" className="flex flex-col gap-1 text-muted">
          {scans.map((scan) => (
            <li key={scan.nodeId}>{scansLeft(scan.name, scan.left)}</li>
          ))}
        </ul>
      )}
      {next === "profiles" && (
        <Link to="/settings/$section" params={{ section: "profiles" }} className={primaryLink}>
          Open Profiles
        </Link>
      )}
      {typeof next === "object" && (
        <Button
          look="primary"
          onClick={() => {
            openKey(next);
          }}
        >
          {`Add ${next.name} key`}
        </Button>
      )}
    </div>
  );
}

/** Each Profile with a subtitle language, its languages read-only, linking to its editor. */
export function ProfileRows({ profiles }: { profiles: readonly SubtitlesProfileLanguages[] }) {
  return (
    <List label="Profiles with subtitle languages">
      {profiles.map((profile) => (
        <ListRow
          key={profile.id}
          title={profile.name}
          detail={
            <span className="flex flex-col text-small text-muted">
              {profile.languages.map((want) => (
                <span key={`${want.language}-${String(want.forced)}`}>{wantPhrase(want)}</span>
              ))}
            </span>
          }
          render={<Link to="/settings/profiles/$profileId" params={{ profileId: profile.id }} />}
        />
      ))}
    </List>
  );
}
