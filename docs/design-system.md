# Yauli Design System

Source of truth for the values below is `frontend/static/style.css` (CSS
custom properties in `:root`). If this doc and the CSS ever disagree, the CSS
wins — update this file to match it, not the other way around.

Current palette/type/layout was adapted from a Claude Design mockup
("Timeline Line", 2026-07-21) into the app's real Go/htmx templates and
`style.css`; see git history around that date for the full set of follow-up
fixes (font self-hosting, connecting-line timeline, responsive sidebar,
htmx-powered day switching).

## Brand Personality

Yauli is a modern parenting companion.

The interface should always feel:

* calm
* warm
* trustworthy
* joyful
* uncluttered
* premium
* approachable

Avoid bright, saturated children's-app colors.

The design should feel closer to Apple Health, Headspace or Calm than to a toy store.

---

## Typography

Two families, loaded as self-hosted variable-font files
(`frontend/static/fonts/`) rather than from a font CDN — a cross-origin font
fetch on every full-page navigation made `font-display`'s swap/fallback
decision depend on that request's latency each time, causing an
intermittent layout shift. Both use `font-display: optional`, so a font that
isn't ready in time just doesn't apply for that page view rather than
swapping in later and causing a reflow.

**Sora** (`--font-display`) — headings, the KPI numbers on the daily report
card, dialog titles, the navbar wordmark. Weights 600–800, always bold
(700–800) in practice.

**Nunito Sans** (`--font-body`) — everything else. Weight 400 for body copy,
600–700 for emphasis and most UI labels.

Fall back stack for both: `-apple-system, BlinkMacSystemFont, "Segoe UI",
Roboto, sans-serif`.

---

## Brand Colors

### Primary — Teal

```
--color-teal: #5FBCB0
```

Represents trust, calm, care, growth. Use for: primary buttons, active
navigation, links, selected controls, focus rings, timeline connectors, and
— doubling as the nappy event color — nappy icons/markers.

Teal is the dominant brand color. Primary CTAs (the "+ Add Event" button,
dialog submit buttons) use a soft two-stop gradient toward this color
(`linear-gradient(155deg, color-mix(in srgb, var(--color-teal) 88%, white),
var(--color-teal) 70%)`) with a matching soft colored shadow and a subtle
inset highlight — see "Gradients" under Design Principles before assuming
gradients are banned outright.

### Secondary — Blue

```
--color-blue: #3D7A9C
--color-heading: #2C5C77   /* a darker, separate shade for headings */
```

Represents reliability, stability, professionalism. `--color-blue` is used
for links, the navbar wordmark's "Yau", and stat/label accents. `--color-heading`
is a distinct, darker blue used specifically for `h1`/`h2` and the daily
report's title — don't conflate the two; they're intentionally different
shades of the same hue.

Blue should rarely be used for call-to-action buttons.

### Accent — Coral

```
--color-coral: #E2694A
```

Represents warmth, love, feeding, positive attention. Also doubles as the
temperature/health event color and the navbar wordmark's "li". Use sparingly
— it should never dominate the interface.

---

## Neutral Colors

```
--color-bg:            #FAF6F1   /* default app background, never pure white */
--color-surface:       #FFFDFA   /* cards, dialogs, form fields */
--color-bg-secondary:  #F3EEE5   /* grouped/muted backgrounds */
--color-border:        #EDE2D6   /* subtle borders and dividers */
```

Prefer whitespace over borders; when a border is needed, it should be this
subtle warm neutral, not a cool gray.

---

## Text Colors

```
--color-text-primary:   #3A332C
--color-text-secondary: #6B7280
--color-text-muted:     #9C9184
```

Never pure black.

---

## Event Colors

| Event       | Token                     | Color     |
|-------------|---------------------------|-----------|
| Nappy       | `--color-event-nappy`     | `#5FBCB0` |
| Feed        | `--color-event-feed`      | `#E8A87C` |
| Solids      | `--color-event-solid`     | `#78A66A` |
| Pump        | `--color-event-pump`      | `#D9946A` |
| Bath        | `--color-event-bath`      | `#6FAAD1` |
| Sleep       | `--color-event-sleep`     | `#B99BD1` |
| Observation | `--color-event-observation` | `#9CAF88` |
| Growth/weight | `--color-event-weight`  | `#8FB8D6` |
| Temperature/health | `--color-event-health` | `#E2694A` |
| Medication/vaccine/other | `--color-event-medication` | `#C67F8E` |

