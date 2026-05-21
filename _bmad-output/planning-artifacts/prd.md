---
stepsCompleted: ['step-01-init', 'step-02-discovery', 'step-02b-vision', 'step-02c-executive-summary', 'step-03-success', 'step-04-journeys', 'step-05-domain', 'step-06-innovation', 'step-07-project-type', 'step-08-scoping', 'step-09-functional', 'step-10-nonfunctional', 'step-11-polish', 'step-12-complete']
releaseMode: phased
inputDocuments: ['_bmad-output/brainstorming/brainstorming-session-2026-04-30-1930.md']
workflowType: 'prd'
brainstormingCount: 1
briefCount: 0
researchCount: 0
projectDocsCount: 0
classification:
  projectType: web_app
  domain: general
  complexity: low
  projectContext: greenfield
---

# Product Requirements Document - bassbase

**Author:** Carl
**Date:** 2026-04-30

## Executive Summary

bassbase is a personal, locally-hosted web application built in Go for tracking a bass guitar learning journey. It serves a single user — the builder — providing a structured, extensible catalog of songs learned, in-progress, and planned. The core problem it solves: as a music learner accumulates repertoire across multiple sources (self-study, structured courses like BassBuzz, personal challenges), a spreadsheet becomes brittle and opaque. bassbase replaces that with a purpose-built tool that surfaces meaningful progress at a glance, integrates directly with the score-editing toolchain (MuseScore Studio), and is architected to grow as the learner's needs evolve.

### What Makes This Special

bassbase is not a generic music catalog — it is a learning-progress tracker shaped around the specific workflow of a bass guitarist who reads scores, follows structured curricula, and wants to understand their repertoire at a glance. The MuseScore launcher (one click from the song list to the score in MuseScore Studio) is the standout feature that no spreadsheet can replicate. The normalized data model (Song, Artist, Genre as distinct entities) ensures the catalog stays clean and filterable as it grows. The v1 scope is deliberately tight, with a deferred v2 feature set ready to absorb new courses, metadata, and integrations without a rewrite. It is also Carl's vehicle for experiencing the full BMad methodology end-to-end on a project he cares about — meaning quality and process discipline are first-class concerns.

## Project Classification

- **Project Type:** Web application — local Go HTTP server, HTML templates, Bootstrap UI
- **Domain:** General / Personal Productivity — no compliance requirements, no external APIs, single-user
- **Complexity:** Low — well-understood problem space, simple relational data model, local deployment
- **Project Context:** Greenfield — built from scratch with a clean data model defined in the brainstorming phase

## Success Criteria

### User Success

- Carl can add a newly discovered song in under 60 seconds with all relevant metadata
- The song catalog is the single source of truth — no parallel spreadsheet or notes needed
- Filtering by difficulty, learned status, BassBuzz membership, artist, or genre returns accurate results instantly
- Clicking "Open Score" launches MuseScore Studio with the correct file on the first try
- CSV seed import populates the full existing catalog in a single command with no manual cleanup

### Business Success

bassbase is a personal tool; business success is defined as continued usefulness and evolvability:

- v1 ships with a complete, usable feature set that Carl adopts as his primary song-tracking tool
- The data model and architecture support adding new courses, metadata fields, and features in v2 without schema rewrites
- The project demonstrates the full BMad methodology end-to-end, giving Carl a repeatable process for future projects

### Technical Success

- App starts reliably from the command line with no per-session setup friction
- All data persists correctly — no silent data loss on write or restart
- Filter and sort operations feel instant (sub-100ms response on local SQLite)
- Codebase structure makes adding a new field or feature a straightforward, localized task

### Measurable Outcomes

- All 11 v1 Song fields are captured and editable via the UI
- Artist and Genre normalization prevents duplicate/inconsistent entries
- 100% of existing songs successfully imported via CSV seed on first run

## Project Scoping & Phased Development

### Strategy & Philosophy

**Approach:** Lean, functional v1 — ship the core catalog tool fast, validate it's genuinely useful, then add richness in v2. Personal project, single developer (Carl), local development only.

### MVP Feature Set (v1)

**Core User Journeys Supported:** All 4 journeys (add song, find & filter, mark learned, first-run setup)

