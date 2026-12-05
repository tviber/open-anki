# Shipped pronunciations

`go run ./tools/ttsgen` fills this directory with the MP3 files for every
reading in the decks that ship with Cadence. The files are embedded in the
binary, so phones can play the built-in decks without reaching Edge TTS.

Do not edit one by hand. Re-run the generator after changing the library; it
only fetches passages that are not cached yet.
