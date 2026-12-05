#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Banned-words check. Fails (exit 1) if any tracked file contains a banned
# word, matched case-insensitively. This project is a general video-capture
# runner and must stay free of domain-specific vocabulary.
#
# Two lists are checked:
# - the public list below, with one bracketed letter per word (for example
#   "m[e]dical") so that this file does not match its own patterns;
# - an optional private list from the BANNED_WORDS_EXTRA environment variable
#   (one extended regex per line), set from a repository secret in CI. When
#   it is unset or empty, that part is skipped with a notice, unless
#   BANNED_WORDS_REQUIRE_EXTRA is set (CI in this repository sets it), in
#   which case the check fails.
#
# Hits are reported as file:line only. The matched text is never printed.
set -u

cd "$(dirname "$0")/.."

PATTERNS=(
  'endo[s]cop'
  'm[e]dical'
  'cl[i]nic'
  'pati[e]nt'
  'hosp[i]tal'
  'dic[o]m'
  'custo[m]er'
  'legacy[ _-]*d[b]'
  'legacy[ _-]*data[b]ase'
  'legacy[ _-]*exp[o]rt'
)

EXTRA_COUNT=0
if [ -n "${BANNED_WORDS_EXTRA:-}" ]; then
  while IFS= read -r line; do
    line=${line%$'\r'}
    [ -n "$line" ] || continue
    PATTERNS+=("$line")
    EXTRA_COUNT=$((EXTRA_COUNT + 1))
  done <<< "$BANNED_WORDS_EXTRA"
fi
if [ "$EXTRA_COUNT" -eq 0 ]; then
  if [ -n "${BANNED_WORDS_REQUIRE_EXTRA:-}" ]; then
    echo "banned-words check FAILED: BANNED_WORDS_EXTRA is required in this repository's CI but is not set" >&2
    exit 1
  fi
  echo "note: BANNED_WORDS_EXTRA not set; checking the public list only"
fi

REGEX=$(IFS='|'; echo "${PATTERNS[*]}")

if git rev-parse --git-dir >/dev/null 2>&1; then
  mapfile -t FILES < <(git ls-files --cached --others --exclude-standard)
else
  mapfile -t FILES < <(find . -type f -not -path './.git/*' -not -path './tools/ffmpeg/*' | sed 's|^\./||')
fi

hits=0
idx=0
for f in "${FILES[@]}"; do
  idx=$((idx + 1))
  [ -f "$f" ] || continue
  # Check the file name too, without printing it (it may hold the word).
  if printf '%s\n' "$f" | grep -i -E -q -- "$REGEX"; then
    echo "banned word in a file name: entry $idx of the file list"
    hits=$((hits + 1))
  fi
  # cut keeps only the line number, never the text.
  if lines=$(grep -n -I -i -E -- "$REGEX" "$f" 2>/dev/null | cut -d: -f1); then
    for n in $lines; do
      echo "$f:$n"
      hits=$((hits + 1))
    done
  fi
done

if [ "$hits" -gt 0 ]; then
  echo "banned-words check FAILED: $hits hit(s)" >&2
  exit 1
fi
echo "banned-words check passed: ${#FILES[@]} files, 0 hits"
