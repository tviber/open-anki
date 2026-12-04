# Cadence — Beginner Singing Technique Research Report

**Compiled:** 2026-12-04 · All URLs verified live on this date unless flagged.
**Verification legend:** ✅ fetched/confirmed · ⚠️ search-snippet only, not independently fetched · ❌ could not verify / do not use

---

## 0. Executive summary & key decisions for Cadence

| Decision | Recommendation | Basis |
|---|---|---|
| Reference-tone synthesis | Generate in Go; **do not bundle audio** | Equal-temperament math is trivial; avoids all licensing risk |
| Pitch detection in Go | `github.com/meteuix/vst3go/v2/pkg/dsp/pitch` (MIT) — YIN + pitch-shift + time-stretch in one module | Only Go lib found that covers **all three** of detect / pitch-preserving tempo change / pitch shift |
| Audio playback | `github.com/gopxl/beep` (MIT) over Oto | Mature, MIT, has `Resample`/`ResampleRatio` |
| Pitch-detection fallback | `github.com/FreibergVlad/go-yinfft` (MIT) | Pure Go, no cgo; 1 star — treat as unvetted |
| Bundled vocal audio | **None.** Use Freesound CC0 items individually, or synthesize | No CC0 warm-up *set* exists; see §2 |
| Deck content sourcing | NIDCD + NCVS + Titze + Open Music Theory | Primary/official; NIDCD & NCVS content is US-government / non-profit; OMT is CC BY-SA 4.0 |

**Licensing bottom line for deck text:** Open Music Theory is **CC BY-SA 4.0** — you may adapt and redistribute but must (a) attribute and (b) license your adaptation under CC BY-SA 4.0. NIDCD is a US federal agency (public domain in the US), NCVS is a non-profit. Peer-reviewed papers are **not** freely licensed — cite facts, do not copy text.

---

## 1. Authoritative free resource index (deduplicated)

### 1.1 Breath support / appoggio

| Name | URL | Teaches | Cost | License | Why for beginners |
|---|---|---|---|---|---|
| **NCVS — Self-Help for Vocal Health** | https://ncvs.org/archive/e-learning/strategies.html ✅ | Hydration, illness, fatigue types, reflux, when to see a doctor | Free | NCVS (non-profit); no explicit reuse license — link, don't copy | Primary source from Titze's own institute; states the 32 oz / 64 oz and 30% humidity numbers most blogs get wrong |
| **NCVS — Vocal Hygiene for Musical Theater Performers** | https://ncvs.org/?p=11891 ✅ | Overuse, medical care, hydration, environment, technique; 16 academic citations | Free | NCVS; authored by A. Koziara, advised by Dr. Ron Scherer | Only fully-cited free vocal-hygiene page aimed at singers, not teachers |
| **University of Iowa Voice Academy — Auditorium** | https://voice-academy.uiowa.edu/node/46 ✅ | Voice-friendly inhalation mechanics, humming warm-up, breath management drills, articulator warm-ups | Free, no-cost (NIDCD grant 5R25DC4605) | Univ. of Iowa; no explicit reuse license | Best free description of *what should and should not move* on a healthy inhale, written by a voice clinic |
| **Univ. of Iowa CSD — "Just Breathe" handout** (L. Pinkerton, MM, MA, CCC-SLP) | https://csd.uiowa.edu/sites/csd.uiowa.edu/files/2022-06/Breathing%20for%20Performing%20and%20Rehabilitation%20VF%20Handout%202022.pdf ✅ | Body-mapping breath, negative practice (overfilling), nose vs mouth, easy onsets | Free PDF | Univ. of Iowa | From a licensed SLP + voice teacher; explicitly frames breath as *kinesthetic exploration*, not "push from the diaphragm" |
| **NCVS Insights** (article stream) | https://ncvs.org/category/ncvs-insights/ ✅ | Current research briefs incl. vocal fry, f0 extraction, respiratory benefits of singing | Free | NCVS | Written by Titze et al.; keeps deck facts current |

> **Note on "breath of fire":** correctly excluded per your brief. Nothing authoritative recommends it for singers; it is a yoga pranayama technique, not vocal pedagogy.

### 1.2 Posture & alignment

| Name | URL | Teaches | Cost | Why for beginners |
|---|---|---|---|---|
| **Univ. of Iowa Voice Academy — Auditorium** | https://voice-academy.uiowa.edu/node/46 ✅ | "Good body alignment is essential to good voice use"; warm-up body first to release tension | Free | Only free source tying posture → breath flow → tension release in one page |
| **NCVS Vocal Hygiene (MT)** | https://ncvs.org/?p=11891 ✅ | "Practice good posture and alignment to optimize vocal health, expression, and function" | Free | Cites Rootberg (2003) on clavicular breathing & held shoulders |
| **The Informed SLP — Straw Phonation 101** | https://tislp-bucket-assets.s3.amazonaws.com/Straw_Phonation_101_6fbd0848f7.pdf ✅ | Explicit alignment checklist: ears/shoulders/hips aligned, no chin drop, relaxed not rigid | Free PDF | Evidence-based SLP resource; gives the *checkable* posture cues a beginner can self-audit |

### 1.3 Vocal registers / passaggio / mix

| Name | URL | Teaches | Cost | Why for beginners |
|---|---|---|---|---|
| **Echternach & Herbst et al., "Biomechanics of sound production in high-pitched classical singing"** (Sci. Rep. 2024) | https://pmc.ncbi.nlm.nih.gov/articles/PMC11161605/ ✅ | M1/M2/M3 mechanisms, whistle-register definitions and the *disagreement* about where M3 begins | Free full text (open access) | The single best peer-reviewed, open-access summary of register mechanisms; explicitly documents that M3 onset is disputed |
| **Wikipedia — Vocal register** | https://en.wikipedia.org/wiki/Vocal_register ⚠️ | Chest/modal, falsetto/head, fry, whistle; register boundaries as passaggio/ponticello | Free | CC BY-SA 4.0 | Good terminology map; documents the pedagogical dispute (chest/head are resonance labels, not anatomical locations) |
| **Wikipedia — Passaggio** | https://en.wikipedia.org/wiki/Passaggio ⚠️ | Miller's primo/secondo passaggio tables for every voice type | Free | CC BY-SA 4.0 | The most-cited tabulation of Miller's figures, with the Stark caveat that Miller cites no published literature for male primo passaggio |
| **NCVS/Titze — SOVT & mixed registration** | https://vocology.utah.edu/_resources/documents/major_benefits_of_sovtes_titze.pdf ✅ | Point 5: SOVT lowers F1 to ~200 Hz → "helps to avoid register instabilities and supports mixed registration" | Free PDF (NATS *Journal of Singing* 2018, 74(3):311–312) | Explains *mechanically* why SOVT is the standard passaggio tool |
| **Singing Carrots — What Are Voice Registers?** | https://singingcarrots.com/blog/what-are-vocal-registers/ ✅ | M0–M3 mapping table, mixed voice as coordination not a 5th register | Free | Commercial blog, but accurate and cites Henrich (2006) — use for structure, cite the primary for facts |

### 1.4 Resonance / vocal tract / formants / vowels

| Name | URL | Teaches | Cost | Why for beginners |
|---|---|---|---|---|
| **Sundberg, "Articulatory interpretation of the 'singing formant'"** (JASA 1974, 55:838–844) | https://www.csc.kth.se/utbildning/kth/kurser/DT2212/Singing%20Sundberg.pdf ✅ | Singer's formant at ~2.8 kHz; the three anatomical conditions (wide pharynx, wide sinus Morgagni, wide piriform sinuses); larynx lowering | Free PDF (author-hosted, KTH) | The original primary source. Everything else on the internet about "singer's formant" derives from this |
| **Sundberg & colleagues, "The singer's formant revisited"** (KTH QPSR 1995) | https://www.speech.kth.se/qpsr/1995/1995_36_2-3_083-096.pdf ✅ | Why a *level difference* definition of singer's formant is more valid than a raw 3 kHz peak | Free PDF | Prevents the common beginner error of equating "energy near 3 kHz" with "singer's formant" |
| **Titze, "Inertagrams for a Variety of Semi-Occluded Vocal Tracts"** (JSLHR 2020, 63(8):2589–2596) | https://doi.org/10.1044/2020_JSLHR-20-00060 ✅ | Computational inertagrams; **straw inner diameter ≤3 mm means length does not matter** | Paywalled, abstract free | The definitive answer to "which straw?" — cited in your brief |
| **NCVS Insights — Challenges in Determining f0** | https://ncvs.org/challenges-in-determining-fundamental-frequency-in-a-voice-signal/ ✅ | Why time-domain/cepstrum methods find a missing fundamental where frequency-domain methods fail | Free | Directly relevant to building Cadence's pitch detector correctly |

### 1.5 Warm-ups & vocal function exercises (SOVT)

| Name | URL | Teaches | Cost | Why for beginners |
|---|---|---|---|---|
| **Titze, "Voice Training and Therapy With a Semi-Occluded Vocal Tract"** (JSLHR 2006, 49(2):448–459) | https://doi.org/10.1044/1092-4388(2006/035) ✅ **full text fetched** | The foundational science: lip semi-occlusion raises mean supraglottal + intraglottal pressure; impedance matching via adduction + epilarynx narrowing → more efficient, more economic voice | Paywalled but **full text confirmed retrievable** | The single most-cited SOVT paper; your brief asked for it by name |
| **Titze, "Major Benefits of Semi-Occluded Vocal Tract Exercises"** (*Journal of Singing* 2018, 74(3):311–312) | https://vocology.utah.edu/_resources/documents/major_benefits_of_sovtes_titze.pdf ✅ | Six numbered simultaneous effects; straw diameter > length > material | Free PDF | Digestible version of the 2006 paper, hosted by Univ. of Utah Center for Vocology |
| **Titze, "Introducing A Video for Using Straw Phonation"** (*Journal of Singing* 2010, 66(5):559–560) | https://vocology.utah.edu/_resources/documents/intro_a_video_straw_phonation_titze.pdf ✅ | **Exact straw-phonation regimen in Titze's own words**: 2–5 min, pitch glides, "hills/accents", then sing a song through the straw; no air leak at lips or nose; "belly accents, not throat accents" | Free PDF | This is the closest thing to a primary-source *instruction sheet* for straw phonation |
| **Maxfield, Titze, Hunter & Kapsner-Smith, "Intraoral pressures produced by thirteen semi-occluded vocal tract gestures"** (Logop Phoniatr Vocol 2015, 40(1):84–90) | https://pmc.ncbi.nlm.nih.gov/articles/PMC4970513/ ✅ **full text fetched** | Ranked intraoral pressure of 13 SOVT gestures; which gestures beginners physically cannot do | Free full text (PMC4970513) | Lets you tell a beginner *which* SOVT to start with, and warns that tongue trill fails for 5/20 people |
| **Cox & Titze, *Voice is FREE after SOVT*** (2023) — NCVS review | https://ncvs.org/?p=11736 ✅ | Six-point recapitulation quoted verbatim from p.121; 400–4500 Hz inertance range | Book costs money; **NCVS review is free** | Most current authoritative synthesis |
| **NYSTA — Titze SOVT lecture** | https://nyst.org/event-video/semi-occluded-vocal-tract-exercises-with-dr-ingo-titze ✅ | Free video: five mechanisms incl. "vocal fold collision is reduced and a mixed registration is facilitated" | Free | Free video from Titze himself |
| **Univ. of Iowa Voice Academy — humming warm-up** | https://voice-academy.uiowa.edu/node/46 ✅ | "Think of humming as a vocal fold massage"; 1 min hum then glide up and back down | Free | Ready-made, clinic-authored beginner drill |

### 1.6 Ear training / solfège / pitch matching / sight singing

