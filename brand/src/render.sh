#!/bin/sh
# Renders brand/src/out/*.html to docs/images/*.png at 2x with Brave headless.
set -e
cd "$(dirname "$0")"
python3 make-diagrams.py
BRAVE="/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
for f in out/*.html; do
  n=$(basename "$f" .html)
  size=$(grep -o "<!--size [0-9,]*" "$f" | cut -d" " -f2)
  "$BRAVE" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=2 \
    --window-size=$size --virtual-time-budget=4000 \
    --screenshot="$PWD/../../docs/images/$n.png" "file://$PWD/$f" >/dev/null 2>&1
done
sips -z 640 1280 ../../docs/images/social-preview.png >/dev/null 2>&1 && mkdir -p ../png && mv ../../docs/images/social-preview.png ../png/social-preview.png
ls -la ../../docs/images
