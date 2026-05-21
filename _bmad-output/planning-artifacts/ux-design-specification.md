---
stepsCompleted: ['step-01-init', 'step-02-discovery', 'step-03-core-experience', 'step-04-emotional-response', 'step-05-inspiration', 'step-06-design-system', 'step-07-defining-experience', 'step-08-visual-foundation', 'step-09-design-directions', 'step-10-user-journeys', 'step-11-component-strategy', 'step-12-ux-patterns', 'step-13-responsive-accessibility', 'step-14-complete']
lastStep: 14
inputDocuments: ['_bmad-output/planning-artifacts/prd.md']
---

# UX Design Specification - bassbase

**Author:** Carl
**Date:** 2026-04-30

---

## Executive Summary

### Project Vision

bassbase is a personal bass guitar learning tracker — a purpose-built catalog replacing the spreadsheet that becomes unwieldy as repertoire grows. The UX goal is a tool that feels fast, focused, and frictionless: adding a song takes under a minute, finding what to practice takes seconds, and opening a score requires one click.

### Target Users

**Carl** — a single user; a bass guitarist actively discovering songs through YouTube, BassBuzz curriculum, and self-study. Uses the app in two modes: quick-add (just heard something, want to log it fast) and browse/practice (30 minutes free, what should I work on?). Desktop-primary, Chrome, mobile-friendly desired.

### Key Design Challenges

1. **Navigable catalog at scale** — filter and sort are the primary navigation tools; they must be visible, persistent, and instant to use
2. **11-field form that doesn't feel like a spreadsheet** — boolean flags, enum, dates, and a file path need thoughtful layout and progressive disclosure
3. **Score integration clarity** — `score_path` input and "Open Score" action should only appear when relevant (`has_music_score: true`)

### Design Opportunities

1. **Always-visible filter bar** — inline above the song list, state preserved in URL query params
2. **Progressive disclosure on add/edit forms** — score fields revealed only when has_music_score is checked
3. **Status at a glance** — Bootstrap badges for difficulty and learned status using the blues/greys palette
4. **Color palette:** Blues and greys throughout — Bootstrap `primary` (blue) and `secondary`/`dark` (grey); no warm accent colors

## Core User Experience

### Defining Experience

bassbase has two usage modes that define the entire UX: **quick-add** (I just found a song, log it fast) and **practice browse** (find what to work on tonight). Every design decision should optimize for one or both. The app should feel like a well-organized personal notebook — always ready, never in the way.

### Platform Strategy

- **Web app (MPA)** — server-rendered HTML via Go templates, Bootstrap 5
- **Primary:** Desktop Chrome; **Secondary:** Mobile (Bootstrap responsive grid handles this)
- **No offline requirement** — local network only, always-on localhost
- **URL query params** preserve filter state across navigation — no lost context on page reload
- **Minimal JavaScript** — filter/sort via form GET; no SPA complexity

### Effortless Interactions

- **Adding a song** — the form opens immediately from a persistent navbar button; auto-focus on the title field; Artist/Genre are dropdowns (no typing required for known values); Save redirects straight back to the list
- **Filtering** — filter controls sit above the list, always visible; changing any filter submits automatically (or via a single Apply button); "Clear filters" is one click
- **Opening a score** — one button per row in the song list if `has_music_score` is true; no confirmation, no modal; it just launches MuseScore

### Critical Success Moments

1. **First run** — `go run cmd/seed/main.go songs.csv` → `go run main.go` → open browser → see your full catalog. The app is immediately personal and useful.
2. **Quick-add success** — Title typed, Artist selected, Save clicked, song appears in the list. Under 60 seconds. No friction.
3. **Practice selection** — Filter to "not learned + easy" → scan 5 results → click "Open Score" → MuseScore opens. The whole flow takes under 30 seconds.

### Experience Principles

1. **Catalog first** — the song list is always the home; every action leads back to it
2. **Filters are navigation, not a feature** — always visible, always instant
3. **One click to the score** — the MuseScore launcher requires zero confirmation steps
4. **Progressive disclosure** — score-related fields appear only when a score exists; the form shows what's relevant, not everything at once
5. **Blues and greys, no noise** — the palette is calm and focused; color communicates status (difficulty, learned), not decoration

## Desired Emotional Response

### Primary Emotional Goals

- **Calm, focused productivity** — opening bassbase feels like opening a well-organized notebook; everything is where you expect it, nothing demands attention
- **Quiet ownership** — the catalog feels personal and accurate; it reflects Carl's actual musical journey, not a generic template
- **Small wins** — marking a song as learned, or seeing a filtered list of "3 easy BassBuzz songs not yet learned," delivers a subtle sense of progress and momentum

