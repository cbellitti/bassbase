---
stepsCompleted: [1, 2, 3, 4]
inputDocuments: []
session_topic: 'Building a Go application to track songs learned, music scores, and related data'
session_goals: 'Define core features and data model for the app'
selected_approach: 'user-selected'
techniques_used: ['Solution Matrix']
ideas_generated: [18]
context_file: ''
session_active: false
workflow_completed: true
---

# Brainstorming Session Results

**Facilitator:** Carl
**Date:** 2026-04-30

## Session Overview

**Topic:** Building a Go application (bassbase) to track songs learned, music scores, and related data
**Goals:** Define core features and data model for the app

### Session Setup

Carl wants to create a Go application to track songs he's learning, manage music scores, and store related musical data. The goal was to define the core features and data model for v1.

---

## Technique Selection

**Approach:** User-Selected Techniques
**Selected Techniques:**

- **Solution Matrix:** Systematic grid of problem variables × solution approaches — used to map core data entities and feature decisions, surface gaps, and identify the right design choices for each dimension.

---

## Technique Execution Results

### Solution Matrix — Data Model and Feature Mapping

**Entities explored:** Song, Artist, Genre
**Features explored:** Song list view, Dashboard, CRUD, CSV import, MuseScore integration
**Design decisions made:** Field types, normalization choices, optional vs. required fields, app architecture

---

## Idea Organization and Prioritization

### Theme 1: Data Model — Core Entities

- **Song** — the primary record; the heart of the app
- **Artist** — normalized entity (ID + name) rather than free text, ensuring consistency and enabling artist-based filtering
- **Genre** — same pattern as Artist; a lightweight lookup table referenced by Song

### Theme 2: Song Fields — Must-Have (v1)

| Field | Type | Notes |
|---|---|---|
| title | string | |
| artist_id | FK → Artist | |
| genre_id | FK → Genre | |
| difficulty | enum | easy / medium / difficult |
| has_music_score | bool | |
| score_path | string (nullable) | File path to .mscz or similar |
| is_bassbuzz | bool | Part of BassBuzz curriculum |
| learned | bool | Fully learned flag |
| date_started | date (nullable) | |
| date_learned | date (nullable) | |

### Theme 3: Song Fields — Optional / Enrich Over Time (v2 candidates)

| Field | Type | Notes |
|---|---|---|
| notes | text | Free text scratchpad per song |
| youtube_url | string | Tutorial reference |
| spotify_url | string | Track reference |
| tab_source_url | string | Where the tab came from |
| reason_learned | string | Why this song was chosen |
| key_signature | string | Musical key |
| bpm | int | Tempo |

### Theme 4: Core App Features (v1)

- **Song List View** — filterable and sortable table
  - Filter by: difficulty, learned status, is_bassbuzz, artist, genre
  - Sort by: title, artist, date_learned, difficulty
- **Dashboard View** — second screen with at-a-glance stats
  - Learned vs. total songs
  - Breakdown by difficulty (easy / medium / difficult counts)
  - BassBuzz progress (learned vs. total BassBuzz songs)
  - Scores available vs. without
- **Add / Edit Song** — form with all v1 fields
- **Delete Song** — hard delete

### Theme 5: Integration and Tooling

- **Open in MuseScore** — "Open Score" button on each song triggers a Go backend endpoint (`/songs/{id}/open-score`) that launches the `.mscz` file via `exec.Command` on the local machine
- **CSV Seed Import** — standalone Go CLI command (`go run cmd/seed/main.go songs.csv`) to populate the database on first run from an existing song list

---

## Breakthrough Concept

The **MuseScore launcher** elevates this from a passive catalog to an active music workstation — one click from the song list opens the score directly in MuseScore Studio. This is the feature that makes bassbase feel purpose-built rather than generic.

---

## Tech Stack Decisions

| Decision | Choice |
|---|---|
| Language | Go |
| UI | HTML templates + Bootstrap |
| Database | SQLite (local, single-file) |
| App type | Local web app |

---

## Session Summary

**Key achievements:**
- Defined 3 core entities: Song, Artist, Genre
- Established 10 must-have Song fields for v1
- Identified 7 optional fields to defer to v2
- Scoped 4 core app features: Song List, Dashboard, CRUD, Delete
- Added 2 integration features: MuseScore launcher, CSV seed import
- Made all major data model and tech stack decisions

**What to build for v1:** Song + Artist + Genre data model, Song List with filter/sort, Dashboard with 4 stat widgets, Add/Edit/Delete, CSV seed import, MuseScore open-score integration.

**Deferred to v2:** notes, URL fields, reason_learned, key_signature, bpm — plus any feature tweaks after v1 launch.