Each has a soft tint derived via `color-mix()` (`--card-bg-*`, ~20% of the
event color mixed into `--color-surface` in light mode, ~28% mixed into the
dark background in dark mode) — used for the timeline's icon-marker
backgrounds and the add-event category picker cards. Never hardcode a
one-off tint; add a `--card-bg-*` token instead so light/dark stay in sync.

Medication uses a calm dusty rose so it remains distinct from the coral
temperature/health event while retaining the same warm, low-saturation visual
language. Medicine, vaccine, and other items share one event color because
they are kinds within the same Medication event, not separate timeline event
types. A Medication event uses one standard timeline row, summarizes all of
its items in the detail, and opens the standard event editor.

Small Medication labels use `--color-medication-text` (`#A85878` in light
mode and `#D18FAE` in dark mode) for readable contrast while swatches continue
to use the shared `--color-event-medication` token.

Nappy Insights uses three chart-fill tokens to distinguish wee, poo, and
mixed changes. Small labels use separate text tokens because the chart fills
do not all have sufficient contrast against the card surface:

| Use | Fill token | Text token (light / dark) |
|-----|------------|---------------------------|
| Wee | `--color-event-nappy` (`#5FBCB0`) | `--color-nappy-text-wee` (`#26776E` / `#5FBCB0`) |
| Poo | `--color-nappy-poo` (`#9C7A4E`) | `--color-nappy-text-poo` (`#76552E` / `#C6A474`) |
| Mixed | `--color-nappy-mixed` (`#C9A45C`) | `--color-nappy-text-mixed` (`#80651F` / `#C9A45C`) |

Large and blowout poo events and heavy wee labelled events use thin overlay
markers on the Nappy Insights bars. Every valid poo size uses a badge in the
selected-day list. Large
markers use `--color-nappy-large` (`#6E4E20` / `#C9A45C`); blowout markers
use `--color-nappy-blowout`, which aliases `--color-danger`; heavy wee markers
use `--color-nappy-heavy-wee` (`#17665D` / `#9BE3DA`) and match the blowout
marker thickness. Badge
backgrounds and foregrounds use the `--color-nappy-badge-neutral-*`,
`--color-nappy-badge-large-*`, and `--color-nappy-badge-blowout-*` token
pairs, each with light- and dark-mode values in `style.css`.

Feed Insights mirrors this pattern for breast/formula/expressed feeds. Its
hero caption uses its own token rather than `--color-event-feed` directly, so
the caption stays legible against the card surface the same way the Nappy
labels do:

| Use | Fill token | Text token (light / dark) |
|-----|------------|---------------------------|
| Breast | `--color-event-feed` (`#E8A87C`) | `--color-feed-text-breast` (`#A6602F` / `#E8A87C`) |
| Formula | `--color-feed-formula` (`#D97B4F`) | `--color-feed-text-formula` (`#A14E22` / `#E2A579`) |
| Expressed | `--color-feed-expressed` (`#C9A45C`) | `--color-feed-text-expressed` (`#80651F` / `#C9A45C`) |

Hero caption: `--color-feed-hero-caption` (`#B5652F` / `#E8A87C`).

Pump Insights uses `--color-event-pump` for chart fills and
`--color-pump-text` (`#9A5031` / `#D9946A`) for its hero caption and small
session tags. The separate light-mode text token maintains readable contrast
against the Insights card surface while preserving the established Pump color
for larger graphical elements.

---

## Semantic Colors

```
--color-success: #4E6D3A   /* quiet live-status indicators */
--color-warning: #F2B950
--color-danger:  #B5432A   /* delete/destructive actions */
```

The selected growth point uses `--color-growth-callout` (`#5C7F42` in light
mode, with a lighter dark-mode value for contrast). Growth chart endpoint
value callouts use the plotted line's `--color-event-weight`, while retaining
the compact y-axis label typography.

---

## Dark Mode

Every token above is redefined under `@media (prefers-color-scheme: dark)` —
background/surface flip to a warm near-black (`#1B1712` / `#26211A`), text
flips to warm off-white, and the `--card-bg-*` tints re-mix against the dark
base at a higher percentage (~28-30%) so they stay legible. Brand colors
(teal/blue/coral) themselves stay the same in both modes — only neutrals and
derived tints change. Contrast-specific text tokens, such as the Nappy
Insights label colors, may use lighter dark-mode values. Always add new
colors as tokens with both a light and dark definition; never reference a raw
hex value in a component rule.