### Emotional Journey Mapping

| Moment | Desired Feeling |
|---|---|
| Opening the app | Familiar, reassuring — "my catalog is here" |
| Adding a new song | Quick satisfaction — "logged, done, back to my life" |
| Filtering to find something | Efficient, in control — "I found exactly what I wanted" |
| Clicking "Open Score" | Small delight — the moment the app transcends a spreadsheet |
| Marking a song as learned | Accomplishment — a small but real win |
| First run after CSV import | Ownership — "this is already mine" |

### Micro-Emotions

- **Confidence** over confusion — the UI makes the right action obvious at every step
- **Accomplishment** over neutrality — learned status and progress feel rewarding to track
- **In control** over overwhelmed — filters and sort are always accessible, never buried
- **Trust** over skepticism — data saved is data saved; no doubt about whether the write persisted

### Design Implications

- **Calm → blues/greys, generous whitespace, no distracting animations** — the palette reinforces focus
- **Ownership → catalog populated from day one** via CSV seed; empty-state experience is minimized
- **Accomplishment → learned songs visually distinct** (solid blue badge vs. grey outline) in the list
- **Confidence → clear affordances** — "Add Song" always visible in the navbar; filter controls clearly labeled; "Open Score" button only shown when a score path exists (no dead-end buttons)
- **In control → filter state in URL** — filters survive navigation; no lost context

### Emotional Design Principles

1. **Quiet utility over delight** — the app should feel invisible when it's working; no moments that draw attention to themselves
2. **Progress is visible** — learned status, date_learned, and filter counts make the catalog feel alive rather than static
3. **No dead ends** — every action has a clear outcome; buttons only appear when their action is valid
4. **Personal from the start** — the seeded catalog means the first experience is "here are MY songs," not an empty screen

## UX Pattern Analysis & Inspiration

### Inspiring Products Analysis

No specific app references from Carl — the guiding aesthetic is **clean and concise**: a tool that presents information clearly, gets out of the way, and doesn't require learning. This aligns with the "quiet utility" emotional goal established in step 4.

Reference patterns drawn from the genre of clean data management tools (simple admin UIs, personal productivity apps, Bootstrap-based CRUD apps):

- **Tabular list as primary view** — data-dense but scannable; sortable columns; action affordances per row
- **Persistent inline filters** — filter controls above the table, not in a sidebar or modal; always visible
- **Clean form layout** — two columns on desktop, single column on mobile; grouped logically, not alphabetically

### Transferable UX Patterns

**Navigation Patterns:**
- Fixed top navbar with primary CTA ("Add Song") always visible — one click to create from anywhere
- Row click → detail view; Edit button in detail view → edit form; back navigation returns to list with filters intact

**List/Table Patterns:**
- Sortable column headers with direction indicator (↑↓) — click to sort, click again to reverse
- Filter bar above the table: dropdowns for Artist, Genre, Difficulty; checkboxes/toggles for Learned and BassBuzz; one "Clear Filters" link
- "Open Score" button per row — visible only when `has_music_score: true`; styled as a small blue icon-button, not a full action column

**Form Patterns:**
- Two-column grid on desktop (Bootstrap `col-md-6`): left column for title/artist/genre/difficulty; right column for status flags and dates
- Score fields (`score_path`, `has_midi_score`) revealed only when `has_music_score` checkbox is checked — progressive disclosure via minimal JS or CSS
- Save → redirect to song list; Cancel → back without saving; Delete → confirmation modal (Bootstrap), then redirect

### Anti-Patterns to Avoid

- **Sidebar filters** — adds navigation complexity for a small filter set; inline is faster
- **Modal forms** — add/edit forms should be full pages, not modals; easier to fill out, easier to handle validation errors
- **Auto-dismissing toasts** — for a personal local app, a simple inline success/error message on the list or form is more reliable than floating notifications
- **Inline table editing** — overkill for 11 fields; a dedicated edit form is cleaner and less error-prone
- **Pagination** — at personal catalog scale (hundreds of songs), a single scrollable list with good filtering is preferable to paginated pages

### Design Inspiration Strategy

**Adopt:**
- Bootstrap table + card patterns as the structural foundation
- URL query params for filter state persistence
- Two-column form layout with logical field grouping

**Adapt:**
- Standard Bootstrap blue → use consistently as the primary action color (buttons, active states, learned badges); grey for secondary/inactive states
- Difficulty indicators → Bootstrap badge classes with custom grey-scale: `badge bg-primary` (Easy), `badge bg-secondary` (Medium), `badge bg-dark` (Difficult)

