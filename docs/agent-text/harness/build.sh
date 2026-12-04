#!/usr/bin/env bash
# build.sh <base-commit> <cond A|B|C> <task> <id>
# Makes /srv/w/<id>/SlipStream: the base tree, shaped to the condition, with
# the task's fix reverted, as a fresh one-commit repo with no history.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/tasks.sh"
base=$1 cond=$2 task=$3 id=$4
src=/home/user/SlipStream
root=/srv/w/$id
rm -rf "$root"; mkdir -p "$root/SlipStream" "$root/.tmp" "$root/.config"
git -C "$src" archive "$base" | tar -x -C "$root/SlipStream"
rm -rf "$root/SlipStream/docs/agent-text"
fix=$(task_fix "$task")
git -C "$src" diff "$fix" "$fix^" | git -C "$root/SlipStream" apply
python3 "$HERE/condition.py" "$cond" "$root/SlipStream"
cd "$root/SlipStream"
git init -q -b main
git -c user.name=SlipStream -c user.email=dev@localhost add -A
git -c user.name=SlipStream -c user.email=dev@localhost commit -q -m "Initial import"
git config user.name SlipStream; git config user.email dev@localhost
cp -al "$src/web/node_modules" web/node_modules
if [ "$task" = mam ]; then
  git clone -q --no-checkout /srv/prowlarr-full "$root/prowlarr"
  git -C "$root/prowlarr" remote set-url origin https://github.com/Prowlarr/Prowlarr
fi
echo "$cond $task" > /srv/out/$id.meta
