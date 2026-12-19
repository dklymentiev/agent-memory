#!/bin/bash
# Run a built agent-memory the way a new user does, in an empty home folder.
# Usage: scripts/smoke.sh <path-to-binary>
set -euo pipefail
bin=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
home=$(mktemp -d)
export HOME="$home" USERPROFILE="$home"
cd "$home"

"$bin" --version
"$bin" add "We ship releases on Tuesdays" -t type:decision
"$bin" search "releases" | grep "Tuesdays"
"$bin" embeddings enable --local
"$bin" add "The cat sleeps on the warm windowsill" -t type:note
# No word in common with the text: only embeddings can find it.
"$bin" search "where does our pet nap" --semantic | grep "windowsill"
echo "smoke: ok"