| Name | URL | Teaches | Cost | License | Why for beginners |
|---|---|---|---|---|---|
| **musictheory.net — Lessons** | https://www.musictheory.net/lessons ✅ | Staff, note duration, meter, major scale, scale degrees, key signatures, intervals, chords | Free, ad-free, no account | Proprietary; **not** openly licensed — link only | Best free written-theory primer; each lesson is short and animated |
| **musictheory.net — Exercises** | https://www.musictheory.net/exercises ✅ | 5 ear-training drills (keyboard, note, interval, scale, chord) + 15 identification/construction drills + **Exercise Customizer** (permanent links) | Free, no account | Proprietary | The Customizer is the killer feature: you can generate a permanent URL for a drill scoped to exactly the notes/intervals your deck teaches |
| **Teoria.com** | https://www.teoria.com/ ✅ | Ear training (intervals, notes, chords, scales/melodies, rhythm, jazz) + **Sight Singing** + Interval Sight Singing; MIDI keyboard support | Free, no account | Proprietary | Has actual **Sight Singing** exercises, which musictheory.net lacks. 29 years online, still updated (2026-08 changelog) |
| **Functional Ear Trainer** (Kaizen9 / Serhii Korchan) | iOS App Store + Google Play ⚠️ | Functional (in-key) hearing, Benbassat method; answers in letter names, scale-degree numbers, **do-re-mi solfège**, or keyboard | Free, no ads; one-time Plus upgrade | Proprietary | **The** app for singers: cadence-first drills + solfège answer mode. Best match for a singing deck |
| **Ableton Learning Music** | https://learningmusic.ableton.com/ ✅ | Beats, notes & scales, chords, basslines, melodies, song structure; interactive grid | Free, no account, ~19 languages | Ableton proprietary | Excellent for scales/chords intuition, but **no staff notation** — pair with musictheory.net |
| **Open Music Theory — Major Scales, Scale Degrees, and Key Signatures** | https://viva.pressbooks.pub/openmusictheory/chapter/scales-and-scale-degrees/ ✅ **full text fetched** | W-W-H-W-W-W-H; movable do vs fixed do; solfège ↔ scale-degree ↔ scale-degree-name table; circle of fifths | Free | **CC BY-SA 4.0** | The one open-licensed source for solfège you can legally adapt into your deck |
| **Complete Ear Trainer** | https://completeeartrainer.com/ ✅ | 11 drill types, 24 intervals, 36 chord types, 28 scales, melodic dictation; Easy mode for beginners | Free first chapter; $6.99 one-time | Proprietary | Gamified; good for retention, less for singing-specific work |
| **Perfect Ear** | https://www.perfectear.com/ ⚠️ | Intervals, chords, scales, rhythm, sight reading, **singing drills** | Free tier, ads; Premium $14.99 | Proprietary | Includes singing drills, unlike most ear-training apps |

### 1.7 Vocal health & safety

| Name | URL | Teaches | Cost | License | Why for beginners |
|---|---|---|---|---|---|
| **NIDCD — Taking Care of Your Voice** | https://www.nidcd.nih.gov/health/taking-care-your-voice ✅ **full text fetched** | Warning signs, causes, healthy habits (hydration, vocal naps, 30% humidity, no smoking, no spicy food, no alcohol mouthwash), "use your voice wisely" | Free | US federal (NIH) — public domain in US | **The** authoritative US government page. NIH Pub. No. 14-5160. Updated 2025-06-11 |
| **NIDCD — Hoarseness** | https://www.nidcd.nih.gov/health/hoarseness ✅ | **"See your doctor if your voice has been hoarse for more than three weeks"**; red flags: coughing blood, difficulty swallowing, neck lump, pain, breathing difficulty, complete voice loss >few days | Free | US federal | The precise "when to stop and see a doctor" rule for your deck |
| **NIDCD — Voice, Speech, and Language (hub)** | https://www.nidcd.nih.gov/health/voice-speech-and-language ✅ | Index of all NIDCD voice pages + "How Does the Human Body Produce Voice and Speech?" video | Free | US federal | Good entry point; video is free and accurate |
| **NCVS — Self-Help for Vocal Health** | https://ncvs.org/archive/e-learning/strategies.html ✅ **full text fetched** | Hydration numbers, humidifier, medications, illness protocol, two types of vocal fatigue, reflux, aspirin warning | Free | NCVS | Richer and more specific than NIDCD on hydration and fatigue |
| **ASHA — Vocal Fold Nodules and Polyps** | https://asha.org/public/speech/disorders/Vocal-Cord-Nodules-and-Polyps/ ✅ | Nodule = callus, polyp = blister; symptoms list; causes; endoscopy/stroboscopy; treatment | Free | ASHA (professional association) | Plain-language, authoritative; the correct "what are nodules" card |
| **ASHA — Voice Disorders (Practice Portal)** | https://asha.org/Practice-Portal/Clinical-Topics/Voice-Disorders/ ✅ | Organic / functional / psychogenic causes; phonotrauma; muscle tension dysphonia | Free | ASHA | Clinical depth; useful for myth-busting cards |
| **ASHA — Protect Your Voice (2025)** | https://www.asha.org/news/2025/protect-your-voice-this-back-to-school-season/ ✅ | Warm up, hydrate, vocal breaks, **don't whisper**, **avoid throat clearing**, humidifier, mic use; "hoarseness >2 weeks → ENT" | Free | ASHA | Recent, quotable, and explicitly addresses the whisper myth |
| **Sataloff, Cline, Lyons, Skeffington & Rubin, "Voice Rest"** (*Journal of Singing* 2019, 75(5):557) | https://www.nats.org/_Library/JOS_On_Point/JOS-075-5-2019-557_-_Voice_Rest_-_Satalof_-_Cline_-_Lyons_-_Skeffington_-_Rubin.pdf ✅ | Absolute vs relative voice rest; **whispering is not reliably safer**; nodules are not treated by silence alone | Free PDF (NATS) | NATS | The most nuanced free treatment of the whisper/vocal-rest question |
| **NCVS — Why Vocal Fry is not Recommended for Speech** (Titze, Guzman & van Mersbergen, 2026-07-29) | https://ncvs.org/why-vocal-fry-is-not-recommended-for-speech/ ✅ | Carrier/modulation theory: f0 should be ≥10× phoneme rate (~100 Hz); fry = intelligibility/cognitive-load problem, **not** a vocal-health problem | Free | NCVS | Crucial nuance — most "vocal fry is damaging" claims are wrong; this is the correct framing |
| **Henry Ford Health — Do You Need Vocal Rest?** (H. Sibley, MD, laryngologist) | https://www.henryford.com/blog/2025/12/vocal-rest ✅ | Absolute vs modified rest; **voice rest >2 weeks weakens muscles**; vocal cord hemorrhage | Free | Henry Ford Health | Corrects the "silence is always good" myth from a laryngologist |

### 1.8 Vocal range / voice type classification

| Name | URL | Teaches | Cost | License | Why for beginners |
|---|---|---|---|---|---|
| **Wikipedia — Voice type** | https://en.wikipedia.org/wiki/Voice_type ⚠️ | The 7 (or 8) voice types with typical ranges; **explicitly states range does not determine voice type** | Free | CC BY-SA 4.0 | The canonical table. Draws on McKinney (1994) |
| **musictheoryprint.com — Voice types chart** | https://musictheoryprint.com/charts/voice-types-vocal-range-chart ✅ | Typical + extreme ranges for 8 voice types **compared across Wikipedia, New Harvard Dictionary, and Grove**; free printable PDFs; SATB choir parts; find-your-range worksheet | Free, no signup | Text/score sources CC BY-SA 4.0; page is free to print/share | Best single reference: shows the *disagreement between sources*, which is exactly what a deck must not oversimplify |
| **Singing Carrots — Vocal Range Test** | https://www.singingcarrots.com/vocal-range-test ✅ | Browser mic range test, ~1 min; lowest/highest note + octaves; 300k+ users | Free, no account | Proprietary tool | The best free range test; explicitly warns that true voice-type classification needs tessitura + timbre |
| **Singing Carrots — Pitch Monitor** | https://www.singingcarrots.com/pitch-monitor ✅ | Live pitch display, piano layout; **all processing client-side, nothing uploaded** | Free | Proprietary | Privacy-clean; note their ±5¢ / ±12¢ thresholds are a useful deck fact |

### 1.9 Free tools & apps

