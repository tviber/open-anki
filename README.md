# Cadence

A modern flashcard app for macOS, Windows and Linux, written in Go with no cgo.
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

The first launch creates two demo decks — one about spaced repetition with
cards, code, formulas and clozes, one for ear training with generated audio —
so the review loop can be tried straight away.

## Keyboard

| Key | Action |
| --- | --- |
| `Space` / `Enter` | show the answer |
| `1` `2` `3` `4` | again / hard / good / easy |
| `U`, `⌘Z` | undo the last answer |
| `E` | edit the current card |
| `⌘K` | search every card |

The review keys work whether the native interface has the keyboard or the card
page does: the page forwards the keys it receives through the same narrow
channel it uses to ask for audio.

## How it is built

```
main.go                     the process: data directory, database, protocol, window
internal/
  fsrs/                     the memory model: stability, difficulty, intervals
  sched/                    the policy on top: learning steps, fuzz, labels
  store/                    SQLite: decks, notes, cards, reviews, stats, import/export
  render/                   Markdown + cloze + math + highlighting, then sanitizing
  mathml/                   LaTeX to MathML, so formulas need no JavaScript
  media/                    the card page, the media scheme, and audio playback
  llm/                      one interface over OpenAI, Anthropic and Gemini wire formats
  ai/                       provider settings, keys, prompts, and draft validation
  app/                      the window: sidebar, review, browser, stats, settings
tools/cardpreview/          writes a static page of sample cards, for design work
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
`/play` for a sound, `/key` for a review key, `/open` for a link. Card HTML is
also sanitized against a whitelist before it reaches the page, so `<script>`,
`on*` attributes and `javascript:` links never arrive at all. Two layers, and
neither alone would be enough.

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