**Avoid:**
- Any pattern that adds a navigation layer or modal where a direct page works
- Decorative elements that don't communicate information

## Design System Foundation

### Design System Choice

**Bootstrap 5** — established component library, server-rendered template-friendly, responsive grid built in, and already specified in the PRD tech stack.

### Rationale for Selection

- **Zero JS framework overhead** — Bootstrap's HTML/CSS components work natively with Go `html/template`; no build pipeline, no npm, no bundler
- **Single developer** — Bootstrap's sensible defaults and comprehensive docs mean no time lost designing from scratch
- **Blues/greys palette fit** — Bootstrap's `primary` (blue), `secondary` (grey), and `dark` map exactly to the desired palette with CSS variable overrides only
- **Responsive for free** — Bootstrap's grid handles the desktop-primary / mobile-friendly requirement without extra work
- **Proven patterns** — table, form, badge, modal, navbar components are all production-ready and match the patterns identified in step 5

### Implementation Approach

- Import Bootstrap 5 via CDN — no local build step needed for a personal local app
- Use Bootstrap utility classes throughout — minimal custom CSS
- Go HTML templates use Bootstrap's class-based components directly in markup

### Customization Strategy

| Element | Bootstrap Class | Usage |
|---|---|---|
| Primary action buttons | `btn btn-primary` | Add Song, Save, Open Score |
| Secondary actions | `btn btn-secondary` or `btn btn-outline-secondary` | Cancel, Edit |
| Danger actions | `btn btn-danger` | Delete |
| Difficulty: Easy | `badge bg-primary` | Blue badge |
| Difficulty: Medium | `badge bg-secondary` | Grey badge |
| Difficulty: Difficult | `badge bg-dark` | Dark badge |
| Learned: Yes | `badge bg-primary` + checkmark | Solid blue |
| Learned: No | `badge bg-light text-muted` | Quiet grey |
| Navbar | `navbar navbar-dark bg-dark` | Dark grey top bar |
| Page background | `bg-light` / default white | Clean, low contrast |

Custom CSS additions (minimal):
- Score path field reveal/hide (toggle on `has_music_score` checkbox)
- Sortable column header arrow indicators

## Core User Experience

### Defining Experience

**"Filter to practice in under 30 seconds."**

The defining interaction is: open bassbase → filters remember where you left off → adjust one or two dropdowns → scan the short result list → click "Open Score" → MuseScore opens. The app disappears; the music begins.

This is the interaction that separates bassbase from a spreadsheet. Every other feature supports it.

### User Mental Model

Carl already thinks in terms of filtered lists — "show me the easy BassBuzz songs I haven't learned yet." The mental model is a filtered spreadsheet, which means zero learning curve. bassbase takes that mental model and adds one thing a spreadsheet can never do: launch the score directly.

**Current approach (spreadsheet):** Open Google Sheets → scroll or filter → find the song → manually navigate to MuseScore → find the file → open it. Slow, fragmented, context-switching.

**bassbase mental model:** One place, one flow, one click to the score.

### Success Criteria

- The filter bar is always visible — no click required to reveal it
- Changing a filter updates the list in a single page submit — no second step
- "Open Score" button is visible at a glance on each row that has a score — no opening a detail page first
- MuseScore opens with the correct file — no file browser, no navigation
- URL preserves filter state — coming back to the app resumes where you left off

### Novel vs. Established Patterns

**Established patterns used:**
- Filter bar above a data table — universally understood
- GET form submission for filter state — standard web pattern, URL-shareable
- Sortable column headers — familiar from any data table

**Novel for bassbase:**
- "Open Score" as a table row action that triggers a local OS file open — button is conditionally shown only when `score_path` is set; no dead-end interactions
- No user education needed — the button label makes the action self-evident

### Experience Mechanics

**Filter-to-Practice Flow:**

| Step | User Action | System Response |
|---|---|---|
| 1. Initiation | Opens `localhost:8080` | Song list loads with previous filter state from URL params |
| 2. Filter | Adjusts Difficulty/Learned/BassBuzz dropdowns | Form submits via GET; filtered list renders |
| 3. Scan | Reads the result list | Difficulty badges and learned status visible at a glance |
| 4. Select | Clicks "Open Score" button on a row | POST to `/songs/{id}/open-score`; MuseScore launches |
| 5. Completion | MuseScore Studio opens | App stays open in browser tab; user switches to MuseScore |

