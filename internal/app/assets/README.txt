Cadence Quest mascot assets
===========================
Mascot: Koto, an original chibi study fox.

Requested route: gptfree-pool/gpt-image-2.6-flare via local Magpie.
Status: that route returned HTTP 503 ("GPTFree image backend unavailable").
Fallback generation route: custom/gpt-image-2 via local Magpie.
The final mascot prompt was a polished 2D game illustration of a coral-orange
study fox with a cream muzzle, indigo scarf and golden star pin, transparent
background, no text, no border, no ground shadow.

Files
-----
mascot.png          768x768 transparent idle portrait
mascot-sheet.png    2048x512 atlas, 4 cells of 512x512, horizontal 4x1
mascot-fever.png    1024x1024 transparent excited/FEVER portrait with aura
docs/assets/mascot-preview.png  1200x630 warm documentation preview
docs/assets/mascot-idle.gif      512x512 four-frame looping preview

Sprite sheet layout
-------------------
Cell 0: rest, slight tilt left, y offset -10
Cell 1: bounce up, y offset -20, scale 1.035
Cell 2: peak bounce, y offset -30, scale 1.055, tilt right
Cell 3: settle, y offset -16, scale 1.015

The frames are derived from the same generated portrait so the character stays
consistent. Alpha was recovered from the generated black matte with a luminance
mask, filled silhouette, edge erosion and alpha decontamination.
