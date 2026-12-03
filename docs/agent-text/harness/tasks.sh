# Sourced. Task definitions: the fix commit to revert and the prompt a user would type.
task_fix() {
  case "$1" in
    mam) echo d2605d46879a5ff86fff815376733e3c022d2a92 ;;
    files) echo b26df009ef6f1718dd2a72b53c5fe4282fd555d4 ;;
  esac
}
task_prompt() {
  case "$1" in
    mam) cat <<'P'
Prowlarr fixed MyAnonamouse searches that fail when a result's title comes back as a JSON number instead of a string (their commit 46c468c, "Fixed: (MyAnonamouse) Parsing results with numeric titles"). Right now one numeric title makes our whole MyAnonamouse search fail to decode. Please port that fix to our MyAnonamouse indexer. There's a Prowlarr checkout at ../prowlarr.
P
    ;;
    files) cat <<'P'
Bug: a file renamed back by a second save can stay at its other name for good. A save with Keep renames `X - 1080p.mkv` to `X - 1080p (extra 1).mkv`. If the next save puts the old name back while the disk queue is still moving the file, the save reports renamed=1 but the bytes never move back. This is why TestRemovingACutWithKeepKeepsItsFileAndAddingItBackRestoresItsName and TestTakingTheTargetsAwayKeepsOrDeletesTheFileAsTheSaveChooses in e2e/targets_test.go sometimes hang for 20 minutes on CI and then pass on a re-run. Please fix it.
P
    ;;
  esac
}