**Error cases:**
- Score path missing or invalid → inline error message: "Could not open score: [path] not found"
- MuseScore not installed → inline error: "No application found to open .mscz files"

## Visual Design Foundation

### Color System

**Palette:** Blues and greys from Bootstrap 5 defaults — no custom brand colors, no warm accents.

| Role | Bootstrap Token | Hex | Usage |
|---|---|---|---|
| Primary | `--bs-primary` | `#0d6efd` | Add Song/Save/Open Score buttons, Easy difficulty badge, Learned badge |
| Secondary | `--bs-secondary` | `#6c757d` | Cancel/Edit buttons, Medium difficulty badge, muted text |
| Dark | `--bs-dark` | `#212529` | Navbar background, Difficult difficulty badge |
| Light | `--bs-light` | `#f8f9fa` | Page background, Not-learned badge |
| White | `#ffffff` | `#ffffff` | Table/card backgrounds |
| Danger | `--bs-danger` | `#dc3545` | Delete button only — minimal use |

**Semantic mappings (no CSS overrides needed):**
- Difficulty Easy → `badge bg-primary`
- Difficulty Medium → `badge bg-secondary`
- Difficulty Difficult → `badge bg-dark`
- Learned: Yes → `badge bg-primary`
- Learned: No → `badge bg-light text-muted`

### Typography System

**Font stack:** Bootstrap 5 default — `system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`

System fonts are fast, sharp on macOS/Chrome, and reinforce the "invisible tool" feel — no web font load, no brand font requirement.

| Level | Class | Approx. Size | Usage |
|---|---|---|---|
| Page heading | `h4` | 1.5rem / 600 | "Song List", "Add Song" |
| Section label | `h6` | 1rem / 600 | Form field groups, detail section headers |
| Body | default | 1rem / 400 | Table cells, form values |
| Small/muted | `small text-muted` | 0.875rem / 400 | Dates, secondary metadata, help text |
| Badge | `badge` | 0.75em / 600 | Difficulty and learned status |

Line height: Bootstrap default (1.5) — comfortable for scanning table rows. No italics, no decorative fonts.

### Spacing & Layout Foundation

**Base unit:** 8px (Bootstrap spacer = 1rem = 16px; half-step = 8px)

**Density target:** Efficient but scannable — table rows readable without squinting; not spreadsheet-tight.

| Utility | Value | Usage |
|---|---|---|
| `py-2` | 0.5rem | Table row padding |
| `mb-3` | 1rem | Form field vertical gap |
| `mb-4` | 1.5rem | Section separation |
| `g-3` | 1rem | Grid gutter in two-column form |

**Page layouts:**
- **Song list:** Full-width table, filter bar above, no sidebar — `container` wrapper
- **Add/Edit form:** `row g-3 col-md-6` — two columns desktop, single column mobile
- **Detail view:** `col-lg-8 mx-auto` — centered, max-readable width
- **Navbar:** `container-fluid`, full-width dark bar

### Accessibility Considerations

- **Contrast:** Bootstrap 5 defaults meet WCAG AA for all primary text/background pairs; `bg-primary` badges are acceptable at badge scale on white
- **Semantic HTML:** `<table>` with `<th scope="col">`, explicit `<label>` for every form input, `<nav>` for navbar
- **Keyboard navigation:** Bootstrap's default tab order is correct; no custom focus management needed
- **Form validation:** Browser-native `required` and `type` attributes — no custom JS needed for basic validation
- **No motion:** Blues/greys with no transitions; reduced-motion concerns don't apply
- **Screen readers:** Badge text content is readable ("Easy", "Learned") — no icon-only status indicators

## Design Direction Decision

### Design Directions Explored

One direction explored — the design foundation was fully established by steps 6–8 (Bootstrap 5, blues/greys, tabular list, two-column form). Rather than generating artificial variations, the exploration produced a complete interactive HTML mockup showing all four primary screens:

- **Song List** — dark navbar, always-visible filter bar, sortable table, conditional "Open Score" button per row
- **Add Song** — two-column form with progressive disclosure (score fields and learned date hidden until relevant checkboxes are checked)
- **Song Detail** — single-column centered view, "Open Score" as primary action, status badges
- **Edit Song** — same form layout pre-populated, Delete at far right with confirmation modal

Interactive mockup: `_bmad-output/planning-artifacts/ux-design-directions.html`

### Chosen Direction

**Bootstrap 5 MPA — blues/greys, tabular catalog.**

