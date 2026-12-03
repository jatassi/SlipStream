# Sonarr and Radarr parity

S23 (Release parsing and Custom Formats) ports Sonarr's and Radarr's release parser and Custom Formats, so a release reads the way it reads there and a format from TRaSH Guides runs as written. This page lists where SlipStream reads a name differently on purpose and why, and what it leaves out. The v1 features these replace are rows P-071 to P-073, P-128 to P-130, P-262, P-357 and P-358 of [the parity matrix](parity-matrix.md).

## Pins and fixtures

`cmd/arr-sync/pins.json` pins each upstream, and `make arr-sync` regenerates the pattern tables (the `zz_` files), the fixture JSON and the TRaSH snapshot from them. Each package's `upstream.json` maps its Go files to the C# files they port. Every `[TestCase]` row of the ported test files runs through `release.Title` or `release.File`. A row SlipStream reads differently on purpose sits in `<File>.overrides.json` with its reason, and a row not yet passing sits in `<File>.pending.json`, which the test lets only shrink. `internal/formats` compiles every TRaSH format at the pin and runs each against `testdata/titles.txt` under the match limit.

## Deviations

Each row is a place SlipStream reads or decides differently from upstream on purpose. The overrides files hold the reason for each fixture row.

| Deviation | Why |
| --- | --- |
| A name with a source and no resolution reads as that source's lowest Quality, with the resolution unknown. Upstream fills in a default resolution. | S17 (Targets, Profiles and Editions) keeps an unstated fact unknown, so a Target's filters and Custom Formats never test a guess. |
| A name with a resolution and no source keeps the source unknown. Upstream's quality carries the TV source. | The same rule. |
| HD TV in a name with a resolution keeps the source unknown. | Upstream reads HD TV only in a name without a resolution. |
| x264 alone reads as no Quality. Upstream reads it as SDTV. | S17's quality table needs a source or a resolution. |
| Remux below 1080p keeps the Bluray source and the Remux modifier. Upstream drops the modifier. | A format that tests Remux matches it. |
| `.mkv` reads by Sonarr's extension table. Radarr reads it as WEB-DL. | One core parser serves both types and uses one extension table. |
| An HD DVD with a VC-1 stream reads as BR-DISK, as Radarr reads it. Sonarr has no BR-DISK. | Formats that refuse BR-DISK match it. |
| Release groups are read by Radarr's parser and exception list for both types. | It disagrees with Sonarr's fixtures on 10 rows and Sonarr's with Radarr's on 46, and its exception list holds the groups TRaSH's Radarr formats match. |
| Languages are read by Sonarr's tag table for both types. | One table for both types. Radarr's extra tags, such as ES, KOR and VIE, read as no language. |
| Radarr's language test cases read the whole movie name, with its group replaced. | Radarr's test reads the name with `LanguageParser` alone, where SlipStream reads it as `ParseMovieTitle` does. |
| Sonarr's languages are read only from the tokens after the episode number. | As Sonarr's `ParseTitle` does. The fixture reads the whole title. |
| A pasted format's pattern that runs past `timings.formats.match`, 100 ms by default, counts as not matching, and the format shows a warning. SlipStream's fixed parser patterns run with no limit, as upstream's do. | One slow pattern can't stall a search. |
| A pasted format whose kinds don't name its app is refused with `format_app_needed`. | Radarr and Sonarr number sources, resolutions and languages differently. TRaSH's release group formats name neither app. |
| Formats made in SlipStream hold values by name, in SlipStream's own dialect. Pasted ones keep their app's numbers. | A format reads the same in the editor whichever app it came from. |
| A release year may differ from the Work's by "Release year can differ by", one year by default, per Content Type. | Regional release years. |
| Ranking breaks ties after the score by Indexer priority, freeleech, seeders and size, and each Release keeps the step it lost at. | v1's tiebreakers (P-071), with the breakdown an Admin can read. |
| Upgrades by Revision compare within one Quality. Ranking compares Revision across a tier. | The spec's upgrade rule, with Sonarr's ranking. |

## Left out

| Behaviour | Why |
| --- | --- |
| Scene numbering from TheXEM or Sonarr's mappings | TVDB is the numbering authority, and a scene source is a new external boundary. |
| Specials found by episode title | Only `S00Exx` names a special. |
| Usenet protocol ranking | SlipStream has no Usenet. |
| Custom Formats on probe facts | Formats read only what a release says about itself. |
| Exporting formats | No parity row asks for it. S53 (TRaSH Guides import) can add it. |
| Grabbing and importing packs and multi-episode releases | S33 (Import pipeline) and S34 (Automatic search, Backlog search and RSS sync). Packs are read, shown and refused as `covers_more` for now. |
| Air-date and absolute search queries, and propers on final cells | S34 (Automatic search, Backlog search and RSS sync). |
| The Custom Formats, release group and quality naming tokens | S24 (Naming and renaming). |
| Manual search past a soft refusal, overrides and the Blocklist | S32 (Manual search and grab). |
