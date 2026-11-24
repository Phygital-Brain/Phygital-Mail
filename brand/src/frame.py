#!/usr/bin/env python3
"""Frames the raw window captures in brand/shots/ for the docs: the same night
ground, the same margin on every side, rounded window corners, no shadow.
Writes docs/images/<name>.png. Usage: python3 brand/src/frame.py"""
import os
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
SHOTS = os.path.join(HERE, "..", "shots")
OUT = os.path.join(HERE, "..", "..", "docs", "images")
GROUND = (11, 13, 18)  # #0B0D12, the Phygital night
PAD = 64               # equal margin on all four sides
RADIUS = 14            # the macOS window corner

for f in sorted(os.listdir(SHOTS)):
    if not f.endswith(".png"):
        continue
    shot = Image.open(os.path.join(SHOTS, f)).convert("RGB")
    w, h = shot.size
    mask = Image.new("L", (w, h), 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, w - 1, h - 1), RADIUS, fill=255)
    canvas = Image.new("RGB", (w + 2 * PAD, h + 2 * PAD), GROUND)
    canvas.paste(shot, (PAD, PAD), mask)
    canvas.save(os.path.join(OUT, f), optimize=True)
    print("framed", f, canvas.size)
