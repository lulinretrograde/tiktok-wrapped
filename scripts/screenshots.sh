#!/usr/bin/env bash
# Regenerate the README screenshots from the synthetic sample export.
# Requires freeze: brew install charmbracelet/tap/freeze
set -euo pipefail
cd "$(dirname "$0")/.."

go build -o tiktok-wrapped .
mkdir -p docs/screenshots
rm -f docs/screenshots/*.png

for n in 1 2 3 4 5 8 9 12; do
  CLICOLOR_FORCE=1 COLORTERM=truecolor ./tiktok-wrapped -print -slide "$n" testdata/sample_export.json |
    sed '$d' |
    freeze --language ansi --window --background "#121218" --padding 20,40 --margin 0 \
      --border.radius 10 --font.size 14 --line-height 1.25 \
      -o "docs/screenshots/slide-$n.png" >/dev/null
  echo "docs/screenshots/slide-$n.png"
done
