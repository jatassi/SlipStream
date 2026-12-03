#!/usr/bin/env bash
# run.sh <task> <id>: one candidate, isolated. The candidate sees its own
# tree at /work and nothing of /srv, /home/user, /mnt/project-files,
# /root/.claude or the host /tmp.
set -uo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/tasks.sh"
task=$1 id=$2
prompt=$(task_prompt "$task")
out=/srv/out/$id
mkdir -p "$out"
start=$(date +%s)
P=$(echo "$PATH" | tr ':' '\n' | grep -v '^/root/.claude' | paste -sd:)
unshare --mount --map-root-user env -i PATH="$P" HOME=/root LANG=C.UTF-8 \
  https_proxy="$https_proxy" HTTPS_PROXY="$HTTPS_PROXY" no_proxy="$no_proxy" NO_PROXY="$NO_PROXY" \
  NODE_EXTRA_CA_CERTS="$NODE_EXTRA_CA_CERTS" SSL_CERT_FILE="$SSL_CERT_FILE" GIT_SSL_CAINFO="$GIT_SSL_CAINFO" \
  CLAUDE_CONFIG_DIR=/work/.config/claude TMPDIR=/work/.tmp PROMPT="$prompt" ID="$id" \
  bash -c '
    set -e
    mount --bind /srv/w/$ID /work
    for d in /srv /home/user /mnt/project-files /root/.claude /tmp; do mount -t tmpfs none $d; done
    cd /work/SlipStream
    exec timeout 5400 claude -p "$PROMPT" --model claude-opus-5-5 \
      --allowedTools "Bash Read Edit Write Glob Grep Skill Agent Task TodoWrite WebFetch WebSearch NotebookEdit" \
      --output-format stream-json --verbose
  ' > "$out/stream.jsonl" 2> "$out/stderr.txt"
echo "exit=$? seconds=$(( $(date +%s) - start ))" > "$out/run.txt"
cp -r /srv/w/$id/.config/claude/projects "$out/transcripts" 2>/dev/null || true