- Song List: dark navbar (`navbar-dark bg-dark`), always-visible inline filter bar, sortable table with badge-based status indicators, conditional "Open Score" button per row
- Add/Edit: `row g-3 col-md-6` two-column desktop form, progressive disclosure for score fields and learned date, dropdowns for Artist/Genre with "+ Add new" escape hatches
- Detail: `col-lg-8 mx-auto` centered, "Open Score" as prominent top-right primary action, metadata grid, Edit/Delete at bottom
- Delete: Bootstrap modal confirmation before any destructive action

### Design Rationale

The "clean data tool" aesthetic is the correct and only direction for bassbase. It matches Carl's mental model (filtered spreadsheet + score launcher), requires zero learning curve, and aligns with the emotional goal of quiet utility over delight. No other direction was needed — the design language was fully specified before this step.

### Implementation Approach

- All screens render from Go `html/template` — no client-side routing
- Minimal JavaScript: score field toggle on `has_music_score` checkbox, learned date reveal on `learned` checkbox, sort arrow indicators on column headers
- Bootstrap 5 via CDN — no build pipeline required
- Interactive HTML mockup produced for stakeholder review and developer reference

## User Journey Flows

### Journey 1: Quick-Add (Adding a Newly Discovered Song)

*Entry: Carl hears a song and wants to log it immediately.*

```mermaid
flowchart TD
    A([Hears a new song]) --> B[Opens localhost:8080]
    B --> C[Clicks 'Add Song' in navbar]
    C --> D[Add Song form — Title auto-focused]
    D --> E[Types title]
    E --> F[Selects Artist from dropdown]
    F --> G{Artist exists?}
    G -- Yes --> H[Select from list]
    G -- No --> I[Click '+ Add new artist']
    I --> J[Artist added — back to dropdown]
    J --> H
    H --> K[Select Genre / Difficulty / Date Started]
    K --> L{Has music score?}
    L -- No --> M[Leave unchecked]
    L -- Yes --> N[Check 'Has music score']
    N --> O[Score fields revealed]
    O --> P[Paste score_path]
    M --> Q[Click Save]
    P --> Q
    Q --> R{Validation OK?}
    R -- Error --> S[Inline error on field]
    S --> D
    R -- OK --> T[Song saved to SQLite]
    T --> U[Redirect to Song List]
    U --> V([Song visible in list — under 60 seconds])
```

### Journey 2: Filter-to-Practice (Finding What to Practice)

*Entry: 30 minutes free — what should I work on?*

```mermaid
flowchart TD
    A([30 minutes free]) --> B[Opens localhost:8080]
    B --> C[Song List loads with previous URL filter state]
    C --> D{Filters already useful?}
    D -- Yes --> G[Scan result list]
    D -- No --> E[Adjust filter dropdowns]
    E --> F[Form submits via GET — list re-renders instantly]
    F --> G
    G --> H{Right song found?}
    H -- No --> E
    H -- Yes --> I[Click 'Open Score' on that row]
    I --> J[POST /songs/id/open-score]
    J --> K{score_path valid?}
    K -- Invalid --> L[Inline error: path not found]
    L --> M[Edit song to fix path]
    M --> I
    K -- Valid --> N[exec.Command launches MuseScore]
    N --> O([MuseScore Studio opens — app stays in tab])
```

### Journey 3: Mark Song Learned

*Entry: Finished a practice session — finally nailed it.*

```mermaid
flowchart TD
    A([Song is learned — time to record it]) --> B[Open Song List]
    B --> C[Sort or filter to find the song]
    C --> D[Click row → Song Detail]
    D --> E[Click Edit]
    E --> F[Edit form pre-populated]
    F --> G[Check 'Learned' checkbox]
    G --> H[Date Learned field revealed]
    H --> I[Set Date Learned to today]
    I --> J[Click Save Changes]
    J --> K[Saved — redirect to Song List]
    K --> L([Song now shows solid blue 'Learned' badge])
```

### Journey 4: First-Run Setup

*Entry: First time running bassbase after cloning the repo.*

```mermaid
flowchart TD
    A([Clone repo]) --> B["Run: go run cmd/seed/main.go songs.csv"]
    B --> C{CSV rows valid?}
    C -- Row errors --> D[Per-row error printed to console]
    D --> E[Continue processing remaining rows]
    E --> F
    C -- All OK --> F[Songs + Artists + Genres inserted to SQLite]
    F --> G["Run: go run main.go"]
    G --> H[Server starts on :8080]
    H --> I[Open localhost:8080 in Chrome]
    I --> J[Song List renders with full existing catalog]
    J --> K[Quick filter check — data looks right]
    K --> L([App is live — catalog already feels personal])
```

### Journey Patterns

