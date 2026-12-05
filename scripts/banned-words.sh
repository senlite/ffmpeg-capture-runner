#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Banned-words check. Fails (exit 1) if any tracked file contains a banned
# word, matched case-insensitively. This project is a general video-capture
# runner and must stay free of domain-specific vocabulary.
#
# The patterns below use one bracketed letter per word (for example "m[e]dical")
# so that this file does not match its own patterns and needs no exclusion.
set -u

cd "$(dirname "$0")/.."

PATTERNS=(
  'endo[s]cop'
  'm[e]dical'
  'cl[i]nic'
  'pati[e]nt'
  'hosp[i]tal'
  'dic[o]m'
  'redacted-pattern-1'
  'redacted-pattern-2'
  'custo[m]er'
  'legacy[ _-]*d[b]'
  'legacy[ _-]*data[b]ase'
  'legacy[ _-]*exp[o]rt'
)

REGEX=$(IFS='|'; echo "${PATTERNS[*]}")

if git rev-parse --git-dir >/dev/null 2>&1; then
  mapfile -t FILES < <(git ls-files --cached --others --exclude-standard)
else
  mapfile -t FILES < <(find . -type f -not -path './.git/*' -not -path './tools/ffmpeg/*' | sed 's|^\./||')
fi

hits=0
for f in "${FILES[@]}"; do
  [ -f "$f" ] || continue
  # Check the file name too.
  if printf '%s\n' "$f" | grep -i -E -q -- "$REGEX"; then
    echo "banned word in file name: $f"
    hits=$((hits + 1))
  fi
  if out=$(grep -n -I -i -E -- "$REGEX" "$f" 2>/dev/null); then
    while IFS= read -r line; do
      echo "$f:$line"
      hits=$((hits + 1))
    done <<< "$out"
  fi
done

if [ "$hits" -gt 0 ]; then
  echo "banned-words check FAILED: $hits hit(s)" >&2
  exit 1
fi
echo "banned-words check passed: ${#FILES[@]} files, 0 hits"