---

## Layout

Mobile-first single column, `body { max-width: 480px }`, unchanged from
before this redesign. The one exception: the main timeline app view
(any page whose body contains `.app-layout`) switches to a sidebar + content
layout at `min-width: 900px` — day pills and the type filter become a
sticky left sidebar with full labels (icon + text, not icon-only chips), and
the "+ Add Event" button moves inline next to the content instead of
floating. Settings/login/onboarding/intro are untouched by this and stay a
single centered column at every width.

On mobile, the day/filter controls are collapsed by default behind a small
"Filters ▾" text toggle (styled like the existing `.settings-link` pattern,
not a heavy standalone button) to keep the fold-line clear for the daily
report and timeline.

Day-range switching goes through htmx (`hx-get` swapping `#timeline-workspace`)
rather than a full page load, so it feels as instant as the client-side type
filter. Browser back/forward is deliberately routed to a real full-page
reload instead (the shared `htmx-config` meta settings set
`historyCacheSize` to `0` and `refreshOnHistoryMiss` to `true`) — htmx's
own history-snapshot restore
replaces the whole document from a cache that doesn't line up with
client-side state living outside the swapped region (the day pills), which
silently broke every other cached DOM reference on the page. Don't remove
that config without re-testing back/forward thoroughly.

---

## Components

**Primary Button** (`.fab`, `.event-form button[type="submit"]`)

* soft teal gradient background, white text, soft colored shadow + inset
  highlight (see Gradients, below)

**Secondary / text-link controls**

* transparent or `--color-surface` background, `--color-heading` or
  `--color-text-secondary` text, no heavy border

**Danger Button**

* `--color-danger` background or border, used for delete/destructive actions
  only

**Cards** (daily report, settings sections)

* `--color-surface` or a tinted mix of `--color-blue`/`--color-surface`
  background, soft warm-toned shadow (`rgba(58, 51, 38, …)`, never a cool
  gray shadow), rounded corners (`0.875–1rem`), minimal/no border

**Navbar**

* `--color-surface`-tinted translucent background with backdrop blur, sticky
  to top
* brand mark: a small square logo image + a two-tone "Yau"/"li" wordmark
  (Sora, 800 weight) — 40px mark / 20px wordmark on mobile, 56px / 28px at
  the desktop breakpoint, matching the source mockup exactly
* account menu: an initial-letter avatar (first letter of the account's
  display name/email, uppercase) on a neutral circle, not an icon

**Timeline** — a connecting-line activity feed, not stacked cards

* nappy detail icons appear only for large poo, blowouts, and the heavy wee
  label; other nappy details remain text-only

* each event is a row: a right-aligned time column, an icon-marker +
  connecting-line column, and a content column
* the marker is a circle tinted with the event's `--card-bg-*`, containing
  the event's real multi-tone SVG icon (not a flattened single-tone icon —
  those partials draw with hardcoded fill/stroke colors, not `currentColor`,
  so they can't be recolored white-on-a-solid-dot the way a placeholder
  mockup icon can)
* the connecting line is `var(--color-border)`, 2px, and must span the
  row's *full* rendered height including any "Finish now" quick-action —
  that action lives inside the same content column, not as a sibling outside
  it, or the line visibly breaks/bends for in-progress events
* historical days show a "Jul 16, 11:00 AM"-style time label instead of a
  bare "11:00 AM" — the time column stacks the date above the clock within
  the same fixed width rather than widening for it, so mixing historical and
  current-day rows never bends the line
* duration events (feed, pump, sleep, and bath) show their duration on a
  dedicated detail row; completed rows append a smaller, muted
  "· ended 1:42 PM" label, including the date only when the event crosses a
  calendar-day boundary
* ongoing feed, pump, and sleep rows calculate elapsed time from the stored
  absolute start timestamp and a server-clock anchor, update it once per
  minute, and pair it with a small event-specific live label ("feeding now",
  "pumping now", or "sleeping now"); recalculation after htmx swaps or tab
  wake-up prevents timer drift without trusting a skewed device clock

**Daily Report Card**