**Navigation Patterns:**
- All destructive paths (edit, delete) flow through detail view first — never direct from the list
- Every action leads back to the Song List; it is always the landing state after save/cancel
- Back links use breadcrumb context ("← Continuum") not generic "← Back"

**Decision Patterns:**
- Progressive disclosure governs both forms (score fields, learned date) and the list ("Open Score" button only when path exists)
- Filter state is always preserved in URL — re-entering the app resumes exactly where you left off

**Feedback Patterns:**
- Success: redirect to Song List (the song's presence in the list is the confirmation)
- Validation errors: inline on the specific field, form stays open
- Score launch errors: inline message on the list/detail page — no modal, no toast

### Flow Optimization Principles

1. **Zero redundant steps** — Save goes straight to Song List; no "success" interstitial page
2. **Errors are inline** — validation feedback appears at the field, not in a separate alert; MuseScore errors appear where the button was clicked
3. **Filter state persists** — URL query params mean returning to the app always shows the last useful state, never a blank slate
4. **No dead-end buttons** — "Open Score" only renders when `score_path` is set; "Learned" date only appears when checkbox is checked
5. **Artist escape hatch** — "Add new artist" link inside the dropdown prevents abandoning the form to manage reference data

## Component Strategy

### Design System Components (Bootstrap 5)

All core UI comes from Bootstrap 5 with zero customization beyond class selection:

| Component | Bootstrap Class | bassbase Usage |
|---|---|---|
| Navbar | `navbar navbar-dark bg-dark` | Top bar — brand + Add Song + nav links |
| Table | `table table-hover align-middle` | Song list |
| Badges | `badge bg-primary/secondary/dark/light` | Difficulty and learned status |
| Form controls | `form-control`, `form-select`, `form-check` | All add/edit fields |
| Buttons | `btn btn-primary/secondary/danger` | All action buttons |
| Modal | Bootstrap JS modal | Delete confirmation only |
| Grid | `row g-3 col-md-6` | Two-column form layout |
| Alert | `alert alert-danger/success` | Inline flash messages |
| Container | `container` / `container-fluid` | Page wrappers |

### Custom Components

Four thin custom components — all Go template partials with minimal CSS/JS:

#### Filter Bar

- **Purpose:** Always-visible filter controls above the song list; submits as `<form method="GET">`
- **Anatomy:** Form wrapper containing Bootstrap `form-select` dropdowns (Artist, Genre, Difficulty, Learned) + `form-check` for BassBuzz + "Clear filters" anchor link
- **States:** Active (dropdowns show current selection), cleared (all placeholders)
- **Behavior:** Form submits on `change` event (single JS listener on the form element)
- **Go template:** Receives current filter values as template data; selected options pre-rendered server-side

#### Sortable Column Header

- **Purpose:** `<th>` that shows current sort column and direction
- **Anatomy:** Anchor wrapping column label + sort indicator character (↑ ↓ ↕)
- **States:** Unsorted (↕), sorted ascending (↑), sorted descending (↓)
- **Implementation:** Template partial accepts `field`, `currentSort`, `currentDir` params; renders correct indicator and `href` with toggled direction
- **CSS:** 2 lines — link color + indicator sizing

#### Score Reveal Section

- **Purpose:** Progressive disclosure — hides `score_path` + `has_midi_score` until `has_music_score` is checked
- **Anatomy:** `<div id="scoreFields" style="display:none">` wrapping score fields; toggled by `change` on the checkbox
- **States:** Hidden (unchecked), revealed (checked)
- **JavaScript:** ~5 lines, no library
- **Edit form behavior:** Pre-shown when editing a song where `has_music_score = true`

#### Flash Message

- **Purpose:** One-time success or error message after a form save/redirect
- **Anatomy:** Bootstrap `alert alert-success` or `alert alert-danger` with dismiss button, rendered at top of page
- **States:** Success, error, absent (not rendered)
- **Implementation:** Go sets flash in a cookie or redirect query param; template renders the alert only if flash value is present

### Component Implementation Strategy

- **All components are Go template partials** — defined in `templates/partials/` and included via `{{template "filter-bar" .}}`
- **No JS framework** — each behavior is a standalone `<script>` block with a single event listener (~5–10 lines each)
- **Bootstrap tokens only** — no custom CSS variables; custom CSS is limited to sort arrow styling and score section visibility toggle
- **Server-side state** — all component rendering state (filter selections, sort direction, field values) is derived from the HTTP request and rendered server-side; the browser holds nothing

### Implementation Roadmap

**Phase 1 — Core (required for all four journeys):**
- Song List table (Bootstrap table)
- Navbar with Add Song CTA
- Filter Bar partial
- Sortable Column Header partial
- Add/Edit form with Bootstrap grid

**Phase 2 — Supporting:**
- Score Reveal Section (progressive disclosure)
- Flash Message partial
- Delete confirmation modal

**Phase 3 — Polish:**
- Auto-submit on filter change (JS listener)
- Learned date reveal on checkbox (JS listener)
- Conditional "Open Score" button rendering

## UX Consistency Patterns

### Button Hierarchy

Every page has at most one primary action. The hierarchy is strict:

| Level | Class | Usage | Rule |
|---|---|---|---|
| Primary | `btn btn-primary` | Add Song, Save, Open Score | One per form/page — the dominant action |
| Secondary | `btn btn-outline-secondary` | Cancel, Edit | Alternative or escape action |
| Danger | `btn btn-danger` or `btn btn-outline-danger` | Delete | Destructive only; always requires confirmation modal |

- Primary and danger buttons never appear side-by-side without a secondary between them
- On forms: primary (Save) left, secondary (Cancel) right, danger (Delete) far right with visual separation
- "Open Score" is primary because it is the defining action of the app — it gets `btn-primary` even though it's a row action

### Feedback Patterns

| Situation | Pattern | Mechanism |
|---|---|---|
| Form save success | Redirect to Song List | Song's presence in list is the confirmation — no interstitial message needed |
| Form validation error | Inline below the field | Bootstrap `invalid-feedback`; form stays open |
| Server error (save failed) | Flash alert at page top | `alert alert-danger` rendered on next page load |
| Score launch success | MuseScore opens | No in-app feedback needed |
| Score launch failure | Inline error near the button | Message replaces button area; no modal |
| CSV import errors | Console output per row | CLI context — no UI feedback needed |

No toasts. No auto-dismissing notifications. Flash alerts and inline messages are more reliable and less distracting for a local personal app.

### Form Patterns

- **Labels:** Always above their field (`form-label` on `<label>`) — never placeholder-only
- **Required fields:** Marked with `*` in the label; browser `required` attribute on the input
- **Validation:** Browser-native first (HTML5 `required`, `type="date"`, etc.); server-side validation as fallback
- **Field order:** Logical grouping — title/artist/genre/difficulty together; dates and status flags together; score fields last (conditionally shown)
- **Progressive disclosure:** Conditional sections (`score_path`, `has_midi_score`, `date_learned`) start hidden; revealed by their parent checkbox; pre-shown on edit when the condition is already true
- **Form footer:** Save `[btn-primary]` · Cancel `[btn-outline-secondary]` · Delete `[btn-outline-danger, right-aligned]`
- **Save behavior:** Always redirects to Song List on success
- **Cancel behavior:** Returns to previous page (detail view if editing, song list if adding)

### Navigation Patterns

- **Navbar:** Always visible; contains brand name, nav links (Song List, Artists, Genres), and "Add Song" CTA button
- **Post-save redirect:** → Song List (universal landing state)
- **Post-delete redirect:** → Song List
- **Post-cancel:** → previous page using contextual back link, not browser back button
- **Back links:** Contextual label — "← Song List" or "← Continuum" (song title) — never generic "← Back"
- **Active nav link:** Highlighted to show current section
- **No breadcrumbs beyond one level** — the app is shallow (max 2 levels deep)

### Empty States

| State | Message | Action |
|---|---|---|
| No songs match filters | "No songs match your filters." | "Clear filters" link |
| No songs in catalog | "No songs yet." | "Add Song" button |
| Score path missing | "Could not open score: path not found" | Inline near Open Score button |

Empty catalog state is rare by design — the CSV seed command populates it on first run.

### Filtering Patterns

- Filter bar is **always visible** above the song list — never hidden, never in a sidebar
- Filters submit **automatically on `change`** (single JS listener on the filter form)
- **"Clear filters"** link appears at the right end of the filter bar; always one click to reset
- **Filter state lives in URL** (`?difficulty=easy&learned=false`) — bookmarkable, survives reload, preserves context across navigation
- Selecting "All" on any filter dropdown removes that param from the URL

### Additional Patterns

**Conditional rendering:**
- "Open Score" button is rendered server-side only when `score_path != ""` — no disabled or hidden buttons that lead nowhere
- Difficulty badge color is set server-side — no client-side class manipulation
- Score section in forms uses both `style="display:none"` (JS initial hide) and pre-shown via Go template when `has_music_score = true` on edit

**Destructive actions:**
- Delete always requires a Bootstrap modal confirmation — no single-click deletes
- Modal copy: "This will permanently remove [Song Title] from your catalog. This action cannot be undone."
- Modal buttons: Cancel `[btn-outline-secondary]` · Delete `[btn-danger]`

## Responsive Design & Accessibility

### Responsive Strategy

**Primary target:** Desktop Chrome — wide viewport, mouse interaction, no touch optimization required.

**Secondary target:** Mobile (phone/tablet) — Bootstrap responsive grid handles this automatically; no separate mobile design needed.

| Screen | Experience | Approach |
|---|---|---|
| Desktop (≥992px) | Full experience — all columns, two-column forms, centered detail view | Primary design target |
| Tablet (768–991px) | Mostly full experience — two-column forms, some table columns hidden | Bootstrap `md` breakpoints handle this |
| Mobile (<768px) | Functional — single-column form, table shows fewer columns, filter bar wraps | Bootstrap `sm`/`xs` automatic reflow |

bassbase is a local app used at a desk. Mobile support is "it should work if I pick up my phone" not "it must be optimized for thumb navigation."

### Breakpoint Strategy

Bootstrap 5 default breakpoints used directly — no custom breakpoints needed:

| Breakpoint | Width | bassbase Behavior |
|---|---|---|
| `xs` (default) | <576px | Single column, table minimal columns, filter bar stacked |
| `md` | ≥768px | Two-column form (`col-md-6`), more table columns visible (`d-none d-md-table-cell`) |
| `lg` | ≥992px | Detail view centered (`col-lg-8 mx-auto`), full table with date columns |
| `xl`+ | ≥1200px | No change from `lg` — container max-width handles centering |

**Specific responsive behaviors:**
- **Song list table:** Genre column hidden below `md` (`d-none d-md-table-cell`); date columns hidden below `lg` (`d-none d-lg-table-cell`); title/difficulty/status/actions always visible
- **Filter bar:** `flex-wrap: wrap` — filters wrap to second row on narrow viewports
- **Add/Edit form:** `col-md-6` — two columns at `md`+, single column below
- **Navbar:** Bootstrap `navbar-collapse` with toggler button on mobile

### Accessibility Strategy

**Target level:** WCAG AA compliance via Bootstrap 5 defaults — no formal audit required for a single-user personal tool.

**What Bootstrap 5 provides out of the box:**
- Sufficient color contrast for all default text/background combinations
- Focus-visible styles on interactive elements
- Semantic button elements
- Form labels properly associated via `for`/`id` pairing
- Modal with focus trap and keyboard dismissal (Escape key)

**What the implementation must ensure:**
- `<table>` uses `<th scope="col">` for all column headers
- All `<input>` and `<select>` elements have explicit `<label>` — no placeholder-only labeling
- `<nav>` wraps the navbar; `<main>` wraps page content
- "Open Score" button includes the song title in its accessible context (`aria-label="Open score for [title]"` or equivalent)
- `<title>` tag reflects the current page ("bassbase — Add Song", "bassbase — Song List")
- `<button type="submit">` for form submissions; `<button type="button">` for non-submit actions — never `<a>` styled as a button for POST actions

**What's not required:**
- Screen reader testing (single user, not a public-facing tool)
- Skip-to-content link (app is shallow; keyboard users can tab to content quickly)
- Touch target audit beyond Bootstrap defaults (desktop primary)

### Testing Strategy

Single-user personal tool — testing is practical, not formal:

| Area | Test Approach |
|---|---|
| Responsive layout | Chrome DevTools device emulation for 375px and 768px viewports |
| Keyboard navigation | Manual tab-through of each form and the song list |
| Filter behavior | Verify URL params update on filter change and persist on reload |
| MuseScore launch | Manual test with an actual `.mscz` file on macOS |
| CSV import | Run seed command against real songs.csv and verify data integrity |

### Implementation Guidelines

**Responsive:**
- Use `d-none d-{breakpoint}-{display}` classes to show/hide table columns at breakpoints — no custom media queries
- Navbar collapse is Bootstrap's built-in `navbar-toggler` + `navbar-collapse` — no custom JS
- Filter bar relies on Bootstrap `flex-wrap` default — no additional CSS needed

**Accessibility:**
- Every `<input>` and `<select>` must have a `<label>` with matching `for`/`id` — enforce in Go template partials
- Use semantic HTML elements throughout — `<nav>`, `<main>`, `<table>`, `<form>`, `<button>`
- Delete modal uses Bootstrap's built-in focus-trap — no custom code needed
- Validate page `<title>` tags reflect current context in Go templates