**Must-Have Capabilities:**
- Song entity with 11 fields: title, artist_id, genre_id, difficulty, has_music_score, score_path, has_midi_score, is_bassbuzz, learned, date_started, date_learned
- Artist and Genre as normalized DB entities with dropdown selection in forms
- Song List view with multi-field filter (difficulty, learned, is_bassbuzz, artist, genre) and sort (title, artist, date_learned, difficulty)
- Add / Edit / Delete Song
- Song detail view
- MuseScore "Open Score" backend endpoint (`/songs/{id}/open-score` via `exec.Command`)
- CSV seed CLI command for initial data import

**Explicitly Deferred from v1:**
- Dashboard view (deferred until catalog has sufficient data to make stats meaningful)

### Post-MVP Features (v2)

- Dashboard: learned vs. total, difficulty breakdown, BassBuzz progress, score availability widgets
- Optional Song fields: notes, youtube_url, spotify_url, tab_source_url, reason_learned, key_signature, bpm
- Additional structured course tracking beyond BassBuzz boolean

### Vision (Future)

Multi-course curriculum tracking, export to shareable formats, richer practice metadata, potentially mobile-optimized UI.

### Risk Mitigation

- **Technical:** MuseScore launcher uses `exec.Command` with OS-specific open commands (macOS `open`, Linux `xdg-open`) — abstract behind a helper that checks the OS at runtime
- **Scope creep:** v2 fields are defined but deferred — add them only after v1 ships
- **Data integrity:** CSV seed import needs per-row validation to surface errors without silent failures

## User Journeys

### Journey 1: Adding a Newly Discovered Song

Carl is watching a YouTube bass cover and hears a Jaco Pastorius song he's never tried. He opens bassbase in the browser, clicks **Add Song**, and fills in the title, selects "Jaco Pastorius" from the Artist dropdown (already in the system), picks Genre, sets difficulty to Medium, checks `is_bassbuzz: false`, leaves `learned: false`, sets `date_started` to today, and pastes the file path to the `.mscz` file he already has. He hits Save and the song appears at the top of his sorted list. Total time: under a minute.

*Capabilities revealed:* Add Song form with all v1 fields, Artist/Genre dropdowns, date picker, form validation, redirect to list on save.

### Journey 2: Finding What to Practice

Carl has 30 minutes before dinner and wants to work on something he hasn't fully learned yet. He opens bassbase, filters the song list to `learned: false` + `difficulty: easy`, and scans the results. He spots a BassBuzz song he started weeks ago — clicks the row to open the detail view, sees his `date_started` was three weeks ago, and decides to focus on that one tonight. He clicks **Open Score** and MuseScore Studio opens with the file.

*Capabilities revealed:* Multi-field filter (learned + difficulty), sortable list, song detail view, MuseScore launcher endpoint.

### Journey 3: Marking a Song Learned

Carl finishes a practice session and finally nails a song end-to-end. He opens bassbase, finds the song (sorts by date_started, spots it quickly), clicks Edit, checks `learned: true`, sets `date_learned` to today, and saves. The song stays in his catalog and now shows as complete when he filters by learned status.

*Capabilities revealed:* Edit Song form, learned/date_learned fields, list reflects changes immediately after save.

### Journey 4: First-Run Setup

Carl clones the repo, runs `go run cmd/seed/main.go songs.csv`, and watches his existing 40-song catalog populate the database in seconds. He then runs `go run main.go`, opens `localhost:8080`, and sees his full catalog rendered in the song list. He does a quick filter check, confirms his data looks right, and the app is live. No configuration files, no environment variables required.

*Capabilities revealed:* CSV seed CLI command, Go server startup, basic song list rendering, first-run data integrity.

### Journey Requirements Summary

| Capability | Journeys |
|---|---|
| Add/Edit Song form with all v1 fields | 1, 3 |
| Artist & Genre dropdowns (normalized entities) | 1 |
| Multi-field filter + sort on song list | 2 |
| Song detail view | 2 |
| MuseScore Open Score launcher | 2 |
| CSV seed CLI import | 4 |
| Local server startup | 4 |

## Web Application Requirements

### Architecture