| Name | URL | Cost | License | Notes |
|---|---|---|---|---|
| **Praat** | https://www.praat.org/ ✅ | Free | **GPL v3 or later** (confirmed on https://praat.org/download_sources.html ✅) | The reference tool for pitch/formant/jitter/shimmer analysis. v7.0.03 (2026-11-08). Cross-platform. Scriptable |
| **Audacity** | https://www.audacityteam.org/ ✅ | Free forever | **GPL v2** (confirmed https://manual.audacityteam.org/man/faq_about_audacity.html ✅) | Recording/analysis. Desktop only. Note: `sbsms` (GPL v2) and `SoundTouch` (LGPL) are bundled — relevant if you ever vendor Audacity code |
| **Sonic Visualiser** | https://www.sonicvisualiser.org/ ✅ | Free | **GPL-2.0-or-later** (confirmed https://github.com/sonic-visualiser/sonic-visualiser/ ✅) | Spectrogram + melodic-range + peak-frequency views; Vamp plugins. QMUL Centre for Digital Music. v5.2 |
| **Singing Carrots** (range test / pitch accuracy test / pitch monitor) | https://www.singingcarrots.com/ ✅ | Free forever, no account | Proprietary | AI coach is paid (from $119.99/yr as of 2026-11). Only the three tools are free |
| **Vocalizer** | iOS / Android ⚠️ | **Free forever, no paid tier at all** | Proprietary | 40+ warm-up exercises, adjustable key & tempo. No feedback. Per Singing Carrots' own comparison |
| **Swiftscales** | iOS / Android ⚠️ | Free version; $9.99 one-time | Proprietary | Scale/arpeggio drills with piano accompaniment |
| **Sing Sharp** | https://singsharp.com/ ⚠️ | Free to download; range test + tone-deaf test free | Proprietary; **price not published anywhere** | Real-time pitch + breath detection + resonance visualization. **Caveat: no public pricing** |
| **Vocal Image** | https://www.vocalimage.app/en/ ✅ | Free voice tests (4M+ taken); coaching paid | Proprietary | **Primarily a speaking/communication coach**, not a singing coach. Recommend with that caveat or omit |
| **Vocal Pitch Monitor** (TadaoYamaoka) | Android / iOS ⚠️ | Freeware | Proprietary | 7 octaves C1–B7, HOLD, record/playback, 3-min max recording. Well-regarded |
| **VoCo Vocal Coach** | iOS ⚠️ | Free | Proprietary | Pro-grade scale/arpeggio playback, adjustable pitch & speed, **no feedback, no progress tracking, "requires existing knowledge—not beginner-friendly"** (Singing Carrots' own assessment). Mention only as a reference-tool, not a beginner app |
| **Yousician (Singing)** | https://yousician.com/ ⚠️ | **7-day free trial, then paid** (~from $19.99/mo) | Proprietary | Best structured curriculum, but **not a free tier** — do not list as free |
| **Solfeg.io** | https://solfeg.io/ ✅ | Free plan: 10 songs, 6 classes, 3 workouts (free forever) | Proprietary | Instrument-focused (ukulele/piano/guitar). Weak for singing. Prices verified 2026-10-08 |
| **Smule** | ⚠️ | Free tier with ads, limited catalog | Proprietary | Karaoke, not technique |

> **Deduplication note:** "Vanido" appears on many "best free singing apps" lists but **stopped working around 2022** — exclude it. "Simply Sing" has no public pricing. Both facts confirmed by two independent sources (Singing Carrots 2026-11, Vocal Refresh 2026).

### 1.10 Open educational textbooks & courses

| Name | URL | Teaches | Cost | License | Why for beginners |
|---|---|---|---|---|---|
| **Open Music Theory v2** | https://viva.pressbooks.pub/openmusictheory/ ✅ **fetched** | Full undergrad theory: fundamentals, diatonic/chromatic harmony, form, 20th-century, jazz, pop, rhythm, orchestration + workbook | Free | **CC BY-SA 4.0** | 2026 Virginia Open Educational Resource Award winner. The only properly open-licensed theory text you can adapt |
| **Open Music Theory (v1, archived)** | http://openmusictheory.com/ ✅ | Same scope, older edition | Free | CC BY-SA 4.0 | Simpler URL; content still live |
| **Berklee Online / edX MOOCs** | https://edx.org/school/berkleex ✅ | *Introduction to Music Theory* (6 wk), *Vocal Recording Technology* (6 wk), *Music for Wellness* (4 wk) | **Free audit**; verified cert for a fee | Proprietary | Auditable free. *Introduction to Music Theory* is the right level for a beginner singer |
| **Berklee — Developing Your Musicianship** (Coursera) | https://www.coursera.org/ ⚠️ | Solfège (movable do), interval recognition, triads, progressions, basic notation | Free audit; $59/mo Coursera Plus for cert | Proprietary | **Explicitly covers movable-do solfège and singing scale degrees** — the closest formal course to what your deck needs. Audit is genuinely free |
| **Univ. of Edinburgh — Fundamentals of Music Theory** (Coursera) | https://www.coursera.org/ ⚠️ | Notation, scales, harmony, basic form; peer-reviewed assignments | Free audit | Proprietary | More rigorous than Berklee; good second course |
| **Univ. of Iowa Voice Academy** (whole site) | https://voice-academy.uiowa.edu/ ✅ | Nurse's Office, Gymnasium, Science Lab, Teachers' Lounge, Auditorium, Media Center, Classrooms | Free, self-paced, no cost | Univ. of Iowa; NIDCD-funded | Self-paced, no-cost, and confirmed by NIDCD's own directory as "self-paced, no-cost" |
| **LibreTexts — Equipping the Musical Ear** | https://human.libretexts.org/ ⚠️ | Movable-do solfège for modes; aural skills | Free | CC BY-NC-SA (LibreTexts) | Useful for modal solfège; **NC clause** — check before adapting |

> ❌ **Unverified / do not cite:** "Khan Academy — Music: Singing Techniques and Tips." This appears only on a low-quality aggregator page and I could not find it on Khan Academy. Treat as nonexistent.

---

## 2. Open-licensed AUDIO / data you could bundle or fetch

### 2.1 CC0 / CC-BY vocal audio — what actually exists

There is **no CC0/CC-BY vocal warm-up set** designed for this purpose. What exists is scattered individual uploads. Verified items:

| Item | URL | License | Notes |
|---|---|---|---|
| "c major scale child" (goldkelchen) | https://freesound.org/s/371355/ ✅ | **CC0** | 6 s, 44.1 kHz/16-bit stereo WAV. A child singing a C major scale up and down. Tagged `voice-warm-up`. 1.5K downloads |
| "Singing Scale - A Major" (mooncubedesign) | https://freesound.org/s/442571 ✅ | **CC0** | 18 s WAV, 44.1 kHz/16-bit stereo. Female voice, A major scale, each note 2 bars @120 bpm. **The single best candidate** — steady, deliberate, adult female voice |
| "female vocal warming up" (owstu) | https://www.freesound.org/people/owstu/sounds/727705 ✅ | **CC0** | 6.5 s, 44.1 kHz mono |
| "Overtone singing, A" (Joseph Sardin / LaSonotheque) | http://bigsoundbank.com/overtone-singing-a-s3038.html ✅ | **CC0** (public-domain equivalent) | 14 s, 48 kHz/24-bit; WAV/MP3/BWF/OGG/M4A/AIFF/AAC/FLAC. Explicitly: "You can edit, process, remix, transform, and redistribute... without asking permission", commercial OK, **no attribution required** |
| Freesound (whole platform) | https://freesound.org/ ✅ | Per-sound: CC0 / CC BY / CC BY-NC | Free, no paid plan. **Download requires a free login.** Filter by license on the right of any search. Started 2005 by UPF Music Technology Group, Barcelona |
| Univ. of Iowa Musical Instrument Samples | https://theremin.music.uiowa.edu/mis.html ✅ | **"freely available... may be downloaded and used for any projects, without restrictions"** (since 1997) | 23 orchestral instruments, note-by-note at pp/mf/ff, anechoic chamber, 16/44.1 mono + 24/96 stereo. Used in 270+ published papers. **Not a formal CC license — a permissive no-restrictions statement.** Good for piano reference notes; **no voice samples** |

> ⚠️ **Licensing caution on Univ. of Iowa MIS:** the statement is permissive but is *not* a named license. If you need a clean legal chain, prefer Freesound CC0 or synthesize. Also: their own page asks users to consider a donation or email them about what you made — a courtesy, not a condition.

### 2.2 Open-source pitch-detection / vocal-analysis libraries

**Go (directly usable in Cadence):**

| Library | URL | License | What it gives you |
|---|---|---|---|
| **`github.com/meteuix/vst3go/v2/pkg/dsp/pitch`** | https://pkg.go.dev/github.com/meteuix/vst3go/v2/pkg/dsp/pitch ✅ | **MIT** | ⭐ **Best fit.** `Detector` (YIN, de Cheveigné & Kawahara 2002 — CMNDF over a window 2× longest period, FFT-computed, first dip below threshold, parabolic interpolation; no allocation in `Process`), `Shifter` (low-latency time-domain pitch shift), `SpectralShifter` (phase-vocoder, cleaner on tonal material), `Stretch`/`Stretcher` (offline phase-vocoder time-stretch = **pitch-preserving speed control**). v2.2.3, published 2026-11-04 |
| **`github.com/gopxl/beep`** | https://pkg.go.dev/github.com/gopxl/beep ✅ | **MIT** | Playback + decode WAV/MP3/OGG/FLAC; `Resampler`/`ResampleRatio`; volume, mix, loop, seq; generate your own `Streamer` (for synthesized reference tones). Core ~1K LOC. Playback via Oto |
| **`github.com/FreibergVlad/go-yinfft`** | https://github.com/FreibergVlad/go-yinfft ✅ | **MIT** | Pure-Go port of Essentia's YinFFT. `DetectFromFrame(frame []float64) (freq, confidence, err)`. ⚠️ **1 star, 3 commits, no releases** — treat as unvetted; useful as a cross-check reference implementation, not as a dependency |
| **`github.com/gen2brain/malgo`** | https://github.com/gen2brain/malgo ⚠️ | **Unlicense** | Cross-platform audio I/O incl. capture (Win WASAPI/DirectSound/WinMM, macOS CoreAudio, Linux PulseAudio/ALSA/JACK). Needs cgo; no extra libs on Win/macOS |
| **`github.com/ebitengine/oto`** | https://github.com/ebitengine/oto ⚠️ | **Apache-2.0** | Low-level cross-platform playback, no cgo on most platforms. v3 supports Win/macOS/Linux/BSD/Android/iOS/WASM/Switch/Xbox |
| **`github.com/coral/aubio-go`** (also `simonas-dev/aubio-go`) | https://pkg.go.dev/github.com/coral/aubio-go ✅ | **Apache-2.0** | Go binding to aubio: `Pitch` (incl. `yinfft`), `Onset`, `BeatTracker`, `FFT`, `FilterBank`, `PhaseVoc`. ⚠️ **Last published 2019-03-13; README says "WORK IN PROGRESS"**; requires the C aubio library |
| **`github.com/joaocarvalhoopen/Pitch_Detection_Algorithm`** | https://github.com/joaocarvalhoopen/Pitch_Detection_Algorithm ⚠️ | **MIT** | Single-file YIN port (2017). Reference only — superseded by vst3go |
| **`github.com/DylanMeeus/GoAudio`** | https://github.com/DylanMeeus/GoAudio ⚠️ | **MIT** | General audio processing & creation utilities |

**C/C++ / other (for reference, or via cgo / sidecar):**

| Library | License | Notes |
|---|---|---|
| **aubio** | GPL-2.0-or-later | C library behind aubio-go. ⚠️ **GPL is viral** — do not link into a non-GPL Cadence binary |
| **Essentia** (UPF, Barcelona) | AGPL-3.0 | Source of the YinFFT algorithm. ⚠️ **AGPL** — network-copyleft; avoid in a desktop app you distribute |
| **librosa** (Python) | ISC | Permissive, but Python — sidecar only |
| **Vamp plugin SDK** | BSD | Used by Sonic Visualiser; plugin interface for audio analysis. Permissive |
| **Praat** | GPL-3.0-or-later | Has `sendpraat` for external control. GPL — do not link; use as an external tool |
| **sevcag/pitch-detection** (C++) | ⚠️ verify | Implements MPM (McLeod, NSDF) + YIN + probabilistic pYIN/pMPM. Good algorithmic reference; **license not confirmed in my searches — verify before use** |

### 2.3 Solfège / note frequency reference data

**Standard:** 12-tone equal temperament, **A4 = 440 Hz**, `f = 440 × 2^((MIDI − 69)/12)`, semitone ratio `2^(1/12) ≈ 1.0595`. MIDI 69 = A4, MIDI 60 = C4 (middle C).

**Verified source chain (all three agree exactly):**
- Michigan Tech / Suits "Note frequencies" table, reproduced at https://mail.8nerve.org/index.php/node/39 ✅
- https://www.tonal.fm/notes ✅ (88 notes, A0–C8, with MIDI numbers)
- https://pianotuner.io/piano-note-frequencies ✅ (88 keys, states the formula explicitly)

**Verified values (C2..C6, equal temperament, A4=440):**

| Note | MIDI | Hz |
|---|---|---|
| C2 | 36 | 65.41 |
| C3 | 48 | 130.81 |
| C4 (middle C) | 60 | 261.63 |
| C5 (tenor high C) | 72 | 523.25 |
| C6 (soprano high C) | 84 | 1046.50 |

Full chromatic C2–C6 for deck authoring:

| | C | C♯/D♭ | D | D♯/E♭ | E | F | F♯/G♭ | G | G♯/A♭ | A | A♯/B♭ | B |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| **2** | 65.41 | 69.30 | 73.42 | 77.78 | 82.41 | 87.31 | 92.50 | 98.00 | 103.83 | 110.00 | 116.54 | 123.47 |
| **3** | 130.81 | 138.59 | 146.83 | 155.56 | 164.81 | 174.61 | 185.00 | 196.00 | 207.65 | 220.00 | 233.08 | 246.94 |
| **4** | 261.63 | 277.18 | 293.66 | 311.13 | 329.63 | 349.23 | 369.99 | 392.00 | 415.30 | 440.00 | 466.16 | 493.88 |
| **5** | 523.25 | 554.37 | 587.33 | 622.25 | 659.26 | 698.46 | 739.99 | 783.99 | 830.61 | 880.00 | 932.33 | 987.77 |
| **6** | 1046.50 | 1108.73 | 1174.66 | 1244.51 | 1318.51 | 1396.91 | 1479.98 | 1567.98 | 1661.22 | 1760.00 | 1864.66 | 1975.53 |

**Recommendation: do not bundle this as data.** These are computed values, not copyrightable expression. Compute them in Go:
```go
func NoteFreq(midi int) float64 { return 440.0 * math.Pow(2, float64(midi-69)/12.0) }
```

### 2.4 What cannot be redistributed

| Item | Why |
|---|---|
| Any recorded warm-up from a commercial app (Singing Carrots, Yousician, SingSharp, Smule, Vocalizer, Swiftscales) | Proprietary; all rights reserved |
| **Singing Carrots' 75,000+ song database** | Licensed catalog, not yours |
| NIDCD text as a *derived work* with attribution removed | Public domain in the US, but you should still cite; NIDCD asks for citation of NIH Pub. No. 14-5160 |
| **Peer-reviewed paper text** (Titze 2006, Titze 2018, Maxfield 2015, Ragsdale 2020, Sundberg 1974, Echternach 2024) | Copyright held by ASHA / NATS / Elsevier / AIP. **Cite the facts; paraphrase; do not paste abstracts into cards as "content"** |
| **NCVS web pages** | No explicit open license. Non-profit, publicly funded, but not CC-licensed. Link and cite; do not copy |
| **ASHA pages** | ASHA copyright. Link and cite |
| **musictheory.net** lessons/exercises | Proprietary. Free to use, not free to redistribute |
| **Teoria.com** | Proprietary |
| **Coursera / edX course content** (incl. Berklee) | Proprietary; audit ≠ license |
| **Singing voice datasets** (GTSinger, M4Singer, OpenSinger) | **CC BY-NC-SA** — non-commercial + share-alike. **Unusable for a redistributable app.** Note: an MIT label on a HuggingFace *mirror* does **not** relicense the underlying audio |
| **Mozilla Common Voice** | CC0 — **usable**, but it is *speech*, not singing. Useful only for voice-quality testing |
| **LibriTTS-R, MLS, AISHELL-3, Zeroth-Korean** | CC BY 4.0 / Apache 2.0 — usable, but speech-only, not singing |
| **Audacity / Praat / Sonic Visualiser binaries** | GPL — you *may* redistribute under GPL terms (with source), but you cannot link them into a non-GPL Cadence binary |
| **aubio** | GPL-2.0-or-later — **viral** |
| **Essentia** | AGPL-3.0 — **network copyleft**; avoid |

---

## 3. Verified beginner content for deck authoring

### 3.1 Breathing mechanics — what actually moves

**Primary source: University of Iowa Voice Academy, "Auditorium"** (https://voice-academy.uiowa.edu/node/46 ✅). Direct quotes on a voice-friendly inhalation:

> "Breathe in through the nose to warm and moisten air. **Shoulders should not move upward, and upper chest remains still.** Diaphragm (area just above the navel) expands. Abdominal muscles (around and below the navel) relax. Your intercostals (or muscles between your ribs) in your sides and back expand as the lungs fill with air."

**Deck-ready facts:**

| Fact | Source |
|---|---|
| Lungs have no muscle of their own; the **diaphragm descends** on inhalation, creating negative pressure that draws air in. Lungs do not actively suck air | Physiology consensus; consistent with UIowa + NCVS |
| On a healthy singing inhale: **lower ribs expand sideways and backwards**, abdomen relaxes outward, **shoulders stay down**, upper chest stays quiet | UIowa Voice Academy ✅ |
| The **intercostals in the sides and back** expanding is the specific sensation to teach — not "push your belly out" | UIowa Voice Academy ✅ |
| **"Breathing into your stomach" is a misconception.** You breathe into the lower lobes of the lungs, which pushes the diaphragm down | Widely stated in pedagogy; consistent with UIowa mechanics |
| "Breath is the generator that powers the engine of the voice" — full effective breathing gives power, energy, resonance and flexibility | UIowa Voice Academy ✅ |
| **Don't push from the throat.** "Disconnecting your speech from your breath forces you to 'push' words out from the throat" | UIowa Voice Academy ✅ |
| **Aspirin/NSAIDs are a singer-specific hazard.** NCVS: "Singers should avoid aspirin products at all times… These agents thin the blood and predispose one to sustain a vocal fold hemorrhage." Acetaminophen is acceptable | NCVS Self-Help ✅ |
| Audible gasping on the inhale indicates pharyngeal/laryngeal constriction | Bel Canto Vocal Studio guide ⚠️ (commercial, but mechanistically sound and consistent with UIowa) |

**Appoggio** (Italian, "to lean"): keeping the ribcage expanded as if still inhaling while you exhale and phonate, to maintain steady subglottal pressure. Classical term; contemporary coaches say "keep the ribs buoyant" or "lean out while you phrase." ⚠️ **Note:** "appoggio" has no single peer-reviewed definition — treat it as a pedagogical term, not a measurable quantity. Hixon (2006) is cited for the claim that professional singers maintain greater rib-cage expansion during phonation; ⚠️ I could not verify that citation independently.

**Two breathing faults worth cards** (from a commercial but mechanistically careful guide — ⚠️ secondary source):
- *Collapsing pattern*: belly pushes out on inhale but ribs don't expand; belly collapses the instant you sing. Cause = misunderstanding "belly breathing."
- *Paradoxical pattern*: stomach pulls **inward** during inhalation. Most problematic; often from trying to "push from the diaphragm." Requires one-to-one retraining.

### 3.2 The 5 core SOVT exercises — exact instructions

**Why they work — Titze (2006), JSLHR 49(2):448–459, verbatim from the fetched abstract:**

> "A semi-occlusion in the front of the vocal tract (at the lips) heightens source–tract interaction by raising the mean supraglottal and intraglottal pressures. Impedance matching by vocal fold adduction and epilarynx tube narrowing can then make the voice more efficient and more economic (in terms of tissue collision)."

**The six simultaneous effects — Titze (2018), *Journal of Singing* 74(3):311–312, verbatim:**

1. "The upper portion of the vocal fold is spread apart, proportional to the steady pressure that is built up in the supraglottal vocal tract, behind the semi-occlusion."
2. "The medial surfaces of the vocal folds can become parallel without pressing the vocal folds together if cricothyroid and thyroarytenoid muscle activities are balanced."
3. "Phonation threshold pressure is lowered with parallel and slightly separated vocal fold surfaces."
4. "Vocal fold vibrational amplitude and collision forces are reduced with slightly separated vocal folds, allowing lung pressure and fundamental frequency to be taken high in a pitch glide. The stretching of the vocal folds strengthens the vocal ligament for better control of, and access to, high pitches."
5. "The first resonance frequency is lowered to around 200 Hz, which means that the lower-frequency harmonics can benefit from vocal tract acoustic inertance in a range from 200–1500 Hz. The approximately equal reinforcement of harmonics helps to avoid register instabilities and supports mixed registration."
6. "The acoustic inertance of the vocal tract also lowers the phonation threshold pressure."

**The self-regulation insight (Titze 2018):** "The beauty of the exercises is that most of these effects occur simultaneously without much voluntary adjustment. **The system self-regulates.**"

**Straw specs (Titze 2018, verbatim):** "the diameter is the most critical component. A small diameter produces the greatest flow resistance, and hence the greatest oral pressure. A longer tube produces slightly more acoustic inertance, but the effect is secondary." And: "the material of the straw or tube (plastic versus glass) matters little." Pinching a plastic straw regulates resistance further. Multiple parallel thin straws (start with 3, work down to 1) give variable resistance.

**Titze (2020), JSLHR 63(8):2589–2596:** "theory predicts that the length of a tube or straw does not matter if the inner diameter is on the order of **3 mm or less**."

**The five exercises:**

| # | Exercise | Exact instructions | Intraoral pressure rank (Maxfield 2015, PMC4970513) |
|---|---|---|---|
| 1 | **Humming** (`/m/`, `/n/`, `/ŋ/`) | Lips lightly together, teeth slightly apart, tongue resting low. Hum at a comfortable middle pitch. UIowa: "Think of humming as a vocal fold massage." ~1 min, then glide up in pitch and back down to a low hum. Take new breaths to keep the hum going | **Lowest** (♀ /m/ 0.069, /n/ 0.062 kPa; ♂ /m/ 0.079, /n/ 0.085 kPa). ~half the pressure of the smallest oral semi-occlusion |
| 2 | **"ng" hum** (`/ŋ/`) | Back of tongue raised to touch the soft palate, as in "sing" without the "si". Same pitch/glide pattern. Narrow vowel that keeps chest and head balanced rather than pulling hard either way | Not measured separately in Maxfield; nasal continuants are the low-pressure group |
| 3 | **Lip trill** | Lips loosely closed, then let the airstream flutter them — like a horse blowing, or a "raspberry" without the tongue. **Do not** squeeze the lips to force the flutter; that raises tension. Keep the jaw loose. Pitch-glide low→high→low | **Mid-high** (♀ 0.340, ♂ 0.518 kPa). Sensitive to how tightly the lips close |
| 4 | **Tongue trill** | Tongue tip behind the upper front teeth, let the airstream roll it — a Spanish/Italian "rr". Sustain on pitch, then glide | **Mid** (♀ 0.340, ♂ 0.380 kPa). ⚠️ **5 of 20 subjects could not produce it at all** even with coaching — do not make it a required exercise |
| 5 | **Straw phonation** | **Titze's own regimen (2010, verbatim):** "vocalize into a thin straw (like a stirring straw) several times a day for **2–5 minutes**. First do a pitch glide, from as low as you can to as high as you can. After a few repetitions, try to build progressively larger **hills** with the pitch and loudness of your voice. We call these hills **accents**. After you have practiced the accents for a minute or two… vocalize your favorite song through the straw. It is important that **no air escapes around the straw between your lips, and that no air escapes through your nose. If you pinch your nose, the sound should not change.** And, all your accents should be **belly accents, not throat accents**." | **Highest of the common set.** Thin straw (3.5 mm ID, 14.1 cm): ♀ 0.475, ♂ 0.597 kPa. Straw-in-water (5 mm ID, 36 cm, 7 cm submerged): ♀ 0.840, ♂ 1.123 kPa — the highest of all 13 |

**Ranking of all 13 gestures by intraoral pressure (Maxfield, Titze, Hunter & Kapsner-Smith 2015, PMC4970513) — stable cross-gender order:**

> straw-in-water > raspberry (tongue-between-lips) > thin straw > {lip trill, /v/, tongue trill, /β:/, /z/, /ʒ/} > large straw > /u/ > /m/, /n/

Measured range: **0.1–1.0 kPa**. Individual variation was large (♂ 0.03–1.74 kPa, ♀ 0.03–1.15 kPa). The authors call this a **preliminary ranking**: adding subjects or repetitions could move middle-ranked gestures by 1–2 positions, and intraoral pressure alone does **not** equal clinical/training effectiveness.

**Which to start a beginner on:** `/m/` or `/n/` hum (lowest pressure, universally achievable) → lip trill → thin straw. Skip tongue trill initially (5/20 failure rate) and raspberry (3/20 failure rate).

**Resistance tuning (The Informed SLP, Straw Phonation 101 ✅):**
- Too easy → thinner straw, longer straw, or dip the end 1–2 inches into water
- Straining / can't finish → wider straw, shorter straw, or remove from water
- Posture: head and neck neutral, **no chin drop**; ears, shoulders, hips aligned; relaxed, not rigid

**Additional verified details from Straw Phonation 101:** hold a single vowel through the straw ~15 s, rest 5 s, repeat ~3×; pitch glides stretched to 10–15 s each, both directions. "You'll know you're doing it right if you can feel the vibration in your face."

### 3.3 Standard beginner warm-up sequence (order matters)

**Evidence for duration — Ragsdale, Marchman, Bretl et al., "Quantifying Subjective and Objective Measures of Singing After Different Warm-Up Durations," *Journal of Voice* 36(5):661–667 (2022); DOI 10.1016/j.jvoice.2020.08.005, online 2020-09-02.** ✅ Abstract fetched.

- 9 participants (6 first-year, 3 second-year classical voice performance majors)
- Compared 0, 5, 10, 15-minute warm-ups, one week apart
- **EASE (Evaluation of the Ability to Sing Easily) scores improved after 5 and 10 minutes vs 0 and 15 minutes** (total EASE P=0.029; Rasch P=0.044)
- **Highest fundamental frequency increased for female participants after both 5 and 10 minutes** (P=0.017)
- **Delayed perceptual analysis: no significant differences** between durations, for either self-ratings or 4 blinded expert listeners
- Authors' own conclusion: "This **pilot study** demonstrates the immediate self-perceived benefit…"

⚠️ **Flag for your deck:** n=9, all classically trained, pilot study. The finding is "5–10 minutes is enough and 15 adds nothing *perceived*," not "5–10 minutes is optimal." Do not overstate.

**Corroborating study (straw phonation, 20-minute exposure-response):** PTP decreased significantly after straw phonation and **reached its minimum at 10 minutes** (P<0.001), then stayed stable. Traditional singing exercises showed no PTP change but improved f0 and shimmer at 15–20 min. ⚠️ Authors not captured in my search; **verify citation before using in a card.**

**Recommended sequence (order: breath → SOVT → sirens → scales → vowels → songs).** This order is a pedagogical consensus, not a trial-tested protocol. Estill, Complete Vocal Technique, Speech Level Singing, Somatic Voicework and classical training all open with a partly-closed sound.

| Step | Min | Exercise definition |
|---|---|---|
| **1. Breath** | 0–2 | 4–6 slow silent nasal inhales, 360° lower-rib expansion, shoulders down, upper chest still. Then 3× sustained `/s/` hiss (target 10–15 s) keeping lower ribs open. UIowa drill: count "one", "one two", … up to 20 on one breath, noticing how much air each length needs |
| **2. SOVT** | 2–4 | 1 min closed-mouth hum at comfortable pitch ("vocal fold massage"). Then lip trills or thin-straw phonation, 2 octaves of gentle glides through the middle of your range. Straw: 2–5 min total per Titze |
| **3. Sirens** | 4–6 | **Vocal siren 1-5-1**: a slow smooth glide from the bottom of your range to the top and back, on `/u/` ("oo") or `/ŋ/` ("ng"). ~2–3 s up, 2–3 s down, ×5. Narrow vowels keep chest and head balanced. **Do not push the top** — goal is one smooth connected arc |
| **4. Scales** | 6–10 | **5-note ascending/descending scale** (1-2-3-4-5-4-3-2-1), moved up by semitone or whole tone. Syllables: `mah` or `nay`, or the Italian vowel series `mee-may-mah-moh-moo`. Also the **1-3-5-3-1 arpeggio**. Volume: conversational |
| **5. Vowels** | 10–13 | The five-note scale on the full Italian vowel series `mee, may, mah, moh, moo`. The `/m/` gets the folds vibrating with good closure before the vowel arrives. Run the full series over one scale, up and back down. Trains you to hold one steady forward sensation as the vowel changes |
| **6. Song** | 13–20 | One verse of your song, in your key. Then cool down: 1 min of descending lip trills or humming |

**Why the vowel series works (mechanistically):** `/i/` in "mee" produces a **higher second formant (F2)**; `/u/` in "moo" produces a **lower** one. Singing them in sequence over the same scale trains you to hold one steady forward sensation as the vowel shape changes. ⚠️ This formant explanation is sound (Sundberg; Titze's F0–F1 work) but the specific "forward placement" framing is a teaching image, not a physical claim — the sound does not literally move.

**Cool-down evidence (Ragan 2016, *Journal of Voice*):** 68–74% of classically trained female singers reported improvement on self-assessed vocal measures after a structured cool-down; but expert listeners identified the cool-down week only **46%** of the time — statistically indistinguishable from chance. ⚠️ Treat cool-down as reasonable practice, **not** an established necessity. I did not verify the Ragan citation directly.

**"Messa di voce"** — verified definition (Merriam-Webster + Wikipedia ✅): "the singing of a gradual crescendo and decrescendo on a long sustained tone," from 18th-century bel canto, Italian literally "placing of the voice." **Not** to be confused with *mezza voce* (half voice). Research definition (Yadav, Cabrera & Kenny, *J Voice* 2015, 29(5):646.e11-21): "sustaining a single pitch with a linear change in loudness from silence to maximum intensity and back to silence again, with **time symmetry** between the two parts." **It is explicitly an ADVANCED technique** — Wikipedia: "widely considered an advanced vocal technique… the only feature of the note being sung that should change is the volume, not the pitch, intonation, timbre, or vibrato." **Do not put messa di voce in a beginner deck as a core exercise**; if included, mark it advanced. Titze, Long & Shirley studied its crescendo/decrescendo symmetry (JASA 1999, 105(5):2933–2940). Gentle versions are used in voice therapy for nodules and polyps.

**Vocal Function Exercises (Stemple et al. 1994) — the clinical 4-step protocol**, verified from a PMC article (PMC6207476 ✅) describing the standard protocol:

1. **Warm-up:** sustain a nasalised `/i/` as long as possible on **F4 for women** (comfortable note for men)
2. **Upward glide:** on `/o/` with an SOVT posture (expanded pharynx, narrowed labial aperture, sympathetic vibration felt on the lips), lowest → highest note. Syllable "whoop" is also recommended
3. **Downward glide:** same posture, highest → lowest. Syllable "boom" is also recommended. **Goal: traverse the range without a pitch break**
4. **Adductory power:** sustain five notes — **C4, D4, E4, F4, G4 for women** — as long as possible on `/o/`, SOVT posture

Rules: **as softly as possible**; each exercise twice consecutively; **twice daily**. Track maximum phonation time (MPT) in a written log. ⚠️ **This is a clinical voice-therapy protocol, not a beginner self-study routine.** It was designed for dysphonia and presbyphonia. If you include it, label it clearly and note it is normally supervised by an SLP.

### 3.4 Vocal registers — definitions, passaggio, and breaks

**The four laryngeal mechanisms (Henrich 2006; Echternach & Herbst et al., *Sci. Rep.* 2024 ✅):**

| Mechanism | Also called | Physiology | Pitch range |
|---|---|---|---|
| **M0** | Vocal fry, pulse, strohbass | Vocal folds slack; the whole fold vibrates; very low pulse rate | Below your lowest M1 note |
| **M1** | Chest voice, modal, heavy, thick | Vocal folds **short and thickened, vibrating along their whole width**. TA (thyroarytenoid) dominant, CT involved | Your speaking range |
| **M2** | Head voice, falsetto, light, thin, *voix mixte* (classical) | Vocal folds **long and thin, vibrating only at their edges** — less mass, fewer overtones. TA partly deactivated; CT dominant | The upper range |
| **M3** | Whistle register, flageolet, flute | Vocal folds nearly fully closed with high tension; only a very small part vibrates, **mucosa only** | ~1000–5000 Hz+ |

**Critical correction for your deck:** **"Chest voice" and "head voice" are misnomers.** As one well-sourced explainer puts it: the higher notes of M1 don't vibrate in your chest at all. Many pedagogues criticise the terms because *all* registers originate in laryngeal function; the vibrations felt in the chest or head are **resonance phenomena**, and should be described in terms of resonance, not registers. Prefer **modal / M1** and **falsetto / M2** in card wording, with the popular names as aliases.

**Mixed voice is NOT a fifth register.** It is M1 and M2 coordinated so that the switch between them is inaudible. A "belt mix" and a "classical mix" are both blends but balance the registers differently.

**Whistle register (M3) onset is genuinely disputed** — Echternach & Herbst et al. 2024, verbatim: "There is no clear definition of the actual range and mechanism of that register: **Garnier et al. found a transition to the whistle register already between the pitches D#5 and D6, while some authors only speak about a transition at ca. C6, and Titze would only call it whistle register from and above F6.**" ⚠️ **Flag this in your deck as unresolved.** High sopranos (f0 ~1000–1600 Hz) are acoustically characterised by "a strong fundamental and weak overtones," which justifies classifying them as a separate mechanism.

**Passaggio — Miller's figures (via Wikipedia "Passaggio" ⚠️, citing Richard Miller, *The Structure of Singing*):**

| Voice type | Primo passaggio | Secondo passaggio |
|---|---|---|
| Soprano | E♭4 | F♯5 |
| Mezzo-soprano | E4 | E5 or F5 |
| Contralto | G♯4 or A4 | D5 |
| **Tenorino** | E4 | A4 |
| **Tenore leggiero** (di grazia) | E♭4 | A♭4 |
| **Spieltenor** | E♭4 or D4 | A♭4 or G4 |
| **Tenore lirico** | D4 | G4 |
| **Tenore lirico spinto** | C♯4 | F♯4 |
| **Tenore robusto / drammatico** | C4 | F4 |
| **Heldentenor** | C4 | F4 |
| **Lyric baritone** | B3 | E4 |
| **Dramatic (Verdi) baritone** | B♭3 | E♭4 |
| **Bass-baritone** | A3 | D4 |
| **Lyric bass** | A♭3 | D♭4 |
| **Basso profondo** | G3 | C4 |

Miller also posits that "many sopranos experience an additional pivotal point midway in the long middle register around **C♯5**," with lower-middle below and upper-middle above.

⚠️ **Three caveats you must include:**
1. **The number of male passaggi is disputed.** James Stark (*Bel Canto: A History of Vocal Pedagogy*) notes that "Miller, who visited numerous Italian voice studios, describes male voices as having a primo passaggio and a secondo passaggio… However, he cites **no published literature** regarding this theory, and most written sources discuss only **one** passaggio in male voices and two in females."
2. **The two female passaggi are widely agreed upon** (one chest→middle, one middle→head).
3. Individual voices vary by a few semitones; transitions move with vowel, volume and training. **Training does not move the passaggio much — it changes how audible it is.**

**Approximate Hz for the common passaggi** (derived from the verified frequency table; A4=440):

| Point | Note | Hz |
|---|---|---|
| Bass primo | A♭3–A3 | 207.65–220.00 |
| Baritone primo | B♭3–B3 | 233.08–246.94 |
| Tenor primo (lyric) | D4 | 293.66 |
| Soprano/mezzo primo | E♭4–E4 | 311.13–329.63 |
| Bass secondo | D♭4–D4 | 277.18–293.66 |
| Baritone secondo | E♭4–E4 | 311.13–329.63 |
| Tenor secondo (lyric) | G4 | 392.00 |
| Mezzo secondo | E5–F5 | 659.26–698.46 |
| Soprano secondo | F♯5 | 739.99 |

**What a "break" is:** As pitch rises, the vocal folds lengthen, tension increases, and thickness decreases — all three change continuously. If a singer **holds any one of these factors constant**, laryngeal function becomes static and a break occurs, with an obvious change of tone quality. The break is the audible failure to negotiate that transition, not a structural limit. It happens when muscle balance and acoustics both change in the same few notes and the singer adjusts for neither. **A break is feedback, not failure.**

**Muscle pairs:** **TA (thyroarytenoid)** — inside the folds, shortens and thickens them → chest. **CT (cricothyroid)** — stretches/lengthens them → head. Above the passaggio, if CT doesn't engage, sound goes breathy or thin; if TA clings too long, you strain or flip. Goal: train both to hand off and blend.

**Three onsets (verified, from a pedagogy source ⚠️):**
- **Balanced onset** — simultaneous gentle airflow + fold closure. **Best default, especially through the passaggio.**
- **Aspirate onset** — air before sound ("h" feeling). Useful as a temporary safety shortcut for nervous beginners; risky if overused (weakens closure).
- **Glottal onset** — hard "catch" in the throat. **Avoid through the passaggio**; tends to create more cracks and fatigue.

### 3.5 Formants and vowel modification

**What a formant is:** Vocal folds produce a harmonic series (the *source*). The vocal tract — pharynx, mouth, nasal cavity — acts as a set of resonant filters (the *filter*) that selectively amplifies certain harmonics. Those amplification peaks are **formants**. The first two formants (F1, F2) primarily determine which vowel you hear. Formant frequencies depend on vocal tract **shape**, not on the pitch you're singing.

**Two independent axes — a critical distinction for cards:**
- **Harmonics** are set by the vocal folds. They move when pitch moves.
- **Formants** are set by the vocal tract shape. They stay put when pitch moves.

**Test you can put on a card:** Close your glottis, shape a vowel with your mouth, and flick or tap the fleshy part of your chin or cheek — you hear the first vowel formant. Whisper a vowel and you hear the second vowel formant. Whisper them in order from brightest to darkest — ee, eh, ah, oh, oo — and **the pitch descends with each vowel**.

**The singer's formant — Sundberg (1974), JASA 55:838–844 ✅, verbatim:** "The 'singing formant' is a high spectrum envelope peak near **2.8 kHz** characteristic of vowel sounds produced in **male Western opera and concert singing**." Rather independent of vowel quality and pitch.

**The three anatomical conditions (Sundberg 1974, verbatim):**
1. "The cross-sectional area in the **pharynx must be at least six times wider** than that of the larynx tube opening. If so, the larynx tube is acoustically mismatched with the rest of the vocal tract, and **an extra formant is added** to the vocal tract transfer function."
2. "The **sinus Morgagni must be wide** in relation to the rest of the larynx tube. This may tune the frequency of the extra formant to a value between the frequencies of the third and fourth formants in normal speech."
3. "The **sinus piriformes must be wide**. This reduces the frequency of the fifth formant to about 3 kHz."

X-ray studies of raised vs lowered larynx showed these three conditions may be fulfilled **when the larynx is lowered**. So: "the larynx lowering, typical of male professional singing, seems to explain the 'singing formant'."

**Important nuances (do not oversimplify on cards):**
- The 2.8 kHz peak is sometimes described more loosely as "2–4 kHz" or "2400–3200 Hz" — these are ranges around the same feature.
- **A raw 3 kHz peak is not the same as a singer's formant.** Sundberg's later work (KTH QPSR 1995) argues for defining it as an *exceptionally high* envelope peak — i.e. the difference between observed and predicted level must exceed a minimum. Reasons: vocal loudness changes spectral balance; and formant *spacing* affects levels (if the separation between two formants decreases by one octave, both gain 6 dB and the valley between gains 12 dB). So `[i:]` will show a stronger apparent 3 kHz peak than `[u:]` **for purely acoustical reasons**, not because the singer is better.
- **High sopranos generally do not produce the classic clustered singer's formant.** They tend to use **formant tuning** instead. Absence of a cluster peak in a high soprano recording is expected, not a problem.
- **Breathy or pressed phonation cannot produce a singer's formant.** A singer producing a breathy sound (jazz) or a tense/pressed sound cannot generate the necessary harmonic content.
- **It is not a quality score.** The singer's formant prominence ratio (SPR) is a descriptive measurement, not a verdict. "Whether more is desirable depends entirely on the voice, the repertoire, and the artistic goal."

**Why vowels change shape at high pitch:** F1 for most vowels sits around 300–900 Hz. A soprano singing above ~F5/G5 (700–800 Hz) has a **fundamental higher than F1** — the first harmonic can no longer be boosted by the first formant, so the vowel identity is carried by the higher formants, and the ear can no longer clearly identify the vowel. This is why very high female notes "don't sound like a vowel anymore." **Vowel modification (vowel tuning)** means adjusting the vocal tract shape so that formants track the fundamental — classically, narrowing toward more closed/rounded shapes as pitch rises.

**Common modification mappings (pedagogy consensus ⚠️, not trial-tested):**
- `ah` → `uh`
- `ee` → `ih`
- `oo` → `uh` or `ʊ`

Rule: **over-modifying causes dullness — always keep the base vowel color.** Vowels like `ah` (as in "cat") and `ee` get closed or spread in the upper range, making the break worse; modify toward neutral or rounded vowels near and above the passaggio.

**The "ng" / "mum" trick:** `/ŋ/` and `/m/` are **nasal continuants** — the lowest-pressure SOVT gestures (Maxfield 2015: ♀ /m/ 0.069, /n/ 0.062 kPa). Singing teachers use them to elicit "sympathetic vibrations of facial tissues, which the singer can then associate with vocal tract shapes that are advantageous to a more strongly resonant vocal tone" (Maxfield 2015 introduction, verbatim). The "mum" trick: hum on `m`, feel the buzz at the lips/face, then open to a vowel while **keeping the same buzz sensation**. Because nasals are semi-occluded, they also raise supraglottal pressure, lower PTP, and reduce collision — the same mechanism as straw phonation but at the gentlest end of the range.

⚠️ **Honest framing:** "forward placement" / "singing in the mask" is a **teaching image, not a physical claim.** The sound does not literally move; the balance of resonance shifts. Card wording should say so.

### 3.6 Vocal range reference — verified numbers

**Typical ranges (Wikipedia "Voice type", drawing on McKinney 1994; cross-checked against musictheoryprint.com which compares Wikipedia / New Harvard Dictionary / Grove ✅):**

| Voice type | Typical range | Hz | Semitones | Extreme (rare, best singers) |
|---|---|---|---|---|
| **Soprano** | C4–C6 | 261.63–1046.50 | 24 | A3–F6 |
| **Mezzo-soprano** | A3–A5 | 220.00–880.00 | 24 | F3–C6 |
| **Contralto** | F3–F5 | 174.61–698.46 | 24 | D3–B♭5 |
| **Countertenor** | E3–E5 | 164.81–659.26 | 24 | varies |
| **Tenor** | C3–C5 | 130.81–523.25 | 24 | B♭2–F5 |
| **Baritone** | A2–A4 | 110.00–440.00 | 24 | F2–C5 |
| **Bass** | E2–E4 | 82.41–329.63 | 24 | C2–G4 |
| **Treble** (boy soprano) | A3–F5 | 220.00–698.46 | 20 | A3–C6 |

**Choir parts (SATB) are narrower:** Soprano C4–G5 · Alto G3–D5 · Tenor C3–G4 · Bass F2–D4.

⚠️ **Flags for your deck:**
- **Sources disagree by up to 10 semitones on the top note of the soprano.** Do not present any table as authoritative.
- The Chinese-language Wikipedia summary gives **different** opera-system figures: soprano C4–C6, mezzo A3–A5, contralto **F3–E5**, tenor **B2–A4**, baritone **G2–F4**, bass E2–E4. ⚠️ Reconcile before publishing.
- **"Alto" is a choir part, not a voice type.** Technically "alto" is a designated vocal line in choral music; its range suits mezzo-sopranos (the most common female voice type) better than true contraltos. True contraltos are rare.
- **Range does not determine voice type.** Verbatim (Wikipedia "Voice type", translated): "vocal range itself cannot determine a singer's voice type… more important than range are the **tessitura** — the range where the voice is most comfortable — and the **timbre**." A mezzo who reaches C6 is not automatically a soprano.
- **Typical = about two octaves; every type spans 24 semitones.** Neighbouring types overlap heavily: soprano/mezzo share C4–A5; tenor/baritone share C3–A4; baritone/bass share A2–E4.
- **Range vs tessitura:** range = every note you can sing; tessitura = the region where you could sing all day. Voice type combines range, tessitura and timbre.
- **Untrained adult comfortable range: ~1.5–2 octaves.** Trained choir/pop: ~2–2.5. Trained solo/classical: ~2.5–3. 3+ octaves usually involves falsetto or whistle register.
- **The passaggio is a better clue to voice type than your highest note.** A baritone and a tenor may both reach A4, but the baritone's shift comes 2–3 semitones lower.
- Reference anchors: C4 = middle C ≈ 262 Hz (piano key 40 of 88). C5 = tenor high C ≈ 523 Hz. C6 = soprano high C ≈ 1,047 Hz. **The two "high Cs" are different pitches** — a common beginner confusion.
- Tenor scores may use a treble clef with a small 8 underneath, meaning notes sound an octave lower than written.
- **Male and female rows are roughly an octave apart** — bass↔alto, baritone↔mezzo, tenor↔soprano — which is why a man and woman can sing "the same" melody an octave apart.
- Bass range E2–E4 is exactly the span of a guitar's open strings. Baritone's top note A4 is the 440 Hz tuning note.

### 3.7 Vocal health — verified guidance and myth-busting

**Hydration:**

| Claim | Source |
|---|---|
| "Most physicians recommend **32 ounces per day as a minimum — 64 ounces is better**" | NCVS Self-Help ✅ |
| "Start with eight 8 oz glasses a day, but base water needs on temperature, altitude, body build, metabolism, clothing, physical activity, and other environmental or physiological factors" | NCVS Vocal Hygiene (MT) ✅ |
| "Drink plenty of water, especially when exercising. If you drink caffeinated beverages or alcohol, balance your intake with plenty of water." | NIDCD ✅ |
| Rule of thumb: **"drink enough to 'pee pale'"**; ½ body weight in ounces per day | NATS Southern conference PDF ⚠️ (secondary) |
| **Timing matters:** "a sip right before you sing feels nice, but **the water you drank this afternoon is what helps**" | findkaraoke.net ⚠️ (commercial, but physiologically correct — systemic hydration, not topical) |
| **30% humidity or higher** recommended; humidifier especially important in winter / dry climates | NCVS ✅ **and** NIDCD ✅ (both independently) |

⚠️ **Caffeine caveat:** A 2023 systematic review found **no voice measure was harmed by caffeine**, while voice clinics, ASHA and NCVS still warn it dries you. NCVS's own framing: "drinks with caffeine *dehydrate* instead of *rehydrate*" and "if you can't give up coffee… you need to replace the fluids you've lost." ⚠️ I did not verify the 2023 review directly. Card wording should be: "caffeine is not proven harmful to the voice, but it does not hydrate — pair it with water."

**Warm-up duration:** 5–10 minutes is the evidence-supported range (Ragsdale et al. 2022, n=9 pilot). Going past 15 minutes risks tiring the voice rather than preparing it. A heavily used professional voice may need more; a recreational singer less. **A 2-minute hum before practice is enough**; a full routine is for performances and long rehearsals.

**Warning signs — NIDCD, verbatim ("How do you know when your voice is not healthy?"):** If you answer "yes" to any of these, you may have a voice problem:
- "Has your voice become hoarse or raspy?"
- "Have you lost your ability to hit some high notes when singing?"
- "Does your voice suddenly sound deeper?"
- "Does your throat often feel raw, achy, or strained?"
- "Has it become an effort to talk?"
- "Do you find yourself repeatedly clearing your throat?"

**When to see a doctor:**
- **NIDCD: "You should see your doctor if your voice has been hoarse for more than three weeks, especially if you haven't had a cold or the flu."** Also immediately if: coughing up blood, difficulty swallowing, a lump in your neck, pain when speaking or swallowing, difficulty breathing, or **losing your voice completely for more than a few days.**
- **NCVS: "More than two weeks of hoarseness or voice changes should be checked by a physician. Nearly all viral illnesses resolve within this time period. Chronic pain with speaking should always be investigated."**
- **ASHA: "anyone who has hoarseness or other symptoms of vocal strain for longer than 2 weeks should seek an evaluation from an ear, nose and throat doctor."**
- **ASHA (nodules/polyps page): "You should see a doctor if your voice has been hoarse for more than 2 to 3 weeks."**
- ⚠️ **The sources disagree: 2 weeks (NCVS, ASHA) vs 3 weeks (NIDCD).** For a beginner deck, use **"more than 2–3 weeks"** and cite both. Most acute laryngitis resolves in 1–2 weeks.

**When to stop, immediately:**
- **Any pain.** "A warm-up should feel easy. If it hurts, stop." Singing through pain is not training.
- **Strain, squeeze, or tightness** in the throat during SOVT or sirens.
- Voice disappearing mid-phrase.
- Sudden voice loss after shouting — possible **vocal fold hemorrhage**. Henry Ford Health (Dr. H. Sibley): "If you are shouting and your voice suddenly cuts out, you may have had a vocal hemorrhage. In that case, try to avoid talking until you can see a doctor." Continued voice use can turn the bruise into a blood blister, which can evolve into a polyp requiring surgery.
- "**DO NOT SPEAK IF IT HURTS**" (NATS Southern preventative maintenance program ⚠️)

**Two types of vocal fatigue (NCVS, verbatim):** "Investigators hypothesize that two distinct types of vocal fatigue occur: **muscle fatigue** and **tissue fatigue**."
- **Muscle fatigue** = muscles over-used, like any muscle. Described as "a tight or sharp pain in a **diffuse** area of the throat." Remedy: work with a vocologist on exercises; reduce muscle tension; improve breath support.
- **Tissue fatigue** = "excessive destruction of the cells composing vocal fold tissues." Described as "a raw or sore feeling in a more **localized** area — **right behind the Adam's Apple**." Remedy: vocal hygiene — hydration, breath support, removing irritants.

This distinction is an excellent card: the *location* of the discomfort tells you which kind it is.

**Myth-busting — verified:**

| Myth | Verdict | Evidence |
|---|---|---|
| **"Don't clear your throat"** | ✅ **TRUE** | NCVS: "Avoid throat clearing — this action is damaging to the delicate vocal fold tissues. Try sipping water instead to clear mucus." ASHA: "Throat clearing can irritate your throat further. Instead, take a sip of water." NCVS MT page lists throat clearing among activities that "may damage the vocal folds." Alternative: a **silent cough** — make the sound "huh" with a burst of air but no voice |
| **"No whispering"** | ✅ **TRUE, with nuance** | NIDCD: "Avoid using the extremes of your vocal range, such as screaming or whispering. Talking too loudly and too softly can both stress your voice." ASHA: "Don't whisper… Whispering can also strain your voice." Henry Ford: whispering "can actually strain your vocal cords." **The nuance:** Sataloff et al. (*Journal of Singing* 2019) found that in the majority of cases whispering produced laryngeal configurations "probably more traumatic to the vocal folds than normal speech," **but** in some patients whispering did not appear more traumatic, and 14 of their patients had no true vocal fold contact during whispered speech. Their own conclusion: "we consider our study inconclusive… we are less certain than we used to be that whispering is contraindicated for all patients on voice rest." ⚠️ **Deck wording:** "Whispering is usually not safer than soft normal speech — speak softly instead. The evidence is not unanimous." |
| **"Vocal fry is damaging"** | ❌ **MYTH as stated** | NCVS (Titze, Guzman & van Mersbergen, 2026-07-29): "vocal fry in speech is **not so much a vocal health issue as an intelligibility and cognitive burden issue**." The argument is communication theory: carrier frequency should be ≥10× the modulation frequency; with a 10–15 Hz phoneme rate, f0 should be ~100 Hz or higher. At a 50 Hz fry pulse rate, carrier and modulation interfere → ambiguity → higher cognitive load on the listener. Fry also sits at the bottom of the range, limiting prosodic variation, and reduced aerodynamic activity limits intensity variation. **Vocal fry is a normal register**; SLPs use it deliberately as a therapeutic task. Its use for very low pitches is legitimate. The authors themselves say intelligibility and listening effort are "areas needing much research" — so this is a **theory, not a test result** |
| **"Whisper to rest your voice"** | ❌ **MYTH** | See above. NCVS also notes: if a person has **muscular** vocal fatigue, "whispering would not allow the muscles to rest and would be of no benefit." Real voice rest = talk less, and when you do, use a soft, relaxed **normal** voice |
| **"Total silence heals vocal nodules"** | ❌ **MYTH** | Sataloff et al. 2019: "Absolute voice rest is also **not** the proper treatment for vocal nodules, which are products of voice abuse (phonotrauma) and misuse. Although silence minimizes abuse temporarily, it is unnecessary; and **lesions will return if absolute voice rest is used alone** without addressing underlying, causal behaviors." Nodules resolve with proper voice use and should be treated with voice modification + relative voice rest |
| **"Long voice rest is always good"** | ❌ **MYTH** | Henry Ford (Dr. Sibley): "Rarely will voice rest last more than two weeks… **Beyond that, your muscles get weaker, which can cause more problems when you start speaking again.**" Also: "Often, vocal strain develops because of the way you're using your voice box… In those cases, vocal rest can be **counterproductive**. 'If you get out of practice using your voice, it can make things worse.'" |
| **"Menthol cough drops soothe the voice"** | ❌ **MYTH — actively harmful** | NCVS MT page: "Do not use teas or cough drops that contain **menthol, eucalyptus, or benzocaine** prior to singing; these products **numb the vocal tract to the point where one cannot feel soreness**." (Cites Cazden) |
| **"Aspirin is safe for singers"** | ❌ **MYTH** | NCVS: "Singers should avoid aspirin products at all times… These agents thin the blood and predispose one to sustain a vocal fold hemorrhage, particularly if coupled with excessive voice use or with improper voice use. Tylenol (acetaminophen) is acceptable." NCVS MT page adds: "Consult with a health professional before using excessive amounts of non-steroidal anti-inflammatory drugs (aspirin, ibuprofen, naproxen, etc.), as they can have drying effects." |
| **"Dairy causes vocal problems"** | ⚠️ **PARTLY TRUE, individual** | NCVS MT page: "Consuming dairy products and chocolate **may alter mucus viscosity, promoting cough in some individuals**." Not a universal rule |
| **"Warm-ups prevent injury"** | ⚠️ **UNPROVEN** | The evidence that warm-ups improve *perceived ease* is reasonably consistent. The evidence that they *prevent injury* is plausible but **not established by controlled trials** |
| **"Warm-ups extend your range"** | ❌ **MYTH as stated** | Warm-ups do not directly extend range; they let you access the range you already have. A note that felt impossible cold often works after 10 minutes. Real range growth comes from technique built over months |

**Vocal nodules and polyps — ASHA, verified:**
- **Nodule ≈ a callus. Polyp ≈ a blister.** Both are benign growths; not cancerous.
- Nodules form **in pairs**, one on each fold, at the point where the folds slap together hardest (roughly the midpoint of the vibrating edge). Repeated collision thickens the surface tissue.
- Polyps are softer, blister-like or stalk-like, usually **on one fold only**. Can follow a **single violent event** — a screaming match, a coughing fit, a rock concert sung with a cold. Less likely to disappear on their own once mature.
- Cysts are closed sacs beneath the surface, usually one-sided, deeper — rarely respond to voice therapy alone.
- **Symptoms (ASHA verbatim):** "a 'rough' voice · a 'scratchy' voice · a harsh-sounding voice · breathiness · feeling like you have a 'lump in your throat' · hoarseness · less ability to change your pitch · neck pain · shooting pain from ear to ear · voice and body tiredness."
- **Causes (ASHA verbatim):** "Long-term vocal abuse can cause polyps… But polyps may happen after just one instance of vocal abuse, like yelling at a concert. Smoking cigarettes for a long time, thyroid problems, and reflux may also cause polyps." Vocal abuse factors: "allergies · drinking caffeine and alcohol, which dries out the throat and vocal folds · overusing your voice (for example coaching, cheerleading, or talking loudly) · **singing** · smoking · tense muscles."
- **Diagnosis requires laryngoscopy, ideally stroboscopy.** "The sound of a hoarse voice cannot tell you which lesion is present."
- **Treatment:** nodules usually managed first with voice therapy; polyps and cysts more often need microsurgery if they don't settle. Surgery removes the lesion but not the habit that formed it, so voice therapy is bundled with any operation to lower recurrence risk.
- **Antibiotics have no role** in ordinary hoarseness or vocal fold lesions — laryngitis is almost always viral and nodules are not infections. ⚠️ (secondary source)
- ⚠️ **Do not put a nodule self-diagnosis tool in your app.** Only a scope can diagnose. Cards should teach warning signs and "when to see an ENT," not diagnosis.

**Other verified health facts:**
- Smoking is the leading cause of laryngeal cancer. NCVS: "Smoking marijuana may be even more devasting to the voice — as much as **20 times** worse than cigarettes." ⚠️ This figure comes from NCVS without a citation; treat as NCVS's assertion, not an established fact.
- GERD/LPR: hoarseness from GERD is typically **worse in the morning and improves throughout the day** (NIDCD). NCVS lifestyle advice: no food or alcohol within 2–3 h of sleeping; limit coffee, chocolate, spicy/fatty foods, carbonated drinks, alcohol; quit smoking; eat moderate amounts; avoid tight waist clothing; stay upright after eating; elevate the head of the bed.
- NIDCD: "Avoid mouthwash or gargles that contain alcohol or irritating chemicals."
- NIDCD: "Avoid cradling the phone when talking… can cause muscle tension in the neck."
- NIDCD: "Consider using a microphone when appropriate."
- NIDCD: "Avoid talking in noisy places. Trying to talk above noise causes strain on the voice." (The Lombard effect.)
- NIDCD: "Get enough rest. Physical fatigue has a negative effect on voice."
- Voice Academy / Titze: better to **speak for short periods and take short breaks** than to speak for long periods and take long breaks. The recommendation is "talking for 10 minutes then resting for 10 minutes rather than talking for 30 minutes and resting for 30 minutes." (Titze's finding, via Voice Academy)
- An estimated **17.9 million adults** in the US report problems with their voice (NIDCD).
- Teachers are **32 times more likely** than people in other professions to have voice disorders (Univ. of Iowa / NIDCD grant announcement, EurekAlert).
- **Vocal folds vibrate ~100×/second for a typical adult man, ~200×/second for a woman.** (secondary source ⚠️)

### 3.8 Ten common beginner mistakes, with corrections

| # | Mistake | Why it's wrong | Correction | Source |
|---|---|---|---|---|
| 1 | **Singing from the throat** | "Talking from the throat, without supporting breath, puts a great strain on the voice" | "Support your voice with deep breaths from the chest, and don't rely on your throat alone" | NIDCD ✅ (verbatim) |
| 2 | **Raising the shoulders when inhaling** (clavicular breathing) | Shoulders moving up and upper chest moving means you're not filling the lower lungs; creates neck/shoulder tension that carries into phonation | "Shoulders should not move upward, and upper chest remains still." Feel lower ribs expand sideways and backwards | UIowa Voice Academy ✅ (verbatim) |
| 3 | **Pushing chest voice up past the passaggio** | If TA clings too long above the shift, you strain or flip. Pushing gives sharpness at the passaggio | Let the voice turn over. Use SOVT (lip trill / straw) through the zone; modify vowels toward rounded shapes; aim for a **balanced onset** | Passaggio pedagogy ⚠️ + Titze 2018 point 5 ✅ |
| 4 | **Jaw tension** | Excess tension impedes free breath flow and interferes with optimal muscle function; adds burden to articulators | UIowa: "release the lower jaw by saying 'ouch.'" Warm up articulators — "little, but often." Check: can you wiggle your jaw freely mid-note? | UIowa Voice Academy ✅ |
| 5 | **Tongue tension** | Tongue tension pulls on the larynx via the hyoid; raises the larynx and constricts the pharynx | UIowa relaxation sequence: "let your tongue hang out over your front teeth and lower lip. Move the tongue slowly in and out until you feel the tension release." Also: gently massage the muscles under the chin | UIowa Voice Academy ✅; NATS Southern PDF ⚠️ |
| 6 | **Over-blowing air / over-inhaling** | Over-inflation creates tension. Taking a huge breath and trying to last as long as possible is worse than taking a small one and singing well | "If you can't keep your ribs expanded while singing… Try inhaling to only **60–70% capacity**." UIowa negative practice: compare a big breath held for as long as possible vs a 12-beat note — notice which is freer | Bel Canto Vocal Studio ⚠️; UIowa "Just Breathe" ✅ |
| 7 | **Collapsing the ribs the moment you start singing** | Immediate collapse = unstable subglottal pressure, premature breathlessness, compensatory throat effort. This is "the collapsing breathing pattern" | Keep the ribs expanded and suspended during phonation — that is the mechanical basis of appoggio. Drill: hiss `/s/` 10–15 s while keeping lower ribs open. If the ribs collapse before the air runs out, that's the gap to close | Bel Canto Vocal Studio ⚠️; appoggio consensus |
| 8 | **Audible, gasping inhalation** | Indicates constriction in the pharynx and larynx. That tension carries into phonation → pressed, strained tone | Open the mouth wider on the inhale; inhale through nose **and** mouth simultaneously. UIowa: "Breathe in through the nose to warm and moisten air." Practice lying down first | Bel Canto Vocal Studio ⚠️; UIowa ✅ |
| 9 | **Throat clearing** | "Damaging to the delicate vocal fold tissues" — repeated clearing or coughing causes trauma | Sip water, or swallow. Alternative: a **silent cough** — "huh" with a burst of air but no voice | NCVS ✅, ASHA ✅ (verbatim) |
| 10 | **Skipping the warm-up / starting at your loudest or highest note** | Cold folds need more pressure to vibrate. "Stiff folds need more pressure from your lungs before they will vibrate at all" | Always start in the middle of your voice and work outward. Even 2 minutes of humming before practice helps. Use SOVT as the on-ramp, not open vowels | findkaraoke ⚠️, vocalhabit ⚠️, UIowa ✅ |

**Two more worth cards:**

| # | Mistake | Correction | Source |
|---|---|---|---|
| 11 | **Breathing "into your stomach" / trying to "push from the diaphragm"** | You breathe into the **lower lobes of the lungs**; the diaphragm descends as a result. Forcing can produce the *paradoxical* pattern (stomach pulling inward on inhale) — the most problematic fault, driving pressed phonation and fatigue | Pedagogy consensus; UIowa mechanics ✅ |
| 12 | **Forcing a lip trill or tongue trill** | Squeezing the lips to force the flutter raises tension and defeats the purpose. **5/20 people cannot produce a tongue trill at all** | Maxfield 2015 ✅ |

### 3.9 Basic music theory a singer needs

**Solfège syllables — verified from Open Music Theory (CC BY-SA 4.0) ✅, verbatim:**

> "The syllables *do*, *re*, *mi*, *fa*, *sol*, *la*, and *ti* (pronounced **doe, ray, me, fah, sew, lah, and tea**) can be applied to the first seven notes of any major scale; these are analogous to the scale degrees 1̂, 2̂, 3̂, 4̂, 5̂, 6̂, and 7̂. The last note is *do* (1̂) because it is a repetition of the first note. Because *do* (1̂) changes depending on what the first note of a major scale is, this method of solfège is called **movable *do***. This is in contrast to a **fixed *do*** solmization system, in which *do* (1̂) is always the pitch class C."

**The three parallel naming systems (OMT, verbatim table):**

| Scale degree | Solfège | Scale-degree name |
|---|---|---|
| 1̂ | *do* | Tonic |
| 2̂ | *re* | Supertonic |
| 3̂ | *mi* | Mediant |
| 4̂ | *fa* | Subdominant |
| 5̂ | *sol* | Dominant |
| 6̂ | *la* | Submediant |
| 7̂ | *ti* | Leading tone |
| 8̂ / 1̂ | *do* | Tonic |

**Why the names are what they are (OMT):**
- *dominant* — inherited from medieval theory; refers to the importance of the fifth above the tonic
- *mediant* — means "middle"; the mediant sits between tonic and dominant
- *super-* = "above"; supertonic is a second above the tonic (the only "super-" interval)
- *sub-* = "below"; subtonic, submediant, subdominant are the **inversions** of supertonic, mediant, dominant
- **Leading tone** is a **half step** below the tonic; **subtonic** is a **whole step** below it

**Major scale intervals — OMT, verbatim:** "A major scale is an ordered collection of half (H) and whole (W) steps with the ascending succession **W‑W‑H‑W‑W‑W‑H**." Named for the first note (which is also the last), including any accidental.

**Semitone ratio:** `2^(1/12) ≈ 1.0595`. Octaves double; semitones multiply.

**Movable vs fixed do:**
- **Movable do** — *do* is always the tonic of the current key; syllables describe each note's *role*. Common in the UK, US, Kodály teaching. Because *do* moves, **do–mi is always a major 3rd and ti always leads to do, in every key.**
- **Fixed do** — *do* is always C, whatever the key. Standard in France, Italy, Spain, much of Latin America; many American conservatories use French-style fixed do.
- **"ti" vs "si":** both used. English-speaking movable-do systems often use "ti" (from Sarah Glover and John Curwen, 19th century) so each syllable starts with a different letter. Fixed-do countries generally use "si."
- **Chromatic syllables:** raised notes take an "i" vowel, lowered notes an "e" (or "a" for *re*). Ascending from do: **do, di/ra, re, ri/me, mi, fa, fi/se, sol, si/le, la, li/te, ti.** So a raised 4th is *fi*; a lowered 7th is *te*.
- **Minor keys:** two conventions. *La-based minor* keeps the relative major's do (minor starts on la). *Do-based minor* makes the minor tonic do and alters the 3rd, 6th, 7th (me, le, te). **Check which your teacher/exam uses.**

**Curwen hand signs (Kodály):** do = fist · re = flat hand angled up · mi = flat hand palm down · fa = thumb pointing down · sol = open hand palm in · la = relaxed hand drooping · ti = index finger pointing up. Tendencies: do stable/home · re moves to do or mi · mi stable (part of tonic chord) · fa falls to mi · sol stable, strong · la falls to sol · ti rises to do. ⚠️ Hand-sign details vary by Kodály variant; verify against your chosen curriculum before putting them on cards.

**The 5-note warm-up pattern — important correction:**
The standard beginner 5-note warm-up is **1-2-3-4-5-4-3-2-1** (do-re-mi-fa-sol-fa-mi-re-do), moved up by semitone or whole tone. ⚠️ **This is diatonic, not pentatonic.** A common conflation. The **major pentatonic** scale is **1-2-3-5-6** (do-re-mi-sol-la) — it omits 4 and 7, the two half-step tendency tones. Ableton Learning Music covers pentatonic in its advanced section. If your deck says "5-note pentatonic warm-up," it is almost certainly wrong; call it a **5-note diatonic scale** or a **1-3-5-3-1 arpeggio** (the other common beginner pattern, which bridges chest and head without demanding full vocal production).

**Key signatures of the common warm-up keys — verified:**

| Key | Accidentals | Notes | Relative minor |
|---|---|---|---|
| **C major** | none | C D E F G A B | A minor |
| **G major** | 1♯: F♯ | G A B C D E F♯ | E minor |
| **D major** | 2♯: F♯, C♯ | D E F♯ G A B C♯ | B minor |
| **A major** | 3♯: F♯, C♯, G♯ | A B C♯ D E F♯ G♯ | F♯ minor |
| **E major** | 4♯: F♯, C♯, G♯, D♯ | E F♯ G♯ A B C♯ D♯ | C♯ minor |
| **F major** | 1♭: B♭ | F G A B♭ C D E | D minor |
| **B♭ major** | 2♭: B♭, E♭ | B♭ C D E♭ F G A | G minor |
| **E♭ major** | 3♭: B♭, E♭, A♭ | E♭ F G A♭ B♭ C D | C minor |

**Order of sharps:** F, C, G, D, A, E, B. **Order of flats:** B, E, A, D, G, C, F (the reverse). Mnemonics: "Father Charles Goes Down And Ends Battle" (sharps) / "Battle Ends And Down Goes Charles's Father" (flats).

**Two rules to identify a key:**
- **Sharps:** find the **last** sharp, go **up one half step** → that's the major key. (2 sharps, last is C♯ → up a half step is D → D major.)
- **Flats:** find the flat **second from the right** → that's the major key. (3 flats B♭, E♭, A♭ → second from right is E♭ → E♭ major.) One flat is F major — learn it by heart.
- **Relative minor:** count **down three half steps** from the major tonic. From C, three half steps down is A.
- ⚠️ **A key signature alone does not settle the tonic** — relative major and minor share signatures. Don't assume "no sharps means C major."

**Why these keys for warm-ups:** Semi-tone movement up a 5-note scale is the standard warm-up mechanic; C, G, D, A, F and B♭ cover the comfortable ranges of most voice types and keep the pattern within reach. ⚠️ This is pedagogical convention, not a researched recommendation — flag as convention.

**Reference anchors for cards:**
- C4 = middle C ≈ 262 Hz, piano key 40 of 88
- A4 = 440 Hz (the tuning standard), piano key 49
- C5 = tenor high C ≈ 523 Hz
- C6 = soprano high C ≈ 1,047 Hz
- **The two "high Cs" are different pitches** — a classic beginner confusion
- Bass range E2–E4 = exactly a guitar's open-string span
- Baritone's top note A4 = the 440 Hz tuning note
- Tenor scores may use a treble clef with a small 8 underneath → sounds an octave lower than written

---

## 4. Beginner practice routine

### 4.1 Daily 18-minute session (absolute beginner)

Structure follows the evidence-based order from §3.3. Total 18 min; a 15-min version drops step 6.

| Min | Block | Exactly what to do | What to check |
|---|---|---|---|
| **0:00–2:00** | **1. Breath** (2 min) | 4–6 slow, **silent** nasal inhales. Feel lower ribs expand sideways and backwards into your hands; shoulders stay down, upper chest still. Then 3× sustained `/s/` hiss, target 10–15 s each, **keeping lower ribs open the whole time**. Then the UIowa count drill: say "one" on one puff; then "one two"; build to 10, 15, 20 — notice how much air each length needs | If the hiss wobbles, your support is inconsistent. If your ribs collapse before the air runs out, that's the gap to close. If you gasp, your throat is too tight |
| **2:00–5:00** | **2. SOVT** (3 min) | 1 min closed-mouth hum at a comfortable middle pitch ("vocal fold massage"). Then lip trills (or thin-straw phonation) — gentle glides over ~2 octaves through the middle of your range, 4–5 reps. Optional: straw "hills" (progressive pitch+loudness accents) for 1 min | Should feel **easy**. Buzz at the lips/face. If it hurts or squeezes, stop and rest. Don't force the top of the range |
| **5:00–7:00** | **3. Sirens** (2 min) | **Vocal siren 1-5-1** on `/u/` ("oo") or `/ŋ/` ("ng"): slow smooth glide from the bottom of your comfortable range to the top and back. ~2–3 s up, 2–3 s down. 5 reps | One smooth connected arc. **No pushing at the top.** If you hear a flip or crack, narrow the range and go again more gently |
| **7:00–11:00** | **4. Scales** (4 min) | **5-note ascending/descending scale** 1-2-3-4-5-4-3-2-1 on `mah` or `nay`. Start at a comfortable low note; move up by a semitone after each rep; stop when it stops feeling easy. Then the **1-3-5-3-1 arpeggio**, same procedure | Volume conversational, not loud. Watch for the note going sharp (pushing) or sagging flat (under-supported) at the top |
| **11:00–14:00** | **5. Vowels** (3 min) | The 5-note scale on the Italian vowel series `mee, may, mah, moh, moo`, one vowel per scale, up and back down. Then one full series over a single scale, changing vowel on each note | Keep one steady "buzz" sensation as the vowel changes. `/i/` (mee) is brighter, `/u/` (moo) darker — you're holding the *sensation* constant, not the sound |
| **14:00–17:00** | **6. Song** (3 min) | One verse of your song, in your key, at conversational volume. If the song's top note is above your comfortable top, transpose it down | Stop if anything hurts. Don't practise the hardest phrase first |
| **17:00–18:00** | **7. Cool-down** (1 min) | Descending lip trills or humming, 1 min, gentle | Optional — reasonable practice, not an established necessity (Ragan 2016) |

**Non-negotiable rules for every session:**
1. **Drink water through the day, not just before you sing.** The water you drank this afternoon is what helps.
2. **Stop immediately on pain.** A warm-up should feel easy.
3. **Start in the middle of your voice and work outward.** Never start at your highest or loudest note.
4. **No throat clearing** — sip water or swallow.
5. **Same time of day, same conditions** when you're measuring progress.

**Two-day minimum, five-day ideal.** The literature on spaced practice (Ebbinghaus onward) favours short daily sessions over long occasional ones. Ten focused minutes a day trains the ear faster than a rare hour.

### 4.2 8-week progression

**Weeks 1–2: Breath and SOVT only.** Total 10–12 min/day.
- Blocks 1 and 2 only. Add blocks 3 (sirens) in week 2.
- **Goal:** silent inhale with 360° lower-rib expansion, shoulders down, no gasp. Sustained `/s/` hiss reaching 10 s, then 15 s, without the ribs collapsing.
- **Self-check:** record yourself; you should not hear the inhale.
- **Do not** touch songs yet. You are building the generator.

**Weeks 3–4: Add range work.** 12–15 min/day.
- Blocks 1–4. Introduce the 5-note scale on `mah`, then `nay`.
- **Goal:** one smooth connected siren across your comfortable range with no flip. 5-note scale stable in pitch through your middle range.
- **Self-check:** use a pitch monitor (Singing Carrots Pitch Monitor, free, client-side) and note where you drift sharp or flat. High notes tend sharp when pushed; low notes tend flat without support.
- **Milestone:** measure your range once, at the same time of day after the same warm-up. Write it down.

**Weeks 5–6: Vowels and the passaggio.** 15–18 min/day.
- Blocks 1–6. Add the full Italian vowel series.
- **Goal:** hold one steady buzz sensation across `mee-may-mah-moh-moo`. Identify where your own voice changes gear — your passaggio.
- **Self-check:** if you crack or flip at a specific note, that is your passaggio. Do **not** avoid it — practise *through* it with lip trills and `ng`, at low volume, with a balanced onset. Narrow the range if needed and widen it over days, not minutes.
- **Watch for:** jaw and tongue tension. Add the UIowa relaxation sequence (tongue hang, jaw release, under-chin massage) before block 2 if you notice it.

**Weeks 7–8: Songs and consistency.** 18–20 min/day.
- Full routine. Work one song, in your key, transposed to fit your comfortable range.
- **Goal:** a verse sung with the same easy feeling as your warm-up. Breath support steady through a full phrase.
- **Self-check:** record a verse in week 7 and again in week 8. Compare. Progress you can't hear in the moment is often audible across two weeks.
- **Re-measure range** at the end of week 8, same conditions as week 3.

**Do not expect:** range extension in 8 weeks. Warm-ups let you *access* the range you have; real range growth comes from technique built over months. Ten thousand hours applies to singing too.

**Escalation triggers — stop and see a doctor:**
- Hoarseness lasting more than **2–3 weeks** (NCVS/ASHA say 2; NIDCD says 3)
- Losing your voice completely for more than a few days
- Pain when speaking or swallowing; chronic pain with speaking
- Difficulty swallowing; a lump in your neck; difficulty breathing
- Coughing up blood
- Sudden voice loss after shouting → possible vocal fold hemorrhage; avoid talking until you see a doctor
- **Any** of the six NIDCD warning signs in §3.7

**What this routine cannot do:** it cannot replace a teacher. A qualified teacher hears habits you cannot hear from inside — jaw-driven lip trills, sirens that skip the break, hums that are actually squeezes. Free resources are an excellent start; lessons solidify. If you are a professional voice user, or have any history of vocal injury, work with a voice teacher and, where needed, a speech-language pathologist.

---

## 5. Unverified / flagged items — read before authoring

| Item | Status |
|---|---|
| Hixon (2006) — "professional singers maintain greater rib-cage expansion during phonation" | ⚠️ Cited by a commercial guide; **not independently verified** |
| "20 minutes → PTP minimum at 10 min" straw-phonation study | ⚠️ Real study (BVS/PubMed 29422371) but **authors not captured**; verify citation |
| Ragan (2016), *Journal of Voice* — cool-down study (68–74% self-reported improvement; experts 46% = chance) | ⚠️ **Citation not verified directly** |
| Savareh et al., *J Voice* 37(6) 2023 — infrahyoid EMG drop after 20-min SOVT warm-up | ⚠️ **Not verified**; small study, male singers only |
| Motel, Fisher & Leydon (2003) — soprano PTP *rises* after warm-up | ⚠️ **Not verified directly**; interesting counter-evidence worth checking |
| Georgalas et al. (2023) — caffeine systematic review | ⚠️ **Not verified directly** |
| Alves et al. (2019) — hydration systematic review | ⚠️ **Not verified directly** |
| Rubin et al. (2006), *J Voice* — laryngeal hyperfunction during whispering (69% squeezed harder) | ⚠️ **Not verified directly**; Sataloff 2019 ✅ is the better-verified source |
| NCVS claim: marijuana "as much as 20 times worse than cigarettes" | ⚠️ NCVS states it **without a citation** — present as NCVS's assertion, not established fact |
| Wikipedia "Passaggio" / "Voice type" / "Vocal register" pages | ⚠️ Fetch failed on this date (likely rate-limiting). Content confirmed via search snippets + two independent corroborating sources. **Re-fetch before publishing** |
| Khan Academy "Music: Singing Techniques and Tips" | ❌ **Could not find.** Appears only on a low-quality aggregator. Do not cite |
| "Singing for Beginners" (Berklee, Coursera) | ⚠️ Listed on an aggregator; **not confirmed** on Coursera. Verify before recommending |
| "The Science of Singing" (Univ. of Edinburgh) | ⚠️ Same — unconfirmed |
| VoCo Vocal Coach | ⚠️ **iOS only, no feedback, no progress tracking, "requires existing knowledge—not beginner-friendly"** per Singing Carrots. Recommend as a reference tool at most |
| Vocal Image | ⚠️ **Primarily a speaking/communication coach**, not singing. Recommend with caveat or omit |
| `sevcag/pitch-detection` (C++) license | ⚠️ **Not confirmed.** Verify before any use |
| Chinese Wikipedia opera-system ranges (contralto F3–E5, tenor B2–A4, baritone G2–F4) | ⚠️ **Differ from** the English table. Reconcile before publishing a range chart |
| NIDCD/NCVS/ASHA disagree on the hoarseness threshold (3 wk vs 2 wk vs 2–3 wk) | ⚠️ **Genuine disagreement.** Use "more than 2–3 weeks" and cite both |
| Whisper safety | ⚠️ **Evidence not unanimous** (Sataloff 2019: "we consider our study inconclusive"). Present as "usually not safer than soft normal speech," not "always harmful" |
| Appoggio | ⚠️ Pedagogical term with **no single peer-reviewed definition**. Not a measurable quantity |
| "Forward placement" / "singing in the mask" | ⚠️ **Teaching image, not a physical claim.** The sound does not literally move; the resonance balance shifts |
| M3 / whistle register onset | ⚠️ **Genuinely disputed**: D♯5–D6 (Garnier) vs ~C6 vs F6+ (Titze). Flag as unresolved on the card |
| Number of male passaggi | ⚠️ **Disputed.** Miller cites no published literature for male primo passaggio (per Stark) |
| "5-note pentatonic warm-up" | ⚠️ **Almost certainly a misnomer.** The standard 1-2-3-4-5-4-3-2-1 warm-up is **diatonic**. Pentatonic is 1-2-3-5-6 |

---

## 6. Implementation notes for Cadence

1. **Reference tones: synthesize, never bundle.** `f = 440 × 2^((midi−69)/12)`. Zero licensing risk, exact, and trivial. Add a soft attack/release envelope to avoid clicks, and consider adding a few harmonics so the tone is easier to match by ear than a pure sine.

2. **Pitch detection: `github.com/meteuix/vst3go/v2/pkg/dsp/pitch` (MIT).** It is the only Go module found that covers all three of: YIN detection, pitch-preserving time-stretch (your speed control), and pitch shifting. `Detector` is allocation-free in `Process` — good for real-time.

3. **Playback: `github.com/gopxl/beep` (MIT)** over Oto. Use `ResampleRatio` for speed changes; combine `Stretch` (from vst3go) with a resampler for pitch-preserving tempo change.

4. **Avoid GPL/AGPL in the binary.** aubio (GPL-2.0-or-later) and Essentia (AGPL-3.0) are both viral. Praat is GPL-3.0-or-later — use it as an external tool via `sendpraat`, never linked.

5. **For "match the pitch" cards**, be aware of octave errors: a learner singing C4 an octave off has still matched the pitch class. Show the note name *and* octave, and let the app decide which to grade on.

6. **Pitch-detection caveat from NCVS** (Palaparthi & Titze, 2026-09): time-domain and cepstrum methods can find a missing fundamental where frequency-domain methods fail. Worth a read before you tune detection thresholds for low notes.

7. **If you ever want bundled vocal audio**, the only clean options are: (a) Freesound CC0 items fetched individually, (b) `bigsoundbank.com` CC0 items, (c) Univ. of Iowa MIS for *instrument* reference notes (permissive but not a named license), or (d) record your own and release under CC0.

8. **Deck text licensing:** Open Music Theory content → CC BY-SA 4.0, so attribute and license your adaptation the same way. NIDCD → public domain (US), cite NIH Pub. No. 14-5160. NCVS/ASHA → link and cite, do not copy. Peer-reviewed papers → cite facts, paraphrase.

9. **A "when to see a doctor" card belongs in the deck** as a hard rule, not a footnote. And the app should not attempt vocal-fold diagnosis — only warning signs and referral.
