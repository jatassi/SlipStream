#!/usr/bin/env bash
# cleanclaude.sh <args...>: claude with no account memory, plugins or session env.
P=$(echo "$PATH" | tr ':' '\n' | grep -v '^/root/.claude' | paste -sd:)
cfg=$(mktemp -d /srv/judge-cfg.XXXXXX)
exec env -i PATH="$P" HOME=/root LANG=C.UTF-8 https_proxy="$https_proxy" HTTPS_PROXY="$HTTPS_PROXY" \
  no_proxy="$no_proxy" NO_PROXY="$NO_PROXY" NODE_EXTRA_CA_CERTS="$NODE_EXTRA_CA_CERTS" SSL_CERT_FILE="$SSL_CERT_FILE" \
  CLAUDE_CONFIG_DIR="$cfg" claude "$@"
