# Cadence

A modern flashcard app for macOS, Windows, Linux and iOS, written in Go.
Desktop builds use no cgo; the iOS target is newer and must be built and
verified on macOS with Xcode.
The shell — deck tree, browser, statistics, settings — is drawn by
[MyGo](https://mygo.run/) on the GPU; the card faces are rendered by the
system's web view, so Markdown, HTML, code, formulas and clozes all look the
way they should. Scheduling is [FSRS-5](https://github.com/open-spaced-repetition).

AI is optional, and it needs no second runtime: the providers, the streaming and
the prompts all live in the same Go process. With no key configured the app is
exactly the flashcard app it was.

```
go tool mygo dev               # develop, with live reload
go tool mygo build             # package for this machine
go tool mygo build -skip-installer   # without downloading NSIS for the installer
go test ./...                  # unit tests
```

The first launch creates the demo decks and the library that ships with the
app — **日语入门** (444 cards), **唱歌技巧** (82) and **学习资源** (28) — so a
learner can start reviewing Japanese or singing technique straight away. See
[docs/RESOURCES.md](docs/RESOURCES.md) for where that content comes from and
how it was verified.

## Phone and iOS

The desktop shell has a compact phone layout: below 960 logical pixels the
sidebar becomes a five-tab bottom bar, screens stack vertically, and controls
grow to touch-sized targets. Render both layouts locally (PowerShell):

```powershell
$env:PREVIEW = "1"; go test ./internal/app -run '^TestPreview$'
```

The screenshots go to `internal/app/testdata/`: the desktop files are
`*.png`, and the phone files are `mobile-390-*.png` and `mobile-320-*.png`.
On macOS or Linux, `PREVIEW=1 go test ./internal/app -run '^TestPreview$'`
does the same.

iOS is a MyGo target, not an App Store release. Building it needs macOS with
Xcode and its iOS SDK:

```sh
go tool mygo dev -platform ios             # booted iOS simulator
go tool mygo build -platform ios/simulator # simulator .app
go tool mygo build -platform ios           # signed device .ipa
```

For the first device build, sign in to Apple Developer in Xcode, create a
provisioning profile for `com.cadence.flashcards`, and add your team ID as
`ios.team` in `mygo.json` (or identify a profile with
`ios.provisioningProfile`). `ios.distribution` defaults to `app-store`; use
`development` for a development-signed build. Do not commit certificates or
profiles.

`mygo.json` sets iOS 17.0 as the minimum, keeps the iPhone UI portrait, and
uses the light theme's `#ffffff` paper background for the launch screen. In
MyGo 0.10.0, `ios.orientations` applies to iPhones; its schema gives iPads all
orientations. A Windows machine can preview both layouts and build the desktop
app, but it cannot run an iOS build or install on a device. Build and test the
iOS target on a Mac; App Store upload is a separate, unperformed step.

## Keyboard

| Key | Action |
| --- | --- |
| `Space` / `Enter` | show the answer |
| `1` `2` `3` `4` | again / hard / good / easy |
| `R` | play the card's sound again |
| `L` | loop the card's sound until the next card |
| `Q` | open Cadence Quest |
| `U`, `⌘Z` | undo the last answer |
| `E` | edit the current card |
| `⌘K` | search every card |

The review keys work whether the native interface has the keyboard or the card
page does: the page forwards the keys it receives through the same narrow
channel it uses to ask for audio.

## Japanese, and any language with readings

Two bracket notations are understood in any note, and rewritten before
Markdown runs:

| Written | Shown |
| --- | --- |
| `漢字[かんじ]` | the reading above the kanji (furigana) |
| `がっこう[0]` | the word, its pitch accent number and a pitch contour |
| `学校[がっこう\|0]` | both at once |
| `食べる[たべる\|2]` | the okurigana are split off: 食[た]べる |
| `好き[すきな\|2]` | a な-adjective keeps its な outside the ruby: 好き[すき]な |

A reading attaches to the run of kanji right before the bracket, so a sentence
does not turn into one long ruby. A word that ends in kana is written with its
whole reading, `食べる[たべる]`, and the kana it shares with the word are split
off as okurigana; a な-adjective is cited the way a dictionary cites it,
`好き[すきな]`. The accent number is the one dictionaries use: 0 is 平板, 1
頭高, the last mora 尾高, anything between 中高. Contours are drawn per mora,
with the fall the number marks, and the words are set in a Japanese font so
kanji keep their Japanese shapes. Brackets that are not kana or a bare number
are left alone, so links, references and code are untouched.

Every pitch number in the shipped decks was read from
[OJAD](https://www.gavo.t.u-tokyo.ac.jp/ojad/), the University of Tokyo accent
dictionary, and checked against it — see [docs/RESOURCES.md](docs/RESOURCES.md).

### Speaking a word

Japanese prose is marked after sanitizing: bare kana, kanji words and ruby
readings are tappable, while links, code blocks, existing buttons and `<rt>`
text are left alone. Hovering reveals a small **听发音** pill, but a click or
tap on the kana itself speaks immediately — on a phone it is a single tap.
Speech normally uses Microsoft Edge's Japanese `ja-JP-NanamiNeural` voice, then
falls back to Baidu Translate's Japanese voice and Google Translate's. The
feature can be hidden in 设置 → 音频 → 假名发音.

Every reading in the decks that ship with the app is pre-generated and
embedded in the binary, so a phone can use those decks offline even when it
cannot open a WebSocket to Edge. The files live in `internal/tts/seed/`;
after changing a shipped deck, regenerate them with:

```sh
go run ./tools/ttsgen
```

The first pronunciation of text that is not in those decks downloads an MP3
and needs an internet connection. The MP3 is then cached under the app's data
directory:
`%APPDATA%\Cadence\tts`, `~/Library/Application Support/Cadence/tts`, or
`~/.local/share/Cadence/tts`, depending on the platform. Later plays of the
same text are entirely offline. Cache files are named by a hash of the
provider chain, text, voice and prosody settings, not by the text itself.

Privacy: only the short text you clicked (up to 300 characters), plus standard
request metadata, is sent to Microsoft's Edge read-aloud service. If Edge
cannot answer, the same text is sent to Baidu Translate and then Google
Translate, in that order. The card, note, deck and surrounding content are
never sent. These are online consumer services rather than guaranteed APIs,
so they can be rate-limited or change; if all of them are unavailable, the
pill says so and cached pronunciations continue to work. The rest of Cadence
does not depend on them.

## Sound

Audio plays from Go, so speed, pitch preservation and volume behave the same
on every platform. A card's sounds play by themselves when the card appears
and again when it is turned over (设置 → 音频), `R` plays them again, and `L`
repeats them until the next card — which is what shadowing a phrase and
singing along with a warm-up both need. A card with several sounds plays them
in order.

Pronunciation audio is separate from a card's own sounds: it never autoplays
with the card, and it is one-shot even when `L` has card audio looping. The
same Go decoder and playback settings handle both cached MP3s and the card's
own files.

The decks that ship with the app bring their own audio, synthesized in Go from
equal-tempered pitches (A4 = 440 Hz): warm-up scales and arpeggios in three
keys, a siren, reference pitches, intervals for ear training and a breathing
pacer. Nothing is downloaded and nothing is bundled from someone else's
recording.

## Cadence Quest

`Q` opens a small RPG layer around the real review loop. Every unique card in
a round pays the same `10 XP + 4 star coins` whichever rating it gets; Again
is a memory signal for FSRS, never a reward penalty. Watering grows with each
unique card answered, and five in a round enters **FEVER**, which doubles the
reward. Recalled cards build a separate recall combo: an Again resets that
combo while still watering the garden, and a combo shield bought with star
coins can absorb one reset.

Bonuses follow what FSRS can verify rather than which button was pressed:
recalling a card when it was actually due adds 2 star coins, and recovering a
card out of relearning adds 3. Re-answering the same card in a round — after
an undo, for example — never pays twice. The review screen shows watering and
recall combo separately, and Stats reports the rating mix and average seconds
per card as neutral diagnostics rather than a score.

The review footer turns a round into a five-plot garden: every unique card
opens a flower, the fifth brings FEVER, and a short locally synthesized water
drop or harvest chord marks the moment without covering the card's own audio.
Across the day, four Bloom stages at 5 / 10 / 20 / 35 completed cards pay
fixed star coins, plus a streak freeze at the last stage. They are automatic,
reset daily, never depend on a rating, and never ask for a claim.

Levels are no longer just numbers. Every level automatically grants a growth
supply of star coins and, on regular milestones, shields or streak freezes;
rank changes unlock a new title and badge. The Quest screen and the sidebar
both show the next unlock and the exact XP gap, while the review footer keeps
the same progress strip visible during study. Today's XP also opens three
momentum chests (30 / 80 / 150 XP), and weekly goals at 250 / 600 / 1000 XP
give a longer target. The first card of each day adds a bonus.

Quest also keeps **Koto's garden journal**: six chapters unlocked by a first
review, a five-card watering round, a seven-day streak, 100 cards, Lv.10 and a
thirty-day streak. Each chapter adds a flower to a small herbarium, and the
next chapter always shows the exact remaining condition. The journal is
derived from the same profile as levels and streaks, so it cannot advance
without real reviews.

Missing a day consumes streak freezes (one per missed day) when the learner
owns enough of them; otherwise the current streak restarts but the best streak
and all achievements remain. Freezes and shields are sold in the Quest shop
and also drop from level, streak and chest rewards. Daily quests, six
permanent achievements, study streaks, level rewards and every claimed chest
persist in `game.json` beside the collection.

The points are deliberately tied to FSRS reviews, not to a separate toy
collection: a level-up means cards were actually answered. Quest is optional;
with it ignored, review, scheduling and statistics are unchanged. Lightweight
bloom, harvest, combo, FEVER, level, achievement and shield cues are
synthesized locally in Go and can be turned off in Settings.

![Koto, the Cadence Quest study fox](docs/assets/mascot-preview.png)

![Koto's four-frame idle loop](docs/assets/mascot-idle.gif)

`docs/cadence-quest.html` is the standalone design prototype that informed the
native screen; the shipped `Quest` route is the version wired to the database,
FSRS and the desktop UI.

## How it is built

```
main.go                     the process: data directory, database, protocol, window
internal/
  fsrs/                     the memory model: stability, difficulty, intervals
  sched/                    the policy on top: learning steps, fuzz, labels
  store/                    SQLite: decks, notes, cards, reviews, stats, import/export
    library/                the decks that ship with the app, in the app's Markdown deck format
    seed.go                 the demo decks, and the media they play
    synth.go                reference tones, scales and the breathing pacer, generated in Go
  render/                   Markdown + cloze + math + highlighting + Japanese, then sanitizing
  mathml/                   LaTeX to MathML, so formulas need no JavaScript
  media/                    the card page, the media scheme, and audio playback
  tts/                      TTS providers/fallbacks, validation and MP3 cache
    seed/                   pre-generated audio for the shipped decks
  llm/                      one interface over OpenAI, Anthropic and Gemini wire formats
  ai/                       provider settings, keys, prompts, and draft validation
  app/                      the window: sidebar, review, browser, stats, settings
tools/cardpreview/          writes a static page of sample cards, for design work
tools/deckpreview/          writes a static page of the shipped decks, for checking content
tools/ttsgen/               regenerates the shipped pronunciations
```

### Three layers, each doing what it is good at

**Native UI** for everything that must feel instant: a deck tree with counts, a
virtualized card browser, charts, forms. MyGo paints these on the GPU and the
window opens without loading a page.

**A web view** for card content only. It is created once, kept for the life of
the window, and moved between the review screen and the browser preview.

**Go for the algorithms.** FSRS runs in microseconds; the SQLite write that
records an answer, and the aggregations behind the statistics screen, happen on
goroutines so a slow disk can never stall a keystroke.

### The card page is untrusted

Card content is partly written by the user and partly imported, so the page that
shows it is created with `PageOptions{Untrusted: true}`:

- it cannot call any Go method, bound or built in;
- it hears no broadcasts — the app reaches it with `EmitPage` only;
- it cannot navigate, open windows, download or ask for permissions.

The few things the page needs are ordinary same-origin requests that the
protocol handler checks against the page it made: `/state` for what to show,
`/play` for a sound, `/speak` for a short pronunciation, `/key` for a review
key, `/open` for a link. `/speak` accepts only a bounded text body and never a
URL or file path. Card HTML is also sanitized against a whitelist before it
reaches the page, so `<script>`, `on*` attributes and `javascript:` links never
arrive at all. Two layers, and neither alone would be enough.

### Audio plays from Go

WebKitGTK cannot stream media from a custom scheme, so `<audio>` in the page
would work on two platforms and fail on the third. Instead the page asks the app
to play a file, and package `audio` plays it: speed, pitch preservation and
volume become the app's, on every platform, and a card can slow a recording down
without changing its pitch.

### AI, without a second runtime

There is no TypeScript front end here, and adding one only to host an SDK would
have meant a second runtime, a second build, and a key inside a web view. So the
provider layer is Go, with the abstraction an AI SDK would have given:

```
llm.Request → Streamer.Stream(ctx, req, onDelta) → llm.Result
```

`internal/llm` speaks three wire formats — OpenAI chat completions (which also
covers DeepSeek, OpenRouter and anything compatible), Anthropic messages, and
Gemini `streamGenerateContent` — and turns each server-sent-event dialect into
that one callback. `internal/ai` holds the settings, the keys, the prompts, and
the validation that a proposed card is actually a card.

- **Keys** live in the system credential store (Keychain, Credential Manager,
  libsecret) through `mygo.Secrets`, with a `0600` file as a fallback for
  platforms without one. They are never in the database, the settings JSON, or
  the page.
- **Requests** go out from Go, which is also why there is no CORS to work around
  and why the untrusted card page cannot see a key even in principle.
- **Offline** is the normal case: with no provider the AI rows stay hidden and
  review, browsing, scheduling and statistics never touch the network. A failed
  call says so under the card and changes nothing else.
- **Streaming** arrives in the same page as the card, under a divider: Markdown,
  `$LaTeX$` and code render with the card's own pipeline, so an explanation
  reads like the answer above it. Only that block is replaced as text arrives,
  so the card keeps its scroll and selection.

What the loop asks of a model is deliberately narrow:

| Where | Action | What it does |
| --- | --- | --- |
| Review, back | 讲透这个知识点, then 追问 | Explains the idea behind the card, and answers follow-ups with the explanation in context |
| Review, back | 拆解前置基础 | A card forgotten repeatedly (`lapses`) is broken into 1–3 simpler prerequisite cards, shown for confirmation before they are added |
| Review, any side | 换个角度考我 | A new question about the same concept, to tell understanding from reciting the card's wording |
| 从材料生成 | paste text, drop an image | Atomic basic and cloze cards, formatted as Markdown, LaTeX and code, previewed and edited before saving |

Every prompt carries an optional study preference — global, or per deck — in the
learner's own words ("零跳步地讲", "only exam-heavy points", "give examples
first"). Nothing in the software knows about physics, French or algorithms.

### Formulas without JavaScript

LaTeX is converted to MathML in Go (`internal/mathml`) and the browser sets it.
No KaTeX, no web fonts, no network: formulas are sharp at any zoom, follow the
text size, and work offline.

### Reading and writing

`internal/store` keeps everything in one SQLite file in the standard user data
directory (`%APPDATA%\Cadence`, `~/Library/Application Support/Cadence`,
`~/.local/share/Cadence`). A card's schedule is written in the same transaction
as the review that changed it, so undo is exact: the review row is deleted and
the card's columns restored.

Export writes a full JSON backup (with schedules) or one Markdown file per deck.
Import reads either, plus Anki's `.apkg` in both of its schema generations,
unpacking media alongside the notes.

## Not included

- Suspending and burying cards, and per-deck option overrides.
- A chat history: an explanation belongs to the card on screen and is not
  stored. Cards a model proposed are either saved as notes or dropped.
- A sync server. The JSON backup is the way to move a collection.
- FSRS parameter optimization from the review log; the published defaults are
  used. The log is kept in full, so this can be added without a migration.