* deterministic title with the baby's name and selected day
* exactly four KPIs, always in this order: feeds, sleep, pump, nappies
* the four columns are **fixed equal width** (`flex: 1 1 0%`, not sized from
  content) — a day with much longer numbers/detail text (e.g. "540 ml · 45
  m") must render at the exact same column widths as a day with all zeros,
  so switching days never visibly resizes the card. Count/label/detail all
  truncate with an ellipsis rather than overflow if a value is ever too long
  for its column
* the count is Sora, bold, ~2.1rem; the label is a small bold uppercase
  event-colored word; the detail line (ml / duration / "changed") is muted
  and small
* no generated prose, icons, emoji, or model-dependent state — the daily
  report is fully deterministic
* a static "Events" heading (`h2`, same Sora/heading treatment) separates
  the report card from the event list below it
* same structure for today and historical days

**Add/Edit Event dialogs**

* bottom-sheet on mobile, warm-toned backdrop (`rgba(58, 51, 38, 0.35)`) and
  shadow (`rgba(58, 51, 38, 0.18)`) — not neutral black
* category picker cards: tinted `--card-bg-*` background, **no border** (the
  tint alone reads as the card boundary)
* add/edit actions stay in a sticky bottom row while fields scroll; edit shows
  a quieter Delete beside Save, without a divider above the action row.
  Edit field groups inherit the same spacing as create forms.
  On mobile, sheets can use up to 95% of the
  visible viewport and keep the header visible. Inputs retain 40px minimum height
  and 16px text. Label groups use compact 32px-high pills with regular-weight text, subtle borders and
  a soft teal selected tint. Native checkbox/radio icons are visually hidden;
  the full pill is clickable and shows a keyboard focus ring. Wet-only nappies hide the
  disabled poo-size choices; choosing Poo or Both reveals them.
* medication item editors use the same neutral borders, teal selection controls,
  input styles, and mobile field spacing as other event forms. Medicine/Vaccine/Other
  retains native radio buttons; vaccine dose choices use compact pills. The item
  count uses a neutral badge; medication icons retain their event color.
* form fields use `--color-surface`/`--color-text-primary` explicitly, not
  the browser's native `Field`/`FieldText` system colors — those vary by
  OS/browser theme and don't match the palette
* single-line event inputs and selects share a compact `2.5rem` height,
  `0.5rem 0.7rem` padding, and `0.875rem` text with `1.25` line height;
  text areas use the same spacing and typography but remain resizable
* focus state on text/date/time/select inputs: `--color-teal` border + a
  soft `color-mix(in srgb, var(--color-teal) 18%, transparent)` ring,
  `outline: none` — not the browser default outline
* all radios and checkboxes use `accent-color: var(--color-teal)` globally
* nappy Kind and Poo size options use text without icons in create/edit forms
* event label, poo-size, and vaccine dose pills share compact sizing: `0.8125rem` text,
  a `2rem` minimum height and `0.1875rem 0.5rem` padding, with native
  controls visually hidden; pill rows do not stretch their items vertically
* keep Time and Date inputs on one responsive row in both create and edit
  flows; use the same grouped Date/Time treatment for Started and Fell
  asleep fields; preserve field order and labeling between create and edit
  forms
* Date always reads before Time, in every event form — matching how a
  timestamp is displayed everywhere else in the app (the timeline's own
  event-time-date comes before event-time-clock). This holds for both the
  simple point-in-time fields (nappy, bath, observation, temperature,
  growth) and the Started/Finished pairs (feed, pump, sleep)
* sleep create/edit forms omit the type selector; the backend derives Nap or
  Night from the sleep start time when saving
* for duration events (feed, pump, sleep), the duration slider always sits
  *before* the Started/Finished date/time fields, in both create and edit —
  never between them, never after

---

## Design Principles

Always prefer:

* whitespace over borders
* rounded corners
* soft, warm-toned shadows (`rgba(58, 51, 38, …)`, never a cool gray/black
  shadow)
* generous spacing
* simple layouts
* large tap targets
* minimal visual noise

Never use:

* neon colors
* saturated reds
* heavy shadows
* thick borders
* glossy effects
* skeuomorphic styling

**Gradients**: a plain flat fill is still the default for most controls.
The one deliberate exception is primary call-to-action buttons (the Add
Event FAB, a dialog's final submit button), which use a soft two-stop
gradient within the *same* hue (teal into teal, never two different colors)
plus a matching soft colored shadow and a faint inset highlight. That's a
considered accent for the single most important action on a screen, not a
general license for gradients — don't extend it to secondary buttons, cards,
or backgrounds.

The interface should always feel peaceful and reassuring for sleep-deprived parents.

When in doubt, choose simplicity.