bassbase is a server-rendered Multi-Page Application (MPA) built with Go's `html/template` package and Bootstrap 5. All data fetching and mutations happen server-side; the browser handles presentation and minimal user interactions. No JavaScript framework is required.

- **Rendering:** Server-side HTML via Go `html/template`
- **Navigation:** Standard HTTP page navigations — no client-side routing
- **JavaScript scope:** Minimal — filter/sort form interactions only
- **State management:** Session-less; all state lives in SQLite, read fresh on each request

### Browser Support

- **Target:** Latest stable Chrome (primary)
- Modern CSS and HTML5 features freely used; no legacy browser polyfills needed

### Responsive Design

- Bootstrap 5 responsive grid throughout — song list, add/edit forms, and detail view must be usable on phone/tablet
- v2 Dashboard view will use Bootstrap card grid for natural mobile reflow

### Performance Targets

- All page loads: ≤ 200ms on local SQLite
- Filter/sort response: ≤ 100ms (server-side query; no full-table scans at personal catalog scale)
- No caching layer needed for single-user local load

### Accessibility

Standard Bootstrap defaults — semantic HTML, proper form labels, keyboard navigation. No formal WCAG audit required.

### Implementation Notes

- Filter/sort implemented as HTML form GET requests; no JavaScript required for core functionality
- MuseScore "Open Score" requires a Go backend endpoint — no browser-native file launching

## Functional Requirements

### Song Catalog Management

- **FR1:** User can add a new song with all v1 fields (title, artist, genre, difficulty, has_music_score, score_path, has_midi_score, is_bassbuzz, learned, date_started, date_learned)
- **FR2:** User can edit any field of an existing song
- **FR3:** User can delete a song from the catalog
- **FR4:** User can view a song's complete detail record

### Song Discovery & Navigation

- **FR5:** User can filter the song list by difficulty level (easy / medium / difficult)
- **FR6:** User can filter the song list by learned status (learned / not yet learned)
- **FR7:** User can filter the song list by BassBuzz membership
- **FR8:** User can filter the song list by artist
- **FR9:** User can filter the song list by genre
- **FR10:** User can apply multiple filters simultaneously
- **FR11:** User can sort the song list by title
- **FR12:** User can sort the song list by artist name
- **FR13:** User can sort the song list by date learned
- **FR14:** User can sort the song list by difficulty level
- **FR15:** User can view all songs in a tabular list with key fields visible at a glance
- **FR16:** User can clear all active filters to return to the full song list

### Reference Data Management

- **FR17:** User can select an artist from a normalized list when adding or editing a song
- **FR18:** User can add a new artist to the system
- **FR19:** User can select a genre from a normalized list when adding or editing a song
- **FR20:** User can add a new genre to the system

### Score Integration

- **FR21:** User can record whether a song has a music score
- **FR22:** User can record whether a song's score was generated from a MIDI file
- **FR23:** User can store a file path pointing to a song's score file
- **FR24:** User can launch MuseScore Studio directly from a song record that has a score path

### Data Import

- **FR25:** User can import songs in bulk from a CSV file via a CLI command
- **FR26:** The import command validates each CSV row and reports errors without silent failures
- **FR27:** The import command populates artist and genre lookup tables from CSV data, avoiding duplicates

### Application Shell

- **FR28:** The application runs as a local web server accessible via browser at localhost
- **FR29:** The song list is the default home view of the application
- **FR30:** The application provides clear navigation between all views

## Non-Functional Requirements

### Performance

- All page loads: ≤ 200ms on local SQLite under normal catalog size (hundreds of songs)
- Filter and sort operations: ≤ 100ms response time
- CSV seed import: ≤ 5 seconds for up to 500 songs

### Data Integrity

- All song, artist, and genre writes must persist correctly across server restarts
- Failed writes must surface a user-facing error — no silent data loss
- CSV import reports validation errors per row and continues processing remaining rows
- SQLite database file is the single source of truth; no in-memory state diverges from disk

### Integration

- MuseScore launcher opens files on macOS via `open` and Linux via `xdg-open`; unsupported OS returns a clear error
- Launcher handles missing or invalid file paths with a user-facing error message

### Maintainability

- Adding a new Song field must be a localized change: model, form template, DB migration — no cascading edits across unrelated files
- v2 deferred fields must require no architectural changes to add
