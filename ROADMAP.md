# Cirrus Retro Builder roadmap

The Builder is a separate Go CLI that curates and packages retro **music files** for the [Cirrus Retro iPhone Player](https://github.com/millerx/cirrusretro-ios). The two repositories communicate only through a documented, versioned `.cirruspack` archive contract. Collections and application releases are independent.

## Working architecture
- **Builder:** local music source scan, metadata/catalog research, identity matching, regional curation, provenance, validation and ZIP package export
- **Package:** inspectable ZIP container with manifest, catalog, native music payloads and optional separately licensed artwork; versioned JSON schema and stable content identifiers
- **Player:** imports and indexes validated packages, owns listening preferences and plays music. No dependence on Builder source or backend
- **Private data:** copyrighted music, licensed artwork, raw provider caches, personal SQLite state and finished personal collections stay outside public source control

## Milestones

### B1 — Foundation and interchange contract (0.1.0; complete)
- Establish Go module, minimal CLI, tests, cross-platform CI and initial repo documentation.
- Specify `.cirruspack` v1 (ZIP + versioned JSON) with explicit required fields, stable identities, format capabilities, checksums, provenance and archive safety limits.
- Define game → soundtrack → track hierarchy while allowing one multi-track NSF or many individual SPC/VGM files; separate game regional eligibility from music-source provenance.
- Decide the smallest practical track information needed for faithful mapping, while making missing timing/credits explicit.
- Ship **synthetic** example fixture package(s), a CLI command to inspect/validate them, negative tests and compatibility documentation.
- Do not implement live metadata providers, acquisition, SQLite curation workflow, real US catalogs or the iOS importer.
- **Acceptance:** independently reviewed PR, passing Go tests and CI, reproducible reference fixture, validated contract and clear instructions for future Player implementation; owner performed GitHub merge for B1. Future Builder merges follow AGENTS.md.

B1 merged via PR #1; owner confirmed completion.

### B2 — File scanner and identification (0.2.0; complete)
- Scan user-supplied NSF, SPC and supported raw VGM; inspect contents, detect types and identify track layout and duplicates without full ROMs.
- Report unsupported variants and missing metadata; retain raw provenance.

### B3 — Metadata providers and US release catalog (0.3.0; complete)
- Evaluate source licensing, access restrictions, coverage and reconciliation for No-Intro and music-specific catalogs.
- Introduce opt-in adapters and locally cached, attributable records; start with NES US releases.

### B4 — Matching and curation (0.4.0; complete)
- Stable game/music identity, ambiguity reporting, corrections, exceptions, duplicate/revision policy and private working SQLite catalog.

### B5 — Package generation (0.5.0; complete)
- Reproducible console packs with incremental validation and revision comparison; support private NES-US pack creation.

### B6 — Personal NES-US collection (0.6.0; planned)
- Curate user-owned NES music sources and verify a real offline pack end to end with the Player after separate Player importer work.

### B7 — SNES and Genesis expansion (0.7.0; proposed)
- Adapt source formats, content organization and catalog enrichment; retain the same stable package contract where practical.

### B8 — Stable tooling (1.0.0; aspirational)
- Compatibility guarantees, documentation, recovery and cross-platform binary releases.

## Cross-project integration gate
The Player repository independently implements importer and on-device indexing **after B1 contract review and merge**. A change that breaks deployed package compatibility requires explicit versioning and a separate Player migration plan.

See [BACKLOG.md](BACKLOG.md) for decisions and risks outside the current milestone.
